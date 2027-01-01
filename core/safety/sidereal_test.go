package safety

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"astrocontroller/core/mount"
)

type siderealDevice struct {
	testJogDevice
	preflight []mount.Axis
	trials    int
}

func (d *siderealDevice) TrackingZero(_ context.Context, axis mount.Axis) error {
	if d.versionCalls != 2 || len(d.positions) != 0 || int(axis) != len(d.preflight) {
		panic("bad tracking preflight order")
	}
	d.preflight = append(d.preflight, axis)
	if d.fail == "preflight" && axis == mount.DEC {
		return context.DeadlineExceeded
	}
	return nil
}

func (d *siderealDevice) Position(ctx context.Context, axis mount.Axis) (uint32, error) {
	if len(d.preflight) != 2 || int(axis) != len(d.positions)%2 {
		panic("bad sample order")
	}
	n, err := d.testJogDevice.Position(ctx, axis)
	if d.fail == "post" && err != nil {
		// A malformed post-stop response remains a hard lock. Transport
		// timeouts eligible for a new socket are covered separately.
		err = errors.New("malformed position reply")
	}
	if n > 4 && d.fail != "drift" && d.fail != "wrap" {
		n = 3 + uint32(axis)
	}
	if d.fail == "wrap" && axis == mount.RA && n >= 3 {
		n = 0xffffff
		if len(d.positions) > 4 {
			n = 0
		}
	}
	return n, err
}

func (d *siderealDevice) SiderealNorth(trial mount.SiderealTrial, stop <-chan struct{}, started func()) mount.JogResult {
	if d.versionCalls != 3 || len(d.positions) != 2 || d.trials != 0 {
		panic("invalid start")
	}
	if d.fail == "sample_fault" && trial.Seconds != 60 {
		panic("stage changed")
	}
	d.trials++
	started()
	<-stop
	return mount.JogResult{SampleFault: d.fail == "sample_fault", Attempted: true, StartAck: true, RA: true, DEC: d.fail != "lost_ack"}
}

func siderealConsent(now int64) JogInput {
	return JogInput{Action: "arm_sidereal", AcceptSidereal: true, Seq: 1, Generation: 1, SentAt: now,
		Clear: true, Power: true, Stationary: true, Exclusive: true}
}

func TestSiderealConsent(t *testing.T) {
	now := time.UnixMilli(1798599403201)
	for _, change := range []func(*JogInput){
		func(in *JogInput) { in.AcceptSidereal = false },
		func(in *JogInput) { in.RateProfile = "0x003C29" },
		func(in *JogInput) { in.Seconds = 119 },
		func(in *JogInput) { in.Seconds = 301 },
		func(in *JogInput) { in.Seconds = 61 },
		func(in *JogInput) { in.Seconds = -1 },
		func(in *JogInput) { in.AcceptMotion = true },
		func(in *JogInput) { in.AcceptTrackingZero = true },
		func(in *JogInput) { in.Direction = "ra+" },
		func(in *JogInput) { in.Rate = 1 },
		func(in *JogInput) { in.Clear = false },
		func(in *JogInput) { in.Power = false },
		func(in *JogInput) { in.Stationary = false },
		func(in *JogInput) { in.Exclusive = false },
		func(in *JogInput) { in.SentAt -= 251 },
		func(in *JogInput) { in.Action = "arm"; in.AcceptMotion = true; in.Rate = 6 },
		func(in *JogInput) { in.Action = "tracking_zero"; in.AcceptTrackingZero = true },
	} {
		s := NewJog(func() time.Time { return now }, nil)
		in := siderealConsent(now.UnixMilli())
		change(&in)
		if s.JogInput(in) == nil || s.JogStatus().Phase != "locked" {
			t.Fatal(in)
		}
	}
}

