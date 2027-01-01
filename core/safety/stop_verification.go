package safety

import (
	"context"
	"errors"
	"io"
	"net"
	"time"

	"astrocontroller/core/mount"
)

var stopCheckOffsets = [...]time.Duration{0, time.Second, 3 * time.Second, 5 * time.Second, 10 * time.Second}

const stopRecoveryBudget = 60 * time.Second
const stopReadTimeout = 3 * time.Second

type StopObservation struct {
	RequestAt   int64           `json:"requestAt"`
	ReplyAt     int64           `json:"replyAt,omitempty"`
	RTTMS       int64           `json:"rttMs"`
	Count       *uint32         `json:"count,omitempty"`
	DeltaCounts *int            `json:"deltaCounts,omitempty"`
	IntervalMS  int64           `json:"intervalMs"`
	Result      string          `json:"result"`
	Generation  int             `json:"connectionGeneration"`
	Wire        *mount.ProbeRow `json:"wire,omitempty"`
}
type StopCheck struct {
	TargetMS int64               `json:"targetMs"`
	Axes     [2]*StopObservation `json:"axes"`
}
type StopVerification struct {
	Status    string        `json:"status"`
	ElapsedMS int64         `json:"elapsedMs"`
	Total     int           `json:"total"`
	Checks    []StopCheck   `json:"checks"`
	Recovery  *StopRecovery `json:"recovery,omitempty"`
}
type StopRecovery struct {
	StartedAt        int64                 `json:"startedAt"`
	GapFrom          int64                 `json:"observationGapFrom"`
	GapTo            int64                 `json:"observationGapTo,omitempty"`
	Trigger          string                `json:"trigger"`
	Stage            string                `json:"stage"`
	Outcome          string                `json:"outcome,omitempty"`
	DurationMS       int64                 `json:"durationMs"`
	Generation       int                   `json:"connectionGeneration"`
	Remaining        int                   `json:"remainingAttempts"`
	OriginalChecks   []StopCheck           `json:"originalChecks"`
	OriginalBaseline [2]*mount.JogPosition `json:"originalBaseline"`
	Attempts         []StopRecoveryAttempt `json:"attempts"`
}
type StopRecoveryAttempt struct {
	DiagnosticAttempt
	Checks []StopCheck `json:"checks,omitempty"`
}

func stationaryVerified(st JogState) bool {
	v := st.StopVerification
	return v != nil && (v.Status == "encoder_stationary_verified" || v.Status == "encoder_stationary_verified_after_recovery")
}

func (s *Supervisor) publishStopChecks(status string, begin time.Time, checks []StopCheck, recovery *StopRecovery) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.publishStopChecksLocked(status, begin, checks, recovery)
}

func (s *Supervisor) publishStopChecksLocked(status string, begin time.Time, checks []StopCheck, recovery *StopRecovery) {
	if recovery != nil {
		snapshot := *recovery
		snapshot.Attempts = append([]StopRecoveryAttempt(nil), recovery.Attempts...)
		recovery = &snapshot
	}
	s.jog.state.StopVerification = &StopVerification{Status: status, ElapsedMS: s.now().Sub(begin).Milliseconds(),
		Total: len(stopCheckOffsets), Checks: append([]StopCheck(nil), checks...), Recovery: recovery}
	s.jog.report("verification")
}

func (s *Supervisor) finishVerification(status string, begin time.Time) {
	s.publishStopChecks(status, begin, nil, nil)
}

type stopReader func(context.Context, mount.Axis) StopObservation

