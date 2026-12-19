package safety_test

import (
	"math"
	"testing"
	"time"
)

func TestCalibratedTrackingAndOffsets(t *testing.T) {
	for mode, base := range map[string]float64{"sidereal": 15.041067, "solar": 15, "lunar": 14.492, "custom": 1.25 * 15.041067} {
		for _, south := range []bool{false, true} {
			for _, ppm := range []int{-50000, 0, 1234, 50000} {
				d := setup(t)
				change := d.intent("calibration")
				change.CalibrationPPM = &ppm
				if err := d.Apply("a", change); err != nil {
					t.Fatal(err)
				}
				start := d.intent("tracking")
				start.Mode, start.Multiplier, start.South = mode, 1.25, south
				if err := d.Apply("a", start); err != nil {
					t.Fatal(err)
				}
				want := base * (1 + float64(ppm)/1e6)
				if south {
					want = -want
				}
				d.now = d.now.Add(30 * time.Minute)
				s := d.Status("a")
				if math.Abs(s.Rate-want) > 1e-10 || math.Abs(math.Remainder(s.Position.RA-want/2, 360)) > 1e-10 || s.Position.DEC != 0 {
					t.Fatal(mode, south, ppm, s)
				}
				for dir, offsets := range map[string][2]float64{"dec+": {0, 60}, "dec-": {0, -60}, "ra+": {60, 0}, "ra-": {-60, 0}} {
					move := d.intent("manual")
					move.Direction = dir
					if err := d.Apply("a", move); err != nil {
						t.Fatal(err)
					}
					rates := d.Status("a").AxisRates
					if math.Abs(rates.RA-want-offsets[0]) > 1e-10 || rates.DEC != offsets[1] {
						t.Fatal(dir, rates)
					}
					d.now = d.now.Add(150 * time.Millisecond)
					d.do(t, "release")
					if s := d.Status("a"); s.AxisRates.RA != s.Rate || s.AxisRates.DEC != 0 || math.Abs(s.Rate-want) > 1e-10 {
						t.Fatal(dir, s)
					}
				}
				d.do(t, "stop")
				if s := d.Status("a"); s.Rate != 0 || s.Motion != "OFF" || s.CalibrationPPM != ppm {
					t.Fatal(s)
				}
			}
		}
	}
}

func TestCalibrationInterlocks(t *testing.T) {
	d := setup(t)
	change := func(id string, ppm int) error {
		in := d.intent("calibration")
		in.CalibrationPPM = &ppm
		return d.Apply(id, in)
	}
	if d.Apply("a", d.intent("calibration")) == nil || change("b", 10) == nil || change("a", -50001) == nil || change("a", 50001) == nil {
		t.Fatal("invalid calibration accepted")
	}
	gen := d.Status("a").Generation
	if err := change("a", 1000); err != nil {
		t.Fatal(err)
	}
	old := d.intent("tracking")
	old.Generation = gen
	if d.Apply("a", old) == nil {
		t.Fatal("started with stale preview")
	}
	custom := d.intent("tracking")
	custom.Mode, custom.Multiplier = "custom", 2
	if d.Apply("a", custom) == nil || d.Status("a").Motion != "OFF" {
		t.Fatal("accepted excessive rate")
	}
	if err := change("a", -1000); err != nil {
		t.Fatal(err)
	}
	custom = d.intent("tracking")
	custom.Mode, custom.Multiplier = "custom", 0.1
	if d.Apply("a", custom) == nil {
		t.Fatal("accepted insufficient rate")
	}
	d.do(t, "tracking")
	if change("a", 0) == nil {
		t.Fatal("tracking")
	}
	d.do(t, "manual")
	if change("a", 0) == nil {
		t.Fatal("manual")
	}
	d.now = d.now.Add(time.Second)
	if change("a", 0) == nil {
		t.Fatal("timeout")
	}
	d.do(t, "release")
	d.do(t, "fail-stop")
	if d.Apply("a", d.intent("stop")) == nil || change("a", 0) == nil || d.Status("a").CalibrationPPM != -1000 {
		t.Fatal("unknown")
	}
}
