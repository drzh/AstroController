package server

import (
	"math"
	"sort"

	"astrocontroller/core/tracking"
)

type calibrationQuality struct {
	MissingRatio float64        `json:"missingSampleRatio"`
	SpanMS       int64          `json:"spanMs"`
	Excluded     map[string]int `json:"excluded"`
	LatencyBins  [4]int         `json:"latencyBins"`
	ResidualMAD  float64        `json:"residualMadArcsec"`
	Uncertainty  *float64       `json:"rateUncertaintyArcsecPerSec,omitempty"`
	HourlyError  *float64       `json:"expectedErrorArcsecPerHour,omitempty"`
	Weighted     *float64       `json:"weightedRobustArcsecPerSec,omitempty"`
	DECChanged   bool           `json:"decChanged"`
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
	if total := s.ValidSamples + s.Missing; total > 0 {
		q.MissingRatio = float64(s.Missing) / float64(total)
	}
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

// RateEstimate keeps each method's rate and errors mathematically coupled.
type RateEstimate struct {
	Method  string  `json:"method"`
	Rate    float64 `json:"rateArcsecPerSec"`
	Error   float64 `json:"rateErrorArcsecPerSec"`
	Percent float64 `json:"rateErrorPercent"`
	Hourly  float64 `json:"expectedErrorArcsecPerHour"`
}

func (s *trackingStats) buildRateEstimates() {
	s.PrimaryMethod = "theil_sen_response"
	add := func(method string, rate *float64) {
		if rate == nil {
			return
		}
		delta := *rate - tracking.Sidereal
		s.Fits = append(s.Fits, RateEstimate{method, *rate, delta, 100 * delta / tracking.Sidereal, 3600 * delta})
	}
	add("response_ols", s.Steady)
	add("request_ols", s.Latency.Request)
	add("midpoint_ols", s.Latency.Mid)
	add(s.PrimaryMethod, s.Robust)
	add("weighted_theil_sen_response", s.Calibration.Weighted)
	if s.LowRTT != nil {
		add("low_rtt_theil_sen_response", s.LowRTT.Robust)
		add("low_rtt_response_ols", s.LowRTT.Response)
		add("low_rtt_midpoint_ols", s.LowRTT.Mid)
		add("low_rtt_request_ols", s.LowRTT.Request)
	}
}