func (s *Supervisor) verifySiderealStop(ctx context.Context, run *jogRun, dev mount.JogDevice, closeMotion func()) {
	begin := s.now()
	s.finishVerification("encoder_verification_pending", begin)
	read := func(ctx context.Context, axis mount.Axis) StopObservation {
		sent := s.now()
		count, err := dev.Position(ctx, axis)
		now := s.now()
		ob := StopObservation{RequestAt: sent.UnixMilli(), RTTMS: now.Sub(sent).Milliseconds(), Generation: 1}
		switch {
		case ctx.Err() != nil:
			ob.Result = "cancelled"
		case err == nil && count < 1<<24:
			ob.Count, ob.ReplyAt = &count, now.UnixMilli()
		case errors.Is(err, context.DeadlineExceeded):
			ob.Result = "timeout"
		case errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, net.ErrClosed) || errors.Is(err, io.ErrClosedPipe):
			ob.Result = "connection_lost"
		default:
			var timeout net.Error
			ob.Result = "position_failed"
			if errors.As(err, &timeout) && timeout.Timeout() {
				ob.Result = "timeout"
			}
		}
		return ob
	}
	initial, cancel := context.WithTimeout(ctx, 46*time.Second)
	var first [2]*mount.JogPosition
	checks, issue := s.collectStopChecks(initial, run, read, &first, begin, nil)
	cancel()
	if issue == "" {
		s.completeStopChecks("encoder_stationary_verified", begin, checks, nil)
		return
	}
	if (issue != "timeout" && issue != "connection_lost") || ctx.Err() != nil || s.jog.openDiagnostics == nil {
		s.publishStopChecks(issue, begin, checks, nil)
		return
	}
	closeMotion()
	s.recoverStopChecks(ctx, run, begin, first, checks, issue, stopRecoveryBudget)
}

func (s *Supervisor) completeStopChecks(status string, begin time.Time, checks []StopCheck, recovery *StopRecovery) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.jog.state.StopVerificationCompletedAt = s.now().UnixMilli()
	if status != "stationary_baseline_missing" {
		s.jog.state.PositionIssue = ""
	}
	s.publishStopChecksLocked(status, begin, checks, recovery)
}

func (s *Supervisor) collectStopChecks(ctx context.Context, run *jogRun, read stopReader, first *[2]*mount.JogPosition, begin time.Time, recovery *StopRecovery) ([]StopCheck, string) {
	var baseline time.Time
	checks := make([]StopCheck, 0, len(stopCheckOffsets))
	for n, offset := range stopCheckOffsets {
		if offset != 0 {
			s.mu.Lock()
			s.jog.state.Phase = "observing"
			s.limit = baseline.Add(offset)
			s.mu.Unlock()
			select {
			case <-ctx.Done():
				return checks, "cancelled"
			case <-run.recheck:
			}
		}
		checks = append(checks, StopCheck{TargetMS: offset.Milliseconds()})
		for _, axis := range []mount.Axis{mount.RA, mount.DEC} {
			if ctx.Err() != nil {
				return checks, "cancelled"
			}
			ob := read(ctx, axis)
			checks[n].Axes[axis] = &ob
			issue := ob.Result
			if ob.Count != nil && ctx.Err() == nil {
				now := s.now()
				pos := &mount.JogPosition{Count: *ob.Count, At: ob.ReplyAt, Received: now}
				ob.Result = "baseline"
				if first[axis] == nil {
					first[axis] = pos
				} else {
					ob.IntervalMS = now.Sub(first[axis].Received).Milliseconds()
					delta := (int(*ob.Count)-int(first[axis].Count)+(1<<23))&0xffffff - (1 << 23)
					ob.DeltaCounts = &delta
					ob.Result = "stationary"
					if delta != 0 {
						ob.Result = "encoder_motion_detected"
						issue = ob.Result
					}
				}
				s.mu.Lock()
				if recovery == nil && n == 0 {
					s.jog.state.After[axis] = pos
				} else {
					s.jog.state.FollowUp[axis] = pos
				}
				s.mu.Unlock()
			}
			if issue != "" {
				s.mu.Lock()
				s.jog.state.PositionIssue = "stop_verification"
				s.mu.Unlock()
				return checks, issue
			}
			s.publishStopChecks("encoder_verification_pending", begin, checks, recovery)
		}
		if n == 0 {
			baseline = s.now()
		}
	}
	if ctx.Err() != nil {
		return checks, "cancelled"
	}
	return checks, ""
}
