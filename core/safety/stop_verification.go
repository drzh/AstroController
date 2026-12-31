package safety

import (
	"context"
	"time"

	"astrocontroller/core/mount"
)

var stopCheckOffsets = [...]time.Duration{0, time.Second, 3 * time.Second, 5 * time.Second, 10 * time.Second}

type StopObservation struct {
	RequestAt   int64   `json:"requestAt"`
	ReplyAt     int64   `json:"replyAt,omitempty"`
	RTTMS       int64   `json:"rttMs"`
	Count       *uint32 `json:"count,omitempty"`
	DeltaCounts *int    `json:"deltaCounts,omitempty"`
	IntervalMS  int64   `json:"intervalMs"`
	Result      string  `json:"result"`
}

type StopCheck struct {
	TargetMS int64               `json:"targetMs"`
	Axes     [2]*StopObservation `json:"axes"`
}

type StopVerification struct {
	Status    string      `json:"status"`
	ElapsedMS int64       `json:"elapsedMs"`
	Total     int         `json:"total"`
	Checks    []StopCheck `json:"checks"`
}

func stationaryVerified(st JogState) bool {
	return st.StopVerification != nil && st.StopVerification.Status == "encoder_stationary_verified"
}

// Publish copied checkpoints because the same snapshot can still be encoded
// for an older WebSocket update while a new read is in progress.
func (s *Supervisor) publishVerificationLocked(status string, begin time.Time, checks []StopCheck) {
	s.jog.state.StopVerification = &StopVerification{
		Status: status, ElapsedMS: s.now().Sub(begin).Milliseconds(), Total: len(stopCheckOffsets),
		Checks: append([]StopCheck(nil), checks...),
	}
	s.jog.report("verification")
}

func (s *Supervisor) finishVerification(status string, begin time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var checks []StopCheck
	if old := s.jog.state.StopVerification; old != nil {
		checks = old.Checks
	}
	s.publishVerificationLocked(status, begin, checks)
}

func (s *Supervisor) verifySiderealStop(ctx context.Context, run *jogRun, dev mount.JogDevice) {
	begin := s.now()
	var baseline time.Time
	var first [2]*mount.JogPosition
	checks := make([]StopCheck, 0, len(stopCheckOffsets))
	s.finishVerification("encoder_verification_pending", begin)
	for n, offset := range stopCheckOffsets {
		if offset != 0 {
			s.mu.Lock()
			s.jog.state.Phase = "observing"
			s.limit = baseline.Add(offset)
			s.mu.Unlock()
			select {
			case <-ctx.Done():
				s.finishVerification("cancelled", begin)
				return
			case <-run.recheck:
			}
		}
		checks = append(checks, StopCheck{TargetMS: offset.Milliseconds()})
		for _, axis := range []mount.Axis{mount.RA, mount.DEC} {
			if ctx.Err() != nil {
				s.finishVerification("cancelled", begin)
				return
			}
			sent := s.now()
			count, err := dev.Position(ctx, axis)
			now := s.now()
			ob := &StopObservation{RequestAt: sent.UnixMilli(), RTTMS: now.Sub(sent).Milliseconds(), Result: "position_failed"}
			checks[n].Axes[axis] = ob
			if err == nil && ctx.Err() == nil && count < 1<<24 {
				ob.Count, ob.ReplyAt = &count, now.UnixMilli()
				pos := &mount.JogPosition{Count: count, At: ob.ReplyAt, Received: now}
				ob.Result = "baseline"
				if n == 0 {
					first[axis] = pos
				} else {
					ob.IntervalMS = now.Sub(first[axis].Received).Milliseconds()
					signed := (int(count)-int(first[axis].Count)+(1<<23))&0xffffff - (1 << 23)
					ob.DeltaCounts = &signed
					ob.Result = "stationary"
					if signed != 0 {
						ob.Result = "encoder_motion_detected"
					}
				}
				s.mu.Lock()
				if n == 0 {
					s.jog.state.After[axis] = pos
				} else {
					s.jog.state.FollowUp[axis] = pos
				}
				s.mu.Unlock()
			}
			s.mu.Lock()
			status := "encoder_verification_pending"
			switch ob.Result {
			case "position_failed":
				s.jog.state.PositionIssue = "stop_verification"
				status = ob.Result
				if ctx.Err() != nil {
					status = "cancelled"
				}
			case "encoder_motion_detected":
				status = ob.Result
			}
			s.publishVerificationLocked(status, begin, checks)
			s.mu.Unlock()
			if status != "encoder_verification_pending" {
				return
			}
		}
		if n == 0 {
			baseline = s.now()
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if ctx.Err() != nil {
		s.publishVerificationLocked("cancelled", begin, checks)
		return
	}
	s.jog.state.StopVerificationCompletedAt = s.now().UnixMilli()
	s.publishVerificationLocked("encoder_stationary_verified", begin, checks)
}
