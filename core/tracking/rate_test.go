package tracking

import (
	"math"
	"testing"
)

func TestRate(t *testing.T) {
	for mode, want := range map[string]float64{"off": 0, "sidereal": Sidereal, "lunar": 14.492, "solar": 15, "custom": 2 * Sidereal} {
		for _, south := range []bool{false, true} {
			r, err := Rate(mode, 2, south)
			if err != nil || (!south && r != want) || (south && r != -want) {
				t.Fatal(mode, r)
			}
		}
	}
	for _, v := range []float64{0, .099, 2.001, math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := Rate("custom", v, false); err == nil {
			t.Fatal(v)
		}
	}
	if r, err := Rate("custom", .1, false); err != nil || r != float64(.1)*float64(Sidereal) {
		t.Fatal(r)
	}
	if _, err := Rate("invalid", 1, false); err == nil {
		t.Fatal("invalid mode")
	}
}
