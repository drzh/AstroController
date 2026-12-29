package safety

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"astrocontroller/core/mount"
)

type testJogDevice struct {
	versionCalls, zeros, moves int
	fail                       string
	axis                       mount.Axis
	positive                   bool
	fresh                      chan struct{}
	closed                     bool
}

func (d *testJogDevice) Version(ctx context.Context, a mount.Axis) (string, error) {
	d.versionCalls++
	if d.fail == "version" && a == mount.DEC || d.fail == "fresh" && d.versionCalls == 3 {
		return "5.08", nil
	}
	if d.fail == "released" && d.versionCalls == 3 {
		close(d.fresh)
		<-ctx.Done()
		return "", ctx.Err()
	}
	return "5.07", nil
}
func (d *testJogDevice) ManualZero(ctx context.Context, a mount.Axis) error {
	d.zeros++
	if d.fail == "zero" {
		return context.DeadlineExceeded
	}
	return nil
}
func (d *testJogDevice) Jog(a mount.Axis, b bool, stop <-chan struct{}, started func()) mount.JogResult {
	d.moves++
	d.axis = a
	d.positive = b
	started()
	<-stop
	return mount.JogResult{Attempted: true, StartAck: true, RA: true, DEC: d.fail != "fault"}
}
func (d *testJogDevice) Close() { d.closed = true }

func waitJog(t *testing.T, s *Supervisor, phase string) {
	t.Helper()
	until := time.Now().Add(2 * time.Second)
	for time.Now().Before(until) {
		if s.JogStatus().Phase == phase {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("waiting for %s, got %+v", phase, s.JogStatus())
}

func TestJogInterlocks(t *testing.T) {
	for _, mode := range []string{"version", "zero", "fresh", "released", "expired", "stale", "repeat", "wrong_axis", "lease", "limit", "close", "interrupt", "fault", "stop"} {
		t.Run(mode, func(t *testing.T) {
			var clock atomic.Int64
			clock.Store(1798508654518)
			dev := &testJogDevice{fail: mode, fresh: make(chan struct{})}
			s := NewJog(func() time.Time { return time.UnixMilli(clock.Load()) }, func(context.Context) (mount.JogDevice, error) { return dev, nil })
			defer s.CloseJog()
			arm := JogInput{Action: "arm", Generation: 1, Seq: 1, SentAt: clock.Load(), Clear: true, Power: true, Stationary: true, Exclusive: true, AcceptMotion: true}
			if err := s.JogInput(arm); err != nil {
				t.Fatal(err)
			}
			if mode == "version" || mode == "zero" {
				waitJog(t, s, "locked")
				if dev.moves != 0 || !dev.closed || mode == "version" && dev.zeros != 0 {
					t.Fatal(dev)
				}
				return
			}
			waitJog(t, s, "ready")
			in := JogInput{Action: "start", Direction: "dec-", Generation: s.JogStatus().Generation, Seq: 2, SentAt: clock.Load()}
			if mode == "expired" {
				clock.Add(15000)
			}
			if mode == "stale" {
				in.Generation--
			}
			err := s.JogInput(in)
			switch mode {
			case "released":
				select {
				case <-dev.fresh:
				case <-time.After(time.Second):
					t.Fatal("no check")
				}
				s.JogInput(JogInput{Action: "release"})
				fallthrough
			case "fresh", "expired", "stale":
				waitJog(t, s, "locked")
				if dev.moves != 0 || !dev.closed {
					t.Fatal(dev)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			waitJog(t, s, "held")
			in.Action = "hold"
			switch mode {
			case "repeat":
				s.JogInput(in)
			case "wrong_axis":
				in.Seq++
				in.Direction = "ra+"
				s.JogInput(in)
			case "lease":
				clock.Add(501)
			case "limit":
				for range 19 {
					in.Seq++
					in.SentAt = clock.Add(100)
					if s.JogInput(in) != nil {
						t.Fatal("lost lease")
					}
				}
				clock.Add(101)
			case "close":
				s.CloseJog()
			case "interrupt":
				s.HaltJog("interrupt")
			default:
				s.JogInput(JogInput{Action: "stop"})
			}
			if mode == "fault" {
				waitJog(t, s, "fault")
				arm.Generation = s.JogStatus().Generation
				if s.JogInput(arm) == nil {
					t.Fatal("fault rearmed")
				}
			} else {
				waitJog(t, s, "done")
			}
			if dev.moves != 1 || dev.zeros != 2 || dev.versionCalls != 3 || !dev.closed || dev.axis != mount.DEC || dev.positive || s.JogStatus().Motion != "UNKNOWN" {
				t.Fatal(dev)
			}
			if s.JogInput(arm) == nil {
				t.Fatal("stale input accepted")
			}
		})
	}
}

func TestJogConsent(t *testing.T) {
	now := time.UnixMilli(1798508654518)
	for i := range 9 {
		s := NewJog(func() time.Time { return now }, nil)
		in := JogInput{Generation: 1, Seq: 1, SentAt: now.UnixMilli(), Action: "arm", Clear: true, Exclusive: true, Stationary: true, Power: true, AcceptMotion: true}
		switch i {
		case 0:
			in.Clear = false
		case 1:
			in.Exclusive = false
		case 2:
			in.Stationary = false
		case 3:
			in.Power = false
		case 4:
			in.AcceptMotion = false
		case 5:
			in.SentAt -= 251
		case 6:
			in.SentAt++
		case 7:
			in.Direction = "ra+"
		case 8:
			in.Action = "start"
		}
		if s.JogInput(in) == nil || s.JogStatus().Phase != "locked" {
			t.Fatal(i)
		}
	}
}
