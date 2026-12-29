package safety_test

import (
	"astrocontroller/core/mount"
	"astrocontroller/core/safety"
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

type zeroFake struct {
	calls  []string
	fail   int
	cancel context.CancelFunc
}

func (z *zeroFake) Version(ctx context.Context, axis mount.Axis) (string, error) {
	z.calls = append(z.calls, []string{"readRA", "readDEC"}[axis])
	if len(z.calls) == z.fail {
		return "5.08", nil
	}
	return "5.07", nil
}
func (z *zeroFake) ManualZero(ctx context.Context, axis mount.Axis) error {
	z.calls = append(z.calls, []string{"zeroRA", "zeroDEC"}[axis])
	if z.cancel != nil {
		z.cancel()
	}
	if len(z.calls) == z.fail {
		return errors.New("no reply")
	}
	return nil
}

func TestZeroConsentAndOrder(t *testing.T) {
	now := time.Unix(1798504120, 0)
	supervisor := safety.NewZeroCheck(func() time.Time { return now })
	consent := safety.ZeroConsent{SafeSetup: true, PowerReady: true, Exclusive: true, ConfirmZeroOnly: true, SentAt: now.UnixMilli()}
	for i := range 6 {
		bad := consent
		switch i {
		case 0:
			bad.SafeSetup = false
		case 1:
			bad.PowerReady = false
		case 2:
			bad.Exclusive = false
		case 3:
			bad.ConfirmZeroOnly = false
		case 4:
			bad.SentAt -= 5001
		case 5:
			bad.SentAt++
		}
		got, err := supervisor.VerifyManualZero(t.Context(), bad, nil)
		if !errors.Is(err, safety.ErrConsent) || got.Motion != "UNKNOWN" {
			t.Fatal(i, got, err)
		}
	}
	steps := []string{"readRA", "readDEC", "zeroRA", "zeroDEC"}
	for fail := 1; fail <= 6; fail++ {
		ctx, cancel := context.WithCancel(t.Context())
		dev := &zeroFake{fail: fail}
		closed := 0
		if fail == 6 {
			dev.cancel = cancel
		}
		got, err := supervisor.VerifyManualZero(ctx, consent, func(context.Context) (safety.ZeroDevice, func(), error) {
			if _, e := supervisor.VerifyManualZero(ctx, consent, nil); !errors.Is(e, safety.ErrConsent) {
				t.Fatal("parallel test allowed")
			}
			return dev, func() { closed++ }, nil
		})
		cancel()
		expected := min(fail, 4)
		if fail == 6 {
			expected = 3
		}
		if (fail == 6) != (err != nil) || closed != 1 || !reflect.DeepEqual(dev.calls, steps[:expected]) ||
			got.Motion != "UNKNOWN" || got.RA.Ack != (fail > 3) || got.DEC.Ack != (fail == 5) {
			t.Fatal(fail, dev.calls, got, err)
		}
	}
}
