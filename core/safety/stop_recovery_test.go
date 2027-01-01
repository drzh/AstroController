package safety

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"astrocontroller/core/mount"
)

type interruptedStopDevice struct {
	siderealDevice
	now    Clock
	failAt int
}

func (d *interruptedStopDevice) Position(_ context.Context, axis mount.Axis) (uint32, error) {
	d.positions = append(d.positions, axis)
	if len(d.positions) == d.failAt {
		return 0, context.DeadlineExceeded
	}
	return [2]uint32{0xffffff, 17}[axis], nil
}
func (d *interruptedStopDevice) SiderealNorth(trial mount.SiderealTrial, stop <-chan struct{}, started func()) mount.JogResult {
	result := d.siderealDevice.SiderealNorth(trial, stop, started)
	result.CommandIntervalMS = 299878 // User summary, not an original capture.
	result.StopConfirmationMS = 73
	result.ZeroConfirmedAt = d.now().UnixMilli()
	return result
}

type verificationProbe struct {
	now    Clock
	mode   string
	closed bool
	calls  int
}

func (p *verificationProbe) ProbePosition(ctx context.Context, axis mount.Axis, limit time.Duration) mount.ProbeRow {
	if p.closed || limit != 3*time.Second || ctx.Err() != nil {
		panic("invalid position-only query")
	}
	p.calls++
	count := [2]uint32{0xffffff, 17}[axis]
	if p.mode == "drift" && axis == mount.RA {
		count = 0
	}
	if p.mode == "stale" {
		return mount.ProbeRow{Status: "invalid", RX: "3b0410200601c5"}
	}
	now := p.now().UnixMilli()
	return mount.ProbeRow{Count: &count, Status: "ok", TxAt: now, RXAt: now}
}
func (p *verificationProbe) Close() { p.closed = true }

func advanceStopStage(t *testing.T, s *Supervisor, clock *atomic.Int64, elapsed int64) {
	t.Helper()
	waitJog(t, s, "observing")
	clock.Add(elapsed - 1)
	if s.JogStatus().RemainingMS != 1 {
		t.Fatalf("early verification at %d: %+v", elapsed, s.JogStatus())
	}
	clock.Add(1)
	s.mu.Lock()
	s.expireJogLocked(s.now())
	s.mu.Unlock()
}

func TestSyntheticPostStopRecovery(t *testing.T) {
	for _, mode := range []string{"verified", "exhausted", "drift", "stale", "cancel", "close", "baseline_missing"} {
		t.Run(mode, func(t *testing.T) {
			var timeMS atomic.Int64
			timeMS.Store(1798599403201)
			now := func() time.Time { return time.UnixMilli(timeMS.Load()) }
			device := &interruptedStopDevice{failAt: 10, now: now}
			if mode == "baseline_missing" {
				device.failAt = 3
			}
			s := NewJog(now, func(context.Context) (mount.JogDevice, error) { return device, nil })
			defer s.CloseJog()
			var locked atomic.Bool
			s.ConfigureJogInterlock(false, func(value bool) error { locked.Store(value); return nil })
			probe := &verificationProbe{now: now, mode: mode}
			dials := 0
			blocked := make(chan struct{})
			s.jog.stopRecoveryWait = func(ctx context.Context, delay time.Duration) bool {
				if mode == "cancel" || mode == "close" {
					close(blocked)
					<-ctx.Done()
					return false
				}
				timeMS.Add(delay.Milliseconds())
				return ctx.Err() == nil
			}
			s.ConfigureDiagnostics(func(ctx context.Context) (mount.DiagnosticProbe, error) {
				if !device.closed {
					t.Error("motion socket was not closed first")
				}
				deadline, ok := ctx.Deadline()
				if !ok || time.Until(deadline) > 3*time.Second {
					t.Error("unbounded dial")
				}
				dials++
				if mode == "exhausted" {
					return nil, errors.New("test dial failed")
				}
				return probe, nil
			})
			in := siderealConsent(timeMS.Load())
			in.Seconds = 300
			if err := s.JogInput(in); err != nil {
				t.Fatal(err)
			}
			waitJog(t, s, "ready")
			driveSidereal(t, s, &timeMS, &device.siderealDevice)
			if mode != "baseline_missing" {
				for _, elapsed := range []int64{1000, 2000, 2000} {
					advanceStopStage(t, s, &timeMS, elapsed)
				}
			}
			switch mode {
			case "verified", "baseline_missing":
				for _, elapsed := range []int64{1000, 2000, 2000, 5000} {
					advanceStopStage(t, s, &timeMS, elapsed)
				}
			case "cancel", "close":
				select {
				case <-blocked:
				case <-time.After(time.Second):
					t.Fatal("recovery never started")
				}
				if mode == "close" {
					s.CloseJog()
				} else {
					s.HaltJog("stop")
				}
			}
			phase := "fault"
			if mode == "verified" {
				phase = "done"
			}
			waitJog(t, s, phase)
			st := s.JogStatus()
			ver := st.StopVerification
			if ver == nil || ver.Recovery == nil || device.trials != 1 || st.Motion != "UNKNOWN" || st.Result.StopConfirmationMS != 73 {
				t.Fatal(st)
			}
			recovery := ver.Recovery
			if locked.Load() != (mode != "verified") || st.PowerCycleRequired != locked.Load() {
				t.Fatal("unsafe interlock", st)
			}
			if mode != "baseline_missing" && (recovery.OriginalChecks[3].Axes[1].Result != "timeout" ||
				recovery.OriginalBaseline[0].Count != 0xffffff || recovery.OriginalBaseline[1].Count != 17) {
				t.Fatal(recovery)
			}
			switch mode {
			case "verified", "baseline_missing":
				want := "encoder_stationary_verified_after_recovery"
				if mode == "baseline_missing" {
					want = "stationary_baseline_missing"
				}
				if ver.Status != want || recovery.Outcome != "recovered" || len(ver.Checks) != 5 || probe.calls != 10 || !probe.closed ||
					dials != 1 || recovery.GapTo <= recovery.GapFrom || ver.Checks[4].Axes[1].Generation != 2 {
					t.Fatal(ver, recovery, probe)
				}
			case "exhausted":
				if dials != 5 || len(recovery.Attempts) != 5 || recovery.Outcome != "exhausted" {
					t.Fatal(recovery)
				}
			case "drift", "stale":
				want := "encoder_motion_detected"
				if mode == "stale" {
					want = "generation_contamination"
				}
				if recovery.Outcome != want || probe.calls != 1 || dials != 1 || !probe.closed {
					t.Fatal(recovery, probe)
				}
				if mode == "drift" && *recovery.Attempts[0].Checks[0].Axes[0].DeltaCounts != 1 {
					t.Fatal(recovery)
				}
			default:
				if dials != 0 || recovery.Outcome != "cancelled" {
					t.Fatal(recovery, dials)
				}
			}
		})
	}
}

