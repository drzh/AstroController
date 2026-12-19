package safety_test

import (
	"astrocontroller/core/safety"
	"astrocontroller/simulator"
	"math"
	"testing"
	"time"
)

type demo struct {
	*safety.Supervisor
	now time.Time
	seq uint64
}

func setup(t *testing.T) *demo {
	d := &demo{now: time.Unix(12345, 0)}
	d.Supervisor = safety.New(&simulator.Motor{Firmware: [2]string{"5.07", "5.07"}}, func() time.Time { return d.now })
	if s := d.Status("a"); s.Connection != "DISCONNECTED" || s.Motion != "OFF" {
		t.Fatal(s)
	}
	d.do(t, "connect")
	if err := d.Apply("a", d.intent("manual")); err == nil {
		t.Fatal("read-only")
	}
	d.do(t, "authorize")
	return d
}
func (d *demo) intent(action string) safety.Intent {
	d.seq++
	return safety.Intent{Action: action, SentAt: d.now.UnixMilli(), Generation: d.Status("a").Generation, Seq: d.seq, Speed: 1, Direction: "dec+", Mode: "solar"}
}
func (d *demo) do(t *testing.T, action string) {
	t.Helper()
	if err := d.Apply("a", d.intent(action)); err != nil {
		t.Fatal(action, err)
	}
}
func TestBounds(t *testing.T) {
	for _, duration := range []time.Duration{safety.Lease, safety.Limit} {
		d := setup(t)
		d.do(t, "manual")
		if duration == safety.Limit {
			for i := 1; i < 20; i++ {
				d.now = d.now.Add(100 * time.Millisecond)
				d.do(t, "manual")
			}
			d.now = d.now.Add(100 * time.Millisecond)
		} else {
			d.now = d.now.Add(duration)
		}
		s := d.Status("a")
		if s.Motion != "OFF" || !s.NeutralRequired || s.Position.DEC != duration.Seconds()/60 {
			t.Fatal(s)
		}
		if d.Apply("a", d.intent("manual")) == nil {
			t.Fatal("restarted while held")
		}
		d.do(t, "release")
		d.do(t, "manual")
		d.do(t, "release")
	}
}
func TestOwnershipAndStop(t *testing.T) {
	d := setup(t)
	if d.Apply("b", d.intent("authorize")) == nil || d.Apply("b", d.intent("manual")) == nil {
		t.Fatal("second owner")
	}
	m := d.intent("manual")
	if d.Apply("a", m) != nil || d.Apply("a", m) == nil {
		t.Fatal("duplicate")
	}
	stale := d.intent("manual")
	stale.SentAt -= 501
	if d.Apply("a", stale) == nil {
		t.Fatal("expired")
	}
	late := d.intent("manual")
	if d.Apply("b", safety.Intent{Action: "stop"}) != nil || d.Apply("a", late) == nil {
		t.Fatal("stop precedence")
	}
	d.do(t, "tracking")
	policy := d.intent("manual-policy")
	enabled := false
	policy.Enabled = &enabled
	if d.Apply("a", policy) != nil || d.Apply("a", d.intent("manual")) == nil {
		t.Fatal("manual policy ignored")
	}
	d.now = d.now.Add(time.Minute)
	if s := d.Status("a"); s.Position.RA != 0.25 {
		t.Fatal(s)
	}
	d.Close("a")
	d.do(t, "connect")
	if s := d.Status("a"); s.Owner || s.Motion != "OFF" || s.Connection != "READ_ONLY" {
		t.Fatal(s)
	}
}
func TestStopFailure(t *testing.T) {
	d := setup(t)
	d.do(t, "tracking")
	d.do(t, "fail-stop")
	if d.Apply("b", safety.Intent{Action: "stop"}) == nil {
		t.Fatal("expected failure")
	}
	d.now = d.now.Add(time.Minute)
	if s := d.Status("a"); s.Motion != "UNKNOWN" || s.Owner || s.Position.RA == 0 {
		t.Fatal(s)
	}
	d.do(t, "stop")
	if s := d.Status("a"); s.Motion != "OFF" || s.Connection != "READ_ONLY" {
		t.Fatal(s)
	}
}
func TestDirections(t *testing.T) {
	d := setup(t)
	for _, dir := range []string{"ra+", "ra-", "dec+", "dec-"} {
		in := d.intent("manual")
		in.Direction = dir
		if d.Apply("a", in) != nil {
			t.Fatal(dir)
		}
		d.now = d.now.Add(100 * time.Millisecond)
		d.do(t, "release")
	}
	d.do(t, "disconnect")
	if d.Status("a").Owner {
		t.Fatal("owner retained")
	}
}