func TestSiderealInterlocks(t *testing.T) {
	for _, tc := range []struct {
		mode, phase   string
		trials, reads int
	}{
		{"version", "locked", 0, 0},
		{"preflight", "fault", 0, 0},
		{"baseline", "locked", 0, 1},
		{"expired", "locked", 0, 2},
		{"manual", "locked", 0, 2},
		{"fresh", "locked", 0, 2},
		{"released", "locked", 0, 2},
		{"stop", "done", 1, 12},
		{"limit", "done", 1, 12},
		{"lease", "done", 1, 12},
		{"interrupt", "done", 1, 12},
		{"repeat", "done", 1, 12},
		{"close", "fault", 1, 2},
		{"lost_ack", "fault", 1, 2},
		{"post", "fault", 1, 3},
		{"drift", "fault", 1, 5},
		{"wrap", "fault", 1, 5},
		{"sample_fault", "fault", 1, 12},
		{"close_during_recheck", "fault", 1, 4},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			var clock atomic.Int64
			clock.Store(1798599403201)
			dev := &siderealDevice{testJogDevice: testJogDevice{fail: tc.mode, fresh: make(chan struct{})}}
			s := NewJog(func() time.Time { return time.UnixMilli(clock.Load()) }, func(context.Context) (mount.JogDevice, error) { return dev, nil })
			defer s.CloseJog()
			var locked atomic.Bool
			s.ConfigureDiagnostics(func(context.Context) (mount.DiagnosticProbe, error) {
				t.Error("stop fault dialed a diagnostic connection")
				return nil, context.Canceled
			})
			s.ConfigureJogInterlock(false, func(active bool) error {
				locked.Store(active)
				return nil
			})
			consent := siderealConsent(clock.Load())
			if tc.mode == "sample_fault" {
				consent.Seconds = 60
			}
			if err := s.JogInput(consent); err != nil {
				t.Fatal(err)
			}
			if tc.reads >= 2 {
				waitJog(t, s, "ready")
				if dev.trials != 0 || dev.versionCalls != 2 || len(dev.positions) != 2 {
					t.Fatal(dev)
				}
				driveSidereal(t, s, &clock, dev)
			}
			if tc.reads >= 4 {
				waitJog(t, s, "observing")
				s.HaltJog("interrupt") // duplicate STOP during post-stop sampling
				if tc.mode == "close_during_recheck" {
					s.CloseJog()
				} else {
					advanceStopChecks(t, s, &clock, tc.reads > 5)
				}
			}
			waitJog(t, s, tc.phase)
			st := s.JogStatus()
			if !st.Sidereal || !dev.closed || dev.trials != tc.trials || dev.moves != 0 || dev.zeros != 0 || len(dev.positions) != tc.reads || st.Motion != "UNKNOWN" {
				t.Fatalf("%+v %+v", st, dev)
			}
			if (tc.mode == "limit" || tc.mode == "lease" || tc.mode == "interrupt") && st.Reason != tc.mode {
				t.Fatal(st)
			}
			if tc.mode == "sample_fault" && st.Reason != "sample_failed" {
				t.Fatal(st.Reason)
			}
			if tc.mode == "wrap" && (st.StopVerification.Status != "encoder_motion_detected" || *st.StopVerification.Checks[1].Axes[0].DeltaCounts != 1) {
				t.Fatal(st.StopVerification)
			}
			switch tc.mode {
			case "close", "lost_ack", "post", "drift", "wrap", "close_during_recheck":
				if !locked.Load() || !st.PowerCycleRequired {
					t.Fatal("stop fault was not persisted", st)
				}
				input := JogInput{Action: "diagnose", Seq: 1, Generation: st.Generation, SentAt: clock.Load(),
					Stationary: true, Exclusive: true, TrackingOff: true,
					DiagnosticOptions: DiagnosticOptions{Rounds: 100, Interval: 1000, Axes: "both"}}
				if s.JogInput(input) == nil || !s.JogStatus().PowerCycleRequired {
					t.Fatal("diagnostic access cleared the stop interlock")
				}
			}
			if tc.phase == "fault" {
				in := siderealConsent(clock.Load())
				in.Generation = st.Generation
				if s.JogInput(in) == nil {
					t.Fatal("armed after a fault")
				}
			}
		})
	}
}

func advanceStopChecks(t *testing.T, s *Supervisor, clock *atomic.Int64, all bool) {
	t.Helper()
	elapsed := int64(0)
	for _, target := range []int64{1000, 3000, 5000, 10000} {
		waitJog(t, s, "observing")
		clock.Add(target - elapsed - 1)
		if s.JogStatus().RemainingMS != 1 {
			t.Fatal("early recheck", target)
		}
		clock.Add(1)
		s.mu.Lock()
		s.expireJogLocked(s.now())
		s.mu.Unlock()
		if !all {
			return
		}
		elapsed = target
	}
}

func driveSidereal(t *testing.T, s *Supervisor, clock *atomic.Int64, dev *siderealDevice) {
	t.Helper()
	in := JogInput{Action: "start_sidereal", Generation: s.JogStatus().Generation, Seq: 2, SentAt: clock.Load()}
	if dev.fail == "expired" || dev.fail == "manual" {
		if dev.fail == "expired" {
			in.SentAt = clock.Add(15000)
		} else {
			in.Action = "start"
			in.Direction = "ra+"
		}
		if s.JogInput(in) == nil {
			t.Fatal("invalid start")
		}
		return
	}
	if err := s.JogInput(in); err != nil {
		t.Fatal(err)
	}
	switch dev.fail {
	case "fresh":
		return
	case "released":
		select {
		case <-dev.fresh:
		case <-time.After(time.Second):
			t.Fatal("no firmware recheck")
		}
		s.HaltJog("interrupt")
		return
	}
	waitJog(t, s, "tracking")
	switch dev.fail {
	case "limit":
		for ms := int64(100); ms < mount.SiderealLimit(s.JogStatus().Seconds).Milliseconds(); ms += 100 {
			in.Seq++
			in.SentAt = clock.Add(100)
			in.Action = "keepalive"
			if err := s.JogInput(in); err != nil {
				t.Fatal(ms, err)
			}
		}
		if s.JogStatus().RemainingMS != 100 {
			t.Fatal(s.JogStatus())
		}
		clock.Add(100)
	case "lease":
		clock.Add(500)
	case "interrupt":
		s.HaltJog("interrupt")
	case "repeat":
		if s.JogInput(in) == nil {
			t.Fatal("accepted replay")
		}
	case "close":
		s.CloseJog()
	default:
		s.JogInput(JogInput{Action: "stop"})
	}
}

