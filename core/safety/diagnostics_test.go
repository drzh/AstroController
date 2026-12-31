package safety

import (
	"astrocontroller/core/mount"
	"context"
	"testing"
	"time"
)

type passiveDevice struct {
	testJogDevice
	calls int
	hold  bool
}

func (p *passiveDevice) ProbePosition(ctx context.Context, axis mount.Axis, _ time.Duration) mount.ProbeRow {
	p.calls++
	if p.hold {
		<-ctx.Done()
		return mount.ProbeRow{Status: "cancelled"}
	}
	count := uint32(0xffffff)
	if p.calls > 2 {
		count = 0
	}
	return mount.ProbeRow{Count: &count, Status: "ok"}
}

func TestProbeConsentAndStop(t *testing.T) {
	now := time.Unix(1800000000, 0)
	input := JogInput{Action: "diagnose", SentAt: now.UnixMilli(), Seq: 1, Generation: 1, Stationary: true, TrackingOff: true, Exclusive: true, DiagnosticOptions: DiagnosticOptions{Rounds: 100, Interval: 1000, Axes: "both"}}
	for _, fn := range []func(*JogInput){
		func(i *JogInput) { i.TrackingOff = false }, func(i *JogInput) { i.Stationary = false }, func(i *JogInput) { i.Exclusive = false },
		func(i *JogInput) { i.Rounds = 10 }, func(i *JogInput) { i.Interval = 0 }, func(i *JogInput) { i.Axes = "all" }, func(i *JogInput) { i.RateProfile = "Original" },
	} {
		bad := input
		fn(&bad)
		s := NewJog(func() time.Time { return now }, nil)
		if s.JogInput(bad) == nil {
			t.Fatal(bad)
		}
	}
	for _, action := range []string{"stop", "arm", "disconnect", "latched"} {
		dev := &passiveDevice{hold: true}
		s := NewJog(func() time.Time { return now }, func(context.Context) (mount.JogDevice, error) { return dev, nil })
		s.ConfigureDiagnostics(func(context.Context) (mount.DiagnosticProbe, error) { return dev, nil })
		s.ConfigureJogInterlock(action == "latched", func(bool) error { return nil })
		err := s.JogInput(input)
		if action == "latched" {
			if err == nil {
				t.Fatal("diagnostics bypassed latch")
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		waitJog(t, s, "diagnosing")
		switch action {
		case "stop":
			s.JogInput(JogInput{Action: "stop"})
		case "disconnect":
			s.DisconnectJog()
		case "arm":
			next := siderealConsent(now.UnixMilli())
			next.Generation = s.JogStatus().Generation
			if s.JogInput(next) == nil {
				t.Fatal("started during diagnostics")
			}
		}
		waitJog(t, s, "done")
		if dev.moves != 0 || dev.zeros != 0 || dev.versionCalls != 0 || dev.calls > 1 {
			t.Fatal(dev)
		}
	}
}

func TestDiagnosticMotionAndLimits(t *testing.T) {
	for _, n := range []int{100, 300, 1000, 3000} {
		for _, ms := range []int{500, 1000, 2000} {
			for _, axes := range []string{"RA", "DEC", "both"} {
				if !(DiagnosticOptions{Rounds: n, Interval: ms, Axes: axes}).valid() {
					t.Fatal(n, ms, axes)
				}
			}
		}
	}
	d := Diagnostics{DiagnosticOptions: DiagnosticOptions{Rounds: 2, Axes: "both"}}
	dev := &passiveDevice{}
	run := diagnosticSession{report: &d, open: func(context.Context) (mount.DiagnosticProbe, error) { return dev, nil }, wait: diagnosticWait, publish: func(Diagnostics) {}}
	reason := run.run(t.Context())
	if reason != "encoder_motion" || d.Queries != 3 || d.Rows[2].Delta != 1 || d.OK != 3 || dev.moves+dev.zeros != 0 {
		t.Fatal(reason, d)
	}
}

func TestDiagnosticHistogramBoundaries(t *testing.T) {
	rtt := diagnosticStats([]int64{30, 100, 101, 300, 301, 400, 401, 800, 801, 1500, 1501, 3000, 3001})
	if rtt.Histogram != [7]int{2, 2, 2, 2, 2, 2, 1} || rtt.Median != 401 || rtt.Min != 30 || rtt.Max != 3001 || rtt.P95 != 3001 || rtt.P995 != 3001 {
		t.Fatal(rtt)
	}
	for _, v := range []int{800, 1500, 3000, 5000} {
		if !(DiagnosticOptions{Rounds: 300, Interval: 1000, Axes: "both", TimeoutMS: v}).valid() {
			t.Fatal(v)
		}
	}
	if (DiagnosticOptions{Rounds: 300, Interval: 1000, Axes: "both", TimeoutMS: 3001}).valid() {
		t.Fatal("arbitrary deadline")
	}
}