func TestWatchdogWithoutClientAndInterrupt(t *testing.T) {
	d := setup(t)
	d.do(t, "manual")
	d.now = d.now.Add(safety.Lease)
	d.Check()
	if p := d.Status("a"); !p.NeutralRequired || p.Motion != "OFF" {
		t.Fatal(p)
	}
	d.do(t, "release")
	d.do(t, "tracking")
	if d.Apply("b", safety.Intent{Action: "interrupt"}) != nil || d.Status("a").Motion != "TRACKING" {
		t.Fatal("observer interrupted owner")
	}
	d.do(t, "interrupt")
	if d.Status("a").Motion != "OFF" {
		t.Fatal("owner interruption failed")
	}
}

func TestDisconnectWithUnconfirmedStop(t *testing.T) {
	d := setup(t)
	d.do(t, "tracking")
	d.do(t, "fail-stop")
	d.Close("a")
	d.now = d.now.Add(time.Minute)
	if p := d.Status("b"); p.Connection != "FAULT" || p.Motion != "UNKNOWN" || p.Position.RA == 0 {
		t.Fatal(p)
	}
	if d.Apply("b", d.intent("connect")) == nil {
		t.Fatal("reconnected without confirmed stop")
	}
	d.do(t, "stop")
	d.do(t, "disconnect")
	d.do(t, "connect")
	if d.Status("b").Motion != "OFF" {
		t.Fatal("unexpected recovery")
	}
}

func TestSimulatedFaults(t *testing.T) {
	for _, fault := range []string{"link-loss", "link-loss-running", "lost-ack", "drop-heartbeats"} {
		t.Run(fault, func(t *testing.T) {
			d := setup(t)
			if fault != "drop-heartbeats" {
				d.do(t, "tracking")
			}
			in := d.intent("simulate")
			in.Fault = fault
			if d.Apply("b", in) == nil {
				t.Fatal("viewer injected fault")
			}
			err := d.Apply("a", in)
			if fault == "link-loss-running" {
				if err == nil {
					t.Fatal("expected unknown status")
				}
			} else if err != nil {
				t.Fatal(err)
			}
			if fault == "drop-heartbeats" {
				for range 5 {
					d.do(t, "manual")
					d.now = d.now.Add(100 * time.Millisecond)
				}
				d.Check()
				if s := d.Status("a"); s.Motion != "OFF" || !s.NeutralRequired || s.Fault != "" {
					t.Fatal(s)
				}
				return
			}
			if fault == "lost-ack" && d.Apply("a", d.intent("stop")) == nil {
				t.Fatal("lost ACK reported success")
			}
			d.now = d.now.Add(time.Minute)
			s := d.Status("a")
			if fault == "link-loss" {
				if s.Motion != "OFF" || s.Connection != "DISCONNECTED" {
					t.Fatal(s)
				}
			} else {
				if s.Motion != "UNKNOWN" || s.Owner || (s.Position.RA > 0) != (fault == "link-loss-running") {
					t.Fatal(s)
				}
				d.do(t, "stop")
				if d.Status("a").Connection != "READ_ONLY" {
					t.Fatal("missing recovery")
				}
			}
		})
	}
}

