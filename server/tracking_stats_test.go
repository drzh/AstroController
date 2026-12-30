package server

import (
	"astrocontroller/core/mount"
	"math"
	"testing"
)

func TestSampleEstimate(t *testing.T) {
	samples := []mount.TrackingSample{}
	before := [2]*mount.JogPosition{{Count: 0xfffffe}, {}}
	result := mount.JogResult{Samples: &samples, CommandIntervalMS: 20000}
	for _, ms := range []int64{500, 5500, 10500, 15500, 20001} {
		count := uint32(0xfffffe+(ms-100)/5) & 0xffffff
		samples = append(samples, mount.TrackingSample{Axis: "RA", ElapsedMS: ms, Count: count})
		if ms < 15500 && measureTracking(result, before).Steady != nil {
			t.Fatal("premature fit")
		}
	}
	s := measureTracking(result, before)
	if len(s.Points) != 4 || s.Points[0].Expected >= 100 || math.Abs(*s.Delay-100) > 1e-6 || math.Abs(*s.Motion-19900) > 1e-6 || math.Abs(*s.Steady-200*1296000.0/(1<<24)) > 1e-6 {
		t.Fatal(s)
	}
}
