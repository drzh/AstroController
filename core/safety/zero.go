package safety

import (
	"context"
	"errors"
	"time"

	"astrocontroller/core/mount"
)

// A manual-zero test has no method for selecting a speed or starting motion.
type ZeroDevice interface {
	Version(context.Context, mount.Axis) (string, error)
	ManualZero(context.Context, mount.Axis) error
}

type ZeroConsent struct {
	SafeSetup       bool  `json:"safeSetup"`
	PowerReady      bool  `json:"powerReady"`
	Exclusive       bool  `json:"exclusive"`
	ConfirmZeroOnly bool  `json:"confirmZeroOnly"`
	SentAt          int64 `json:"sentAt"`
}

type ZeroAxis struct {
	Version string `json:"version,omitempty"`
	Ack     bool   `json:"ack"`
	Status  string `json:"status"`
}

type ZeroResult struct {
	RA     ZeroAxis `json:"ra"`
	DEC    ZeroAxis `json:"dec"`
	Motion string   `json:"motion"`
}

type ZeroCheck interface {
	VerifyManualZero(context.Context, ZeroConsent, func(context.Context) (ZeroDevice, func(), error)) (ZeroResult, error)
}

// Expose only the diagnostic operation. No Demo controller or virtual position
// exists in this mode, and a positive reply never transitions motion to OFF.
func NewZeroCheck(now Clock) ZeroCheck {
	return &Supervisor{now: now, state: Status{Motion: "UNKNOWN", Connection: "DISCONNECTED"}}
}

var ErrConsent = errors.New("zero check not authorized")

func (s *Supervisor) VerifyManualZero(ctx context.Context, in ZeroConsent, open func(context.Context) (ZeroDevice, func(), error)) (ZeroResult, error) {
	out := ZeroResult{RA: ZeroAxis{Status: "skipped"}, DEC: ZeroAxis{Status: "skipped"}, Motion: "UNKNOWN"}
	s.mu.Lock()
	now := s.now()
	age := now.Sub(time.UnixMilli(in.SentAt))
	if s.device != nil || s.state.Connection != "DISCONNECTED" || !in.SafeSetup || !in.PowerReady || !in.Exclusive || !in.ConfirmZeroOnly || age < 0 || age > 5*time.Second || ctx.Err() != nil {
		s.mu.Unlock()
		return out, ErrConsent
	}
	s.state.Connection = "CONNECTING"
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.state.Connection = "DISCONNECTED"
		s.mu.Unlock()
	}()
	device, closeDevice, err := open(ctx)
	if err != nil {
		return out, err
	}
	defer closeDevice()
	axes := []*ZeroAxis{&out.RA, &out.DEC}
	// Check both boards on this connection before either write.
	for i, axis := range axes {
		if ctx.Err() != nil {
			return out, ctx.Err()
		}
		version, err := device.Version(ctx, mount.Axis(i))
		if err != nil {
			axis.Status = "version_failed"
			return out, nil
		}
		axis.Version = version
		if version != "5.07" {
			axis.Status = "mismatch"
			return out, nil
		}
	}
	for i, axis := range axes {
		if ctx.Err() != nil {
			return out, ctx.Err()
		}
		// Serialize like the recorded client. Never continue a failed stream,
		// reconnect, or infer that an unacknowledged write was not delivered.
		if err := device.ManualZero(ctx, mount.Axis(i)); err != nil {
			axis.Status = "unconfirmed"
			return out, nil
		}
		axis.Ack = true
		axis.Status = "ack"
	}
	return out, nil
}
