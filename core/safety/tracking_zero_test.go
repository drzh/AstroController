package safety

import (
	"context"
	"errors"
	"io"
	"sync/atomic"
	"testing"
	"time"

	"astrocontroller/core/mount"
)

type testZeroRates struct {
	testJogDevice
	calls []mount.Axis
}

func (d *testZeroRates) TrackingZero(ctx context.Context, axis mount.Axis) error {
	if len(d.positions) != 2 || d.versionCalls != 2 {
		panic("tracking zero before preflight")
	}
	d.calls = append(d.calls, axis)
	if d.fail == "ra" && axis == mount.RA || d.fail == "dec" && axis == mount.DEC {
		return context.DeadlineExceeded
	}
	if d.fail == "interrupt" {
		close(d.fresh)
		<-ctx.Done()
		return ctx.Err()
	}
	return nil
}

func zeroConsent(at int64) JogInput {
	return JogInput{Action: "tracking_zero", Generation: 1, Seq: 1, SentAt: at, Clear: true, Power: true,
		Stationary: true, Exclusive: true, AcceptTrackingZero: true}
}

func TestFirmwareIssue(t *testing.T) {
	for _, tc := range []struct {
		err  error
		kind string
	}{
		{context.DeadlineExceeded, "timeout"},
		{io.EOF, "connection_lost"},
		{io.ErrUnexpectedEOF, "connection_lost"},
		{context.Canceled, "cancelled"},
		{errors.New("bad checksum"), "exchange_failed"},
	} {
		got := firmwareIssue(mount.DEC, 705*time.Millisecond, tc.err)
		if got.Axis != "DEC" || got.ElapsedMS != 705 || got.Kind != tc.kind {
			t.Fatal(got)
		}
	}
}

func TestSeparateTrackingZeroConsent(t *testing.T) {
	now := time.UnixMilli(1798508654518)
	for _, mutate := range []func(*JogInput){
		func(in *JogInput) { in.AcceptTrackingZero = false },
		func(in *JogInput) { in.AcceptMotion = true },
		func(in *JogInput) { in.Rate = 1 },
		func(in *JogInput) { in.Direction = "ra+" },
		func(in *JogInput) { in.Clear = false },
		func(in *JogInput) { in.Power = false },
		func(in *JogInput) { in.Exclusive = false },
		func(in *JogInput) { in.Stationary = false },
		func(in *JogInput) { in.SentAt -= 251 },
		func(in *JogInput) { in.Action = "arm"; in.AcceptMotion = true; in.Rate = 6 },
	} {
		s := NewJog(func() time.Time { return now }, nil)
		in := zeroConsent(now.UnixMilli())
		mutate(&in)
		if s.JogInput(in) == nil || s.JogStatus().Phase != "locked" {
			t.Fatal(in)
		}
	}
}

func TestTrackingZeroSequence(t *testing.T) {
	for _, mode := range []string{"normal", "version", "baseline", "ra", "dec", "post", "cancel_wait", "interrupt", "manual_conflict"} {
		t.Run(mode, func(t *testing.T) {
			var clock atomic.Int64
			clock.Store(1798508654518)
			dev := &testZeroRates{testJogDevice: testJogDevice{fail: mode, fresh: make(chan struct{})}}
			s := NewJog(func() time.Time { return time.UnixMilli(clock.Load()) }, func(ctx context.Context) (mount.JogDevice, error) { return dev, nil })
			defer s.CloseJog()
			if err := s.JogInput(zeroConsent(clock.Load())); err != nil {
				t.Fatal(err)
			}
			wantPhase, writes, reads := "done", 2, 6
			switch mode {
			case "version":
				wantPhase, writes, reads = "locked", 0, 0
			case "baseline":
				wantPhase, writes, reads = "locked", 0, 1
			case "ra":
				wantPhase, writes, reads = "fault", 1, 2
			case "dec":
				wantPhase, writes, reads = "fault", 2, 2
			case "post":
				reads = 3
			case "interrupt":
				select {
				case <-dev.fresh:
				case <-time.After(time.Second):
					t.Fatal("did not attempt RA zero")
				}
				s.HaltJog("interrupt")
				wantPhase, writes, reads = "fault", 1, 2
			default:
				waitJog(t, s, "observing")
				clock.Add(4999)
				if s.JogStatus().RemainingMS != 1 {
					t.Fatal("early recheck")
				}
				switch mode {
				case "cancel_wait":
					s.CloseJog()
					reads = 4
				case "manual_conflict":
					if s.JogInput(JogInput{Action: "start", Direction: "ra+", Generation: s.JogStatus().Generation, SentAt: clock.Load(), Seq: 2}) == nil {
						t.Fatal("manual input accepted")
					}
					reads = 4
				default:
					clock.Add(1)
				}
			}
			waitJog(t, s, wantPhase)
			st := s.JogStatus()
			if !st.TrackingZero || st.Motion != "UNKNOWN" || !dev.closed || dev.moves != 0 || dev.zeros != 0 || len(dev.calls) != writes || len(dev.positions) != reads {
				t.Fatalf("%+v %+v", st, dev)
			}
			for i, a := range dev.calls {
				if int(a) != i {
					t.Fatal("wrong order", dev.calls)
				}
			}
			if wantPhase == "fault" {
				in := zeroConsent(clock.Load())
				in.Generation = st.Generation
				if s.JogInput(in) == nil {
					t.Fatal("retried after fault")
				}
			}
			if mode == "normal" {
				if st.ZeroAck != [2]bool{true, true} || st.FollowUp[0].At-st.After[0].At != 5000 {
					t.Fatal(st)
				}
			}
		})
	}
}