func TestLiveDurationPolicyKeepsLongStagesLocked(t *testing.T) {
	for _, seconds := range []int{600, 900, 1800, 3600} {
		if mount.SiderealLimit(seconds) != 0 || mount.TrackingDurationLimit(seconds, true) != time.Duration(seconds)*time.Second {
			t.Fatal(seconds)
		}
	}
}

func TestStopRecoveryBudgetExpiresDuringDial(t *testing.T) {
	s := NewJog(time.Now, nil)
	s.jog.stopRecoveryWait = func(ctx context.Context, _ time.Duration) bool { return ctx.Err() == nil }
	attempts := 0
	s.ConfigureDiagnostics(func(ctx context.Context) (mount.DiagnosticProbe, error) {
		attempts++
		<-ctx.Done()
		return nil, ctx.Err()
	})
	start := time.Now()
	const budget = 25 * time.Millisecond
	s.recoverStopChecks(t.Context(), nil, start, [2]*mount.JogPosition{}, nil, "timeout", budget)
	v := s.JogStatus().StopVerification
	if v.Recovery.Outcome != "budget_exhausted" || v.Status != "stationary_verification_failed" ||
		attempts != 1 || len(v.Recovery.Attempts) != 1 || time.Since(start) < budget {
		t.Fatal(v, attempts)
	}
}

func TestCommunicationWindowAndFaultIndependence(t *testing.T) {
	now := time.UnixMilli(1800000000000)
	m := communicationMonitor{}
	for _, reading := range []struct {
		age int64
		rtt int64
	}{{61000, 2999}, {59000, 30}, {1800, 99}, {1100, 628}} {
		status := "ok"
		if reading.rtt > 400 {
			status = "late"
		}
		m.queried(now.UnixMilli()-reading.age, reading.rtt, status)
	}
	m.queried(now.UnixMilli(), 0, "timeout")
	st := JogState{Motion: "UNKNOWN", Phase: "fault"}
	got := m.snapshot(st, now)
	if got.State != "FAULT_LOCKED" || got.WindowSamples != 3 || got.P95MS != 628 || got.MedianMS != 99 ||
		got.ConsecutiveTimeouts != 1 || got.HardTimeouts != 1 || got.Late != 2 || st.Motion != "UNKNOWN" {
		t.Fatal(got)
	}
	next := m.snapshot(st, now.Add(time.Minute))
	if next.WindowSamples != 0 || next.P95MS != 0 || next.State != "FAULT_LOCKED" {
		t.Fatal(next)
	}
}
