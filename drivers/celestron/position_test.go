package celestron_test

import (
	"math"
	"testing"
	"time"

	"astrocontroller/drivers/celestron"
)

func TestPositionChanges(t *testing.T) {
	for _, tc := range []struct {
		a, b  uint32
		delta int
	}{
		{0, 0, 0}, {0xfffffe, 1, 3}, {1, 0xfffffe, -3}, {0, 0xffffff, -1}, {0x04ae55, 0x04b23a, 997},
	} {
		got, ok := celestron.ComparePositions(tc.a, tc.b, 5*time.Second)
		want := float64(tc.delta) * 1296000 / 16777216
		if !ok || got.DeltaCounts != tc.delta || math.Abs(got.DeltaArcsec-want) > 1e-10 || math.Abs(got.MeanArcsecPerSec-want/5) > 1e-10 {
			t.Fatal(tc, got)
		}
	}
	for _, tc := range []struct {
		a, b uint32
		dt   time.Duration
	}{
		{0, 1, 0}, {0, 1, -1}, {0, 0x800000, 1}, {0x800000, 0, 1}, {1 << 24, 0, 1}, {0, 1 << 24, 1},
	} {
		if _, ok := celestron.ComparePositions(tc.a, tc.b, tc.dt); ok {
			t.Fatal(tc)
		}
	}
}
