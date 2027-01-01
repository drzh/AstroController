package safety

import (
	"context"
	"time"

	"astrocontroller/core/mount"
)

func (s *Supervisor) recoverStopChecks(ctx context.Context, run *jogRun, begin time.Time,
	first [2]*mount.JogPosition, original []StopCheck, trigger string, budget time.Duration) {
	start := s.now()
	recovery := StopRecovery{StartedAt: start.UnixMilli(), GapFrom: begin.UnixMilli(), Trigger: trigger,
		Stage: "backoff", Generation: 1, Remaining: len(reconnectBackoff), OriginalChecks: original, OriginalBaseline: first}
	for _, check := range original {
		if check.Axes[0] != nil && check.Axes[0].Count != nil && check.Axes[1] != nil && check.Axes[1].Count != nil {
			recovery.GapFrom = max(check.Axes[0].ReplyAt, check.Axes[1].ReplyAt)
		}
	}
	s.mu.Lock()
	if s.jog.closed || s.jog.state.PowerCycleRequired || ctx.Err() != nil {
		s.mu.Unlock()
		s.publishStopChecks("stationary_verification_failed", begin, original, nil)
		return
	}
	s.jog.state.Phase = "recovering"
	s.publishStopChecksLocked("recovering_read_only", begin, original, &recovery)
	s.mu.Unlock()

	bounded, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	outcome := "exhausted"
	status := "stationary_verification_failed"
	checks := original
	defer func() {
		recovery.DurationMS = s.now().Sub(start).Milliseconds()
		if ctx.Err() != nil {
			outcome, status = "cancelled", "stationary_verification_failed"
		} else if bounded.Err() != nil {
			outcome, status = "budget_exhausted", "stationary_verification_failed"
		}
		recovery.Outcome = outcome
		recovery.Stage = "finished"
		if status == "encoder_stationary_verified_after_recovery" || status == "stationary_baseline_missing" {
			s.completeStopChecks(status, begin, checks, &recovery)
		} else {
			s.publishStopChecks(status, begin, checks, &recovery)
		}
	}()
	wait := diagnosticWait
	if s.jog.stopRecoveryWait != nil {
		wait = s.jog.stopRecoveryWait
	}
	for i, delay := range reconnectBackoff {
		if bounded.Err() != nil {
			return
		}
		started := s.now()
		attempt := StopRecoveryAttempt{DiagnosticAttempt: DiagnosticAttempt{Number: i + 1, StartedAt: started.UnixMilli(), BackoffMS: delay.Milliseconds()}}
		recovery.Remaining = len(reconnectBackoff) - i
		s.recoveryStage(begin, checks, &recovery, "backoff")
		if !wait(bounded, delay) || bounded.Err() != nil {
			return
		}
		recovery.Remaining--
		s.recoveryStage(begin, checks, &recovery, "connecting")
		link, err := dialDiagnostic(bounded, s.jog.openDiagnostics)
		if err != nil {
			attempt.Outcome, attempt.Error = "dial_failed", err.Error()
		} else {
			recovery.Generation++
			attempt.ConnectionGeneration = recovery.Generation
			recovery.Stage = "verifying"
			s.recoveryStage(begin, checks, &recovery, "verifying")
			baseline := first
			// Each attempt owns just one fresh position-only socket. The
			// immediate checkpoint is also its RA/DEC validation pair.
			attempt.Checks, attempt.Outcome = s.collectStopChecks(bounded, run,
				stopProbeReader(link, recovery.Generation), &baseline, begin, &recovery)
			link.Close()
			checks = attempt.Checks
		}
		attempt.DurationMS = s.now().Sub(started).Milliseconds()
		if err == nil && attempt.Outcome == "" {
			attempt.Outcome = "verified"
		}
		recovery.Attempts = append(recovery.Attempts, attempt)
		s.recoveryStage(begin, checks, &recovery, "attempt_complete")
		switch attempt.Outcome {
		case "verified":
			recovery.GapTo = max(checks[0].Axes[0].ReplyAt, checks[0].Axes[1].ReplyAt)
			outcome = "recovered"
			status = "encoder_stationary_verified_after_recovery"
			if first[0] == nil || first[1] == nil {
				status = "stationary_baseline_missing"
			}
			return
		case "encoder_motion_detected", "generation_contamination":
			outcome = attempt.Outcome
			return
		}
	}
}

func (s *Supervisor) recoveryStage(begin time.Time, checks []StopCheck, recovery *StopRecovery, stage string) {
	recovery.Stage = stage
	s.mu.Lock()
	defer s.mu.Unlock()
	s.jog.state.Phase = "recovering"
	s.publishStopChecksLocked("recovering_read_only", begin, checks, recovery)
}

func stopProbeReader(link mount.DiagnosticProbe, generation int) stopReader {
	return func(ctx context.Context, axis mount.Axis) StopObservation {
		row := link.ProbePosition(ctx, axis, stopReadTimeout)
		ob := StopObservation{RequestAt: row.TxAt, ReplyAt: row.RXAt, RTTMS: row.RTT, Generation: generation, Wire: &row}
		switch {
		case ctx.Err() != nil:
			ob.Result = "cancelled"
		case row.Count != nil && *row.Count < 1<<24 && (row.Status == "ok" || row.Status == "late"):
			ob.Count = row.Count
		case row.Status == "timeout":
			ob.Result = "timeout"
		case row.Status == "tcp_disconnected" || row.Status == "write_failed":
			ob.Result = "connection_lost"
		default:
			ob.Result = "generation_contamination"
		}
		return ob
	}
}
