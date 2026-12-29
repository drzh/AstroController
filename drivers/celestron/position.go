package celestron

import "time"

const countsPerTurn = 1 << 24

// PositionChange describes two replies, not the motion between them.
// The signed difference assumes less than half a revolution.
type PositionChange struct {
	FromCount        uint32  `json:"fromCount"`
	ToCount          uint32  `json:"toCount"`
	DeltaCounts      int     `json:"deltaCounts"`
	IntervalMS       float64 `json:"intervalMs"`
	DeltaArcsec      float64 `json:"deltaArcsec"`
	MeanArcsecPerSec float64 `json:"meanArcsecPerSec"`
}

func ComparePositions(from, to uint32, interval time.Duration) (PositionChange, bool) {
	if from >= countsPerTurn || to >= countsPerTurn || interval <= 0 {
		return PositionChange{}, false
	}
	delta := int(to) - int(from)
	const half = countsPerTurn / 2
	switch {
	case delta == half || delta == -half:
		return PositionChange{}, false
	case delta > half:
		delta -= countsPerTurn
	case delta < -half:
		delta += countsPerTurn
	}
	angle := float64(delta) * (360 * 3600) / countsPerTurn
	return PositionChange{FromCount: from, ToCount: to, DeltaCounts: delta, IntervalMS: float64(interval) / float64(time.Millisecond), DeltaArcsec: angle, MeanArcsecPerSec: angle / interval.Seconds()}, true
}
