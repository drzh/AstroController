package server

import (
	"math"
	"sort"

	"astrocontroller/core/tracking"
)

type calibrationQuality struct {
	SpanMS      int64          `json:"spanMs"`
	Excluded    map[string]int `json:"excluded"`
	LatencyBins [4]int         `json:"latencyBins"`
	ResidualMAD float64        `json:"residualMadArcsec"`
	Uncertainty *float64       `json:"rateUncertaintyArcsecPerSec,omitempty"`
	HourlyError *float64       `json:"expectedErrorArcsecPerHour,omitempty"`
	Weighted    *float64       `json:"weightedRobustArcsecPerSec,omitempty"`
	DECChanged  bool           `json:"decChanged"`
}

func (q *calibrationQuality) latency(rtt int64) {
	switch {
	case rtt <= 100:
		q.LatencyBins[0]++
	case rtt <= 300:
		q.LatencyBins[1]++
	case rtt <= 1000:
		q.LatencyBins[2]++
	default:
		q.LatencyBins[3]++
	}
}

func (s *trackingStats) assessCalibration(obs []observation) {
	q := &s.Calibration
	if len(obs) < 3 || s.Robust == nil {
		return
	}
	span := obs[len(obs)-1].t - obs[0].t
	q.SpanMS = int64(math.Round(span * 1000))
	if span <= 0 {
		return
	}
	rate := *s.Robust
	offsets := make([]float64, len(obs))
	for i, v := range obs {
		offsets[i] = v.y - rate*v.t
	}
	center := median(offsets)
	for i, v := range offsets {
		offsets[i] = math.Abs(v - center)
	}
	q.ResidualMAD = median(offsets)
	weighted := weightedMedianSlope(obs)
	q.Weighted = &weighted
	hourly := (rate - tracking.Sidereal) * 3600
	q.HourlyError = &hourly
	sensitivity := 0.0
	if s.Sensitivity != nil {
		sensitivity = *s.Sensitivity
	}
	if s.LowRTT != nil && s.LowRTT.Robust != nil {
		sensitivity = max(sensitivity, math.Abs(*s.LowRTT.Robust-rate))
	}
	sensitivity = max(sensitivity, math.Abs(*s.Steady-rate))
	// An engineering envelope, not a confidence interval. Include the
	// encoder quantum, residual dispersion, and clock-model disagreement.
	uncertainty := max((1296000.0/(1<<24)+1.4826*q.ResidualMAD)/span, sensitivity)
	q.Uncertainty = &uncertainty
	switch {
	case len(obs) < 5 || span < 19:
		s.Quality = "insufficient"
	case s.Anomalies > 0 || s.Missing > 0 || q.DECChanged || s.Latency.High > 0 || uncertainty >= tracking.Sidereal*.0005:
		s.Quality = "degraded"
	case span >= 100 && len(obs) >= 20 && uncertainty < tracking.Sidereal*.00025:
		s.Quality = "excellent"
	default:
		s.Quality = "acceptable"
	}
	s.RecommendationEligible = s.Quality == "acceptable" || s.Quality == "excellent"
}

func weightedMedianSlope(obs []observation) float64 {
	type pair struct{ slope, weight float64 }
	slopes := make([]pair, 0, len(obs)*(len(obs)-1)/2)
	total := 0.0
	for i, p := range obs {
		for _, q := range obs[:i] {
			w := 1 / (.1 + p.rtt + q.rtt)
			slopes = append(slopes, pair{(p.y - q.y) / (p.t - q.t), w})
			total += w
		}
	}
	sort.Slice(slopes, func(i, j int) bool { return slopes[i].slope < slopes[j].slope })
	cumulative := 0.0
	for _, p := range slopes {
		cumulative += p.weight
		if cumulative >= total/2 {
			return p.slope
		}
	}
	return slopes[len(slopes)-1].slope
}