// The injected clock verifies the full deadlines without real motion.
func TestExtendedTrackingDeadlines(t *testing.T) {
	for _, seconds := range []int{30, 60, 120, 300} {
		var clock atomic.Int64
		clock.Store(1798599403201)
		dev := &siderealDevice{testJogDevice: testJogDevice{fail: "limit", fresh: make(chan struct{})}}
		s := NewJog(func() time.Time { return time.UnixMilli(clock.Load()) }, func(context.Context) (mount.JogDevice, error) { return dev, nil })
		t.Cleanup(s.CloseJog)
		consent := siderealConsent(clock.Load())
		consent.Seconds = seconds
		if err := s.JogInput(consent); err != nil {
			t.Fatal(err)
		}
		waitJog(t, s, "ready")
		driveSidereal(t, s, &clock, dev)
		advanceStopChecks(t, s, &clock, true)
		waitJog(t, s, "done")
		verification := s.JogStatus().StopVerification
		if verification == nil || verification.Status != "encoder_stationary_verified" || len(verification.Checks) != 5 || verification.ElapsedMS != 10000 {
			t.Fatal(verification)
		}
		for i, check := range verification.Checks {
			for _, axis := range check.Axes {
				if axis == nil || axis.Count == nil || (i > 0 && (axis.DeltaCounts == nil || *axis.DeltaCounts != 0 || axis.IntervalMS != check.TargetMS)) {
					t.Fatal(i, check)
				}
			}
		}
		if st := s.JogStatus(); st.Reason != "limit" || st.Seconds != seconds || st.Motion != "UNKNOWN" {
			t.Fatal(st)
		}
	}
}

// A forged profile change revokes the hold. Lost stop ACKs survive a
// reconnect, which must not open a new stream on its own.
func TestProfileChangeAndRecoveryRecheck(t *testing.T) {
	var clock atomic.Int64
	clock.Store(1798599403201)
	trial := &siderealDevice{testJogDevice: testJogDevice{fail: "lost_ack"}}
	zero := &stationaryDevice{}
	var opens atomic.Int32
	s := NewJog(func() time.Time { return time.UnixMilli(clock.Load()) }, func(context.Context) (mount.JogDevice, error) {
		if opens.Add(1) == 1 {
			return trial, nil
		}
		return zero, nil
	})
	defer s.CloseJog()
	s.ConfigureJogInterlock(false, func(bool) error { return nil })
	arm := siderealConsent(clock.Load())
	arm.RateProfile = "Calibration B"
	if err := s.JogInput(arm); err != nil {
		t.Fatal(err)
	}
	waitJog(t, s, "ready")
	input := func(action, profile string, seq uint64) JogInput {
		return JogInput{Action: action, Seq: seq, SentAt: clock.Load(), Generation: s.JogStatus().Generation, RateProfile: profile}
	}
	if err := s.JogInput(input("start_sidereal", "", 2)); err != nil {
		t.Fatal(err)
	}
	waitJog(t, s, "tracking")
	if s.JogInput(input("keepalive", "Calibration C", 3)) == nil {
		t.Fatal("accepted rate switch")
	}
	waitJog(t, s, "fault")
	s.DisconnectJog()
	if st := s.JogStatus(); !st.PowerCycleRequired || st.RateProfile != arm.RateProfile || opens.Load() != 1 {
		t.Fatal(st)
	}
	confirm := input("recover_power_cycle", "", 4)
	confirm.PowerCycled, confirm.Stationary = true, true
	if err := s.JogInput(confirm); err != nil || opens.Load() != 1 {
		t.Fatal(err)
	}
	check := zeroConsent(clock.Load())
	check.Generation = s.JogStatus().Generation
	if err := s.JogInput(check); err != nil {
		t.Fatal(err)
	}
	waitJog(t, s, "observing")
	clock.Add(5000)
	waitJog(t, s, "done")
	st := s.JogStatus()
	if !st.TrackingZero || !stableRecheck(st) || st.ZeroAck != [2]bool{true, true} || st.StopVerificationCompletedAt != clock.Load() || opens.Load() != 2 {
		t.Fatal(st)
	}
}

type stationaryDevice struct{ testZeroRates }

func (d *stationaryDevice) Position(ctx context.Context, axis mount.Axis) (uint32, error) {
	_, err := d.testJogDevice.Position(ctx, axis)
	return uint32(axis), err
}