func TestTrackingCorrection(t *testing.T) {
	for _, axis := range []string{"ra+", "ra-", "dec+", "dec-"} {
		t.Run(axis, func(t *testing.T) {
			d := setup(t)
			if !d.Status("a").ManualDuringTracking {
				t.Fatal("expected enabled default")
			}
			track := d.intent("tracking")
			track.South = true
			if err := d.Apply("a", track); err != nil {
				t.Fatal(err)
			}
			m := d.intent("manual")
			m.Direction = axis
			if err := d.Apply("a", m); err != nil {
				t.Fatal(err)
			}
			policy := d.intent("manual-policy")
			policy.Enabled = new(bool)
			if d.Apply("a", policy) == nil {
				t.Fatal("changed policy during manual motion")
			}
			d.now = d.now.Add(300 * time.Millisecond)
			d.do(t, "release")
			d.now = d.now.Add(700 * time.Millisecond)
			s := d.Status("a")
			if s.Motion != "TRACKING" || s.Mode != "solar" || s.Rate != -15 || s.Speed != 0 || s.Direction != "" {
				t.Fatal(s)
			}
			expected := map[string]float64{"ra+": 18, "ra-": -18, "dec+": 18, "dec-": -18}
			ra, dec := -15.0, 0.0
			if axis[0] == 'r' {
				ra += expected[axis]
			} else {
				dec += expected[axis]
			}
			for _, v := range []float64{s.Position.RA - ra/3600, s.Position.DEC - dec/3600} {
				if math.Abs(math.Remainder(v, 360)) > 1e-10 {
					t.Fatalf("%s wrong displacement %v", axis, s)
				}
			}
		})
	}
}

func TestCorrectionStopPaths(t *testing.T) {
	for _, event := range []string{"stop", "timeout", "disconnect", "interrupt", "fail-stop", "lost-ack"} {
		t.Run(event, func(t *testing.T) {
			d := setup(t)
			d.do(t, "tracking")
			if event == "fail-stop" || event == "lost-ack" {
				in := d.intent("simulate")
				in.Fault = event
				if err := d.Apply("a", in); err != nil {
					t.Fatal(err)
				}
			}
			d.do(t, "manual")
			old := d.intent("manual")
			switch event {
			case "timeout":
				d.now = d.now.Add(safety.Lease)
				d.Check()
			case "fail-stop", "lost-ack":
				if d.Apply("a", d.intent("release")) == nil || d.Status("a").Motion != "UNKNOWN" {
					t.Fatal("unconfirmed stop")
				}
				d.do(t, "stop")
			default:
				d.do(t, event)
			}
			if d.Apply("a", old) == nil {
				t.Fatal("replayed stale correction")
			}
			if s := d.Status("a"); s.Motion != "OFF" || s.Mode != "off" || s.Rate != 0 {
				t.Fatal(s)
			}
		})
	}
}

// Repeated DEC lease renewals must not affect RA position or rate, even
// across the zero-degree boundary or at the highest manual speed.
func TestDECLeavesTrackingRateUnchanged(t *testing.T) {
	for _, mode := range []string{"sidereal", "solar", "lunar", "custom"} {
		for _, south := range []bool{false, true} {
			for _, direction := range []string{"dec+", "dec-"} {
				for speed := 1; speed <= 4; speed++ {
					d := setup(t)
					track := d.intent("tracking")
					track.Mode, track.South, track.Multiplier = mode, south, 1.25
					if err := d.Apply("a", track); err != nil {
						t.Fatal(err)
					}
					start := d.now
					base := d.Status("a").Rate
					check := func(wantDEC float64) {
						t.Helper()
						p := d.Status("a")
						elapsed := d.now.Sub(start).Seconds()
						errorArcsec := math.Remainder(p.Position.RA-base*elapsed/3600, 360) * 3600
						if math.Abs(errorArcsec) > 1e-8 || p.AxisRates.RA != base || p.AxisRates.DEC != wantDEC {
							t.Fatalf("%s south=%v %s speed=%d at %gs: motion=%s rate=%+v RA error=%g", mode, south, direction, speed, elapsed, p.Motion, p.AxisRates, errorArcsec)
						}
					}
					d.now = d.now.Add(750 * time.Millisecond)
					check(0)
					dec := 60 * float64(speed)
					if direction == "dec-" {
						dec = -dec
					}
					for range 15 {
						input := d.intent("manual")
						input.Direction, input.Speed = direction, speed
						if err := d.Apply("a", input); err != nil {
							t.Fatal(err)
						}
						d.now = d.now.Add(100 * time.Millisecond)
						check(dec)
					}
					d.do(t, "release")
					d.now = d.now.Add(time.Second)
					check(0)
				}
			}
		}
	}
}
