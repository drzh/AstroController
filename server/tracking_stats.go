package server

import (
	"time"

	"astrocontroller/core/mount"
	"astrocontroller/core/tracking"
	"astrocontroller/drivers/celestron"
)

type trackingPoint struct {
	Axis      string  `json:"axis"`
	ElapsedMS int64   `json:"elapsedMs"`
	Expected  float64 `json:"expectedCount"`
	Actual    uint32  `json:"actualCount"`
	Error     float64 `json:"errorArcsec"`
}

type trackingStats struct {
	Points []trackingPoint `json:"positions"`
	Steady *float64        `json:"steadyArcsecPerSec,omitempty"`
	Delay  *float64        `json:"estimatedStartupMs,omitempty"`
	Motion *float64        `json:"estimatedMotionMs,omitempty"`
}

// Fit RA displacement against monotonic reply time. Exclude startup and
// replies arriving after the zero request. The intercept includes link latency.
func measureTracking(result mount.JogResult, before [2]*mount.JogPosition) *trackingStats {
	if result.Samples == nil || before[0] == nil || before[1] == nil {
		return nil
	}
	const turn = 1 << 24
	const scale = 1296000.0 / turn
	stats := &trackingStats{}
	var n, sx, sy, sxx, sxy float64
	for _, sample := range *result.Samples {
		if sample.ElapsedMS <= 0 || sample.ElapsedMS >= result.CommandIntervalMS {
			continue
		}
		initial := before[mount.RA].Count
		t := float64(sample.ElapsedMS) / 1000
		target := t * tracking.Sidereal
		if sample.Axis == "DEC" {
			initial = before[mount.DEC].Count
			target = 0
		}
		change, ok := celestron.ComparePositions(initial, sample.Count, time.Duration(sample.ElapsedMS)*time.Millisecond)
		if !ok {
			continue
		}
		expected := float64(initial) + target/scale
		if expected >= turn {
			expected -= turn
		}
		stats.Points = append(stats.Points, trackingPoint{sample.Axis, sample.ElapsedMS, expected, sample.Count, change.DeltaArcsec - target})
		if sample.Axis != "RA" || t < 1 {
			continue
		}
		n++
		sx += t
		sy += change.DeltaArcsec
		sxx += t * t
		sxy += t * change.DeltaArcsec
	}
	if n >= 3 && n*sxx > sx*sx {
		rate := (n*sxy - sx*sy) / (n*sxx - sx*sx)
		stats.Steady = &rate
		if rate > 0 {
			delay := 1000 * (sx - sy/rate) / n
			motion := float64(result.CommandIntervalMS) - delay
			if delay >= 0 && motion > 0 {
				stats.Delay = &delay
				stats.Motion = &motion
			}
		}
	}
	return stats
}
