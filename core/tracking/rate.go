package tracking

import (
	"errors"
	"math"
)

const Sidereal = 15.041067

// Demo limit only. A correction is common to all tracking modes.
const MaxCalibrationPPM = 50_000

func ValidCalibration(ppm int) bool {
	return ppm >= -MaxCalibrationPPM && ppm <= MaxCalibrationPPM
}

// CalibratedRate applies the correction once, before any manual offsets.
func CalibratedRate(mode string, multiplier float64, south bool, ppm int) (float64, error) {
	if !ValidCalibration(ppm) {
		return 0, errors.New("invalid_calibration")
	}
	rate, err := Rate(mode, multiplier, south)
	if err != nil {
		return 0, err
	}
	scale := 1 + float64(ppm)/1e6
	if mode == "custom" && (multiplier*scale < 0.1 || multiplier*scale > 2) {
		return 0, errors.New("calibrated_range")
	}
	return rate * scale, nil
}

// Rate returns signed RA arcseconds per second in the simulator convention.
func Rate(mode string, multiplier float64, south bool) (float64, error) {
	var r float64
	switch mode {
	case "off":
		return 0, nil
	case "sidereal":
		r = Sidereal
	case "solar":
		r = 15
	case "lunar":
		r = 14.492
	case "custom":
		if math.IsNaN(multiplier) || multiplier < 0.1 || multiplier > 2 {
			return 0, errors.New("invalid_multiplier")
		}
		r = multiplier * Sidereal
	default:
		return 0, errors.New("invalid_mode")
	}
	if south {
		r = -r
	}
	return r, nil
}
