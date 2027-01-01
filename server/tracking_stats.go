package server

import (
	"math"
	"sort"
	"time"

	"astrocontroller/core/mount"
	"astrocontroller/core/tracking"
	"astrocontroller/drivers/celestron"
)

type trackingPoint struct {
	SampleID              int     `json:"sampleId,omitempty"`
	Generation            int     `json:"connectionGeneration,omitempty"`
	Status                string  `json:"sampleStatus,omitempty"`
	RequestAt             int64   `json:"requestAt,omitempty"`
	ResponseAt            int64   `json:"responseAt,omitempty"`
	RawEncoderCount       uint32  `json:"rawEncoderCount"`
	UnwrappedEncoderCount int     `json:"unwrappedEncoderCount"`
	RTTMS                 int64   `json:"rttMs"`
	Unwrapped             int     `json:"unwrappedCount"`
	HighRTT               bool    `json:"highRtt"`
	Axis                  string  `json:"axis"`
	ElapsedMS             int64   `json:"elapsedMs"`
	Expected              float64 `json:"expectedCount"`
	Actual                uint32  `json:"actualCount"`
	Error                 float64 `json:"errorArcsec"`
	Target                float64 `json:"targetArcsec"`
	Travel                float64 `json:"actualArcsec"`
}

type latency struct {
	Median    float64  `json:"medianRttMs"`
	P95       float64  `json:"p95RttMs"`
	P99       float64  `json:"p99RttMs"`
	Jitter    float64  `json:"jitterMs"`
	Threshold int64    `json:"highRttThresholdMs"`
	High      int      `json:"highRttCount"`
	Mean      float64  `json:"meanRttMs"`
	Max       int64    `json:"maxRttMs"`
	Request   *float64 `json:"requestArcsecPerSec,omitempty"`
	Mid       *float64 `json:"midpointArcsecPerSec,omitempty"`
	Response  *float64 `json:"responseArcsecPerSec,omitempty"`
}

type trackingStats struct {
	PrimaryMethod          string             `json:"primaryMethod"`
	Fits                   []RateEstimate     `json:"rateEstimates,omitempty"`
	Calibration            calibrationQuality `json:"calibrationQuality"`
	HighRatio              float64            `json:"highRttRatio"`
	ValidSamples           int                `json:"validSampleCount"`
	RecommendationEligible bool               `json:"recommendationEligible"`
	LowRTT                 *timestampFits     `json:"withoutHighRtt,omitempty"`
	Quality                string             `json:"measurementQuality"`
	Robust                 *float64           `json:"robustArcsecPerSec,omitempty"`
	RobustRMS              *float64           `json:"robustFitRmsArcsec,omitempty"`
	RobustError            *float64           `json:"robustRateErrorArcsecPerSec,omitempty"`
	Sensitivity            *float64           `json:"fitSensitivityArcsecPerSec,omitempty"`
	Points                 []trackingPoint    `json:"positions"`
	Steady                 *float64           `json:"steadyArcsecPerSec,omitempty"`
	Delay                  *float64           `json:"estimatedStartupMs,omitempty"`
	Motion                 *float64           `json:"estimatedMotionMs,omitempty"`
	RateError              float64            `json:"rateErrorArcsecPerSec"`
	Percent                float64            `json:"rateErrorPercent"`
	Startup                float64            `json:"startupOffsetArcsec"`
	RMS                    float64            `json:"fitResidualRmsArcsec"`
	Max                    float64            `json:"maxResidualArcsec"`
	Count                  int                `json:"sampleCount"`
	Anomalies              int                `json:"anomalyCount"`
	Missing                int                `json:"missingCount"`
	PositionError          float64            `json:"cumulativeErrorArcsec"`
	Latency                latency            `json:"communicationLatency"`
}

type timestampFits struct {
	Count    int      `json:"sampleCount"`
	Request  *float64 `json:"requestArcsecPerSec,omitempty"`
	Mid      *float64 `json:"midpointArcsecPerSec,omitempty"`
	Response *float64 `json:"responseArcsecPerSec,omitempty"`
	Robust   *float64 `json:"robustArcsecPerSec,omitempty"`
}

type observation struct{ t, rtt, y float64 }

// The same RA observations are fitted on three possible time bases.
// No assumption about where inside the RTT the motor latched position.
func fit(obs []observation, fraction float64) (*float64, float64) {
	n := float64(len(obs))
	if n < 3 {
		return nil, 0
	}
	var sx, sy, sxx, sxy float64
	for _, v := range obs {
		x := v.t - fraction*v.rtt
		sx += x
		sy += v.y
		sxx += x * x
		sxy += x * v.y
	}
	if n*sxx <= sx*sx {
		return nil, 0
	}
	rate := (n*sxy - sx*sy) / (n*sxx - sx*sx)
	return &rate, (sy - rate*sx) / n
}

func measureTracking(result mount.JogResult, before [2]*mount.JogPosition) *trackingStats {
	if result.Samples == nil || before[0] == nil || before[1] == nil {
		return nil
	}
	const turn = 1 << 24
	const scale = 1296000.0 / turn
	s := &trackingStats{Quality: "insufficient", Calibration: calibrationQuality{Excluded: map[string]int{}}}
	var delays []float64
	s.Latency.Threshold = 100
	var obs []observation
	var last [2]int64
	for _, sample := range *result.Samples {
		ms := sample.ElapsedMS
		axis := mount.RA
		if sample.Axis == "DEC" {
			axis = mount.DEC
		}
		rtt := sample.RTTMS
		if rtt == 0 && sample.RequestMS != 0 {
			rtt = sample.At - sample.RequestMS
		}
		if (sample.Axis != "RA" && sample.Axis != "DEC") || ms <= last[axis] || (result.CommandIntervalMS > 0 && ms >= result.CommandIntervalMS) || rtt < 0 || rtt > celestron.PositionTimeout.Milliseconds() || rtt > ms {
			s.Anomalies++
			s.Calibration.Excluded["invalid_timing_or_axis"]++
			continue
		}
		initial := before[axis].Count
		change, ok := celestron.ComparePositions(initial, sample.Count, time.Duration(ms)*time.Millisecond)
		if !ok {
			s.Anomalies++
			s.Calibration.Excluded["invalid_count"]++
			continue
		}
		last[axis] = ms
		t := float64(ms) / 1000
		target := t * tracking.Sidereal
		if axis == mount.DEC {
			target = 0
		}
		delays = append(delays, float64(rtt))
		s.Calibration.latency(rtt)
		if rtt > s.Latency.Threshold {
			s.Latency.High++
		}
		s.Latency.Mean += float64(rtt)
		s.Latency.Max = max(s.Latency.Max, rtt)
		delta := change.DeltaArcsec - target
		unwrapped := int(initial) + change.DeltaCounts
		s.Points = append(s.Points, trackingPoint{
			SampleID: sample.SampleID, Generation: sample.Generation, Status: sample.Status, RequestAt: sample.RequestMS,
			ResponseAt: sample.At, RawEncoderCount: sample.Count, UnwrappedEncoderCount: unwrapped,
			RTTMS: rtt, Unwrapped: unwrapped, HighRTT: rtt > s.Latency.Threshold, Axis: sample.Axis, ElapsedMS: ms,
			Expected: math.Mod(float64(initial)+target/scale, turn), Actual: sample.Count, Error: delta, Target: target, Travel: change.DeltaArcsec,
		})
		if axis == mount.RA {
			s.PositionError = delta
			if ms >= 1000 {
				obs = append(obs, observation{t, float64(rtt) / 1000, change.DeltaArcsec})
			} else {
				s.Calibration.Excluded["startup"]++
			}
		} else if change.DeltaCounts != 0 {
			s.Calibration.DECChanged = true
		}
	}
	s.ValidSamples = len(s.Points)
	if s.ValidSamples > 0 {
		s.HighRatio = float64(s.Latency.High) / float64(s.ValidSamples)
		s.Latency.Mean /= float64(len(s.Points))
		s.Latency.Median = median(delays)
		s.Latency.P95 = delays[int(math.Ceil(.95*float64(len(delays))))-1]
		s.Latency.P99 = delays[int(math.Ceil(.99*float64(len(delays))))-1]
		for _, v := range delays {
			s.Latency.Jitter += math.Pow(v-s.Latency.Mean, 2)
		}
		s.Latency.Jitter = math.Sqrt(s.Latency.Jitter / float64(len(delays)))
	}
	if result.SampleFault {
		s.Anomalies++
	}
	// Count due axis reads only until shutdown, never after an early stop.
	if ms := result.CommandIntervalMS; ms >= 500 {
		s.Missing = max(0, 2*(1+int((ms-500)/5000))-len(s.Points))
	}
	s.Count = len(obs)
	s.Steady, s.Startup = fit(obs, 0)
	if s.Steady == nil {
		return s
	}
	s.Latency.Response = s.Steady
	s.Latency.Request, _ = fit(obs, 1)
	s.Latency.Mid, _ = fit(obs, .5)
	rate := *s.Steady
	s.RateError = rate - tracking.Sidereal
	s.Percent = 100 * s.RateError / tracking.Sidereal
	for _, v := range obs {
		residual := math.Abs(v.y - rate*v.t - s.Startup)
		// Flag gross departures beyond the observed RTT budget. Keep
		// them in the fit and raw evidence, never silently clip them.
		if residual > 1+tracking.Sidereal*v.rtt {
			s.Anomalies++
		}
		s.Max = math.Max(s.Max, residual)
		s.RMS += residual * residual
	}
	s.RMS = math.Sqrt(s.RMS / float64(s.Count))
	s.robustFit(obs)

	var low []observation
	for _, p := range obs {
		if p.rtt*1000 <= float64(s.Latency.Threshold) {
			low = append(low, p)
		} else {
			s.Calibration.Excluded["high_rtt_low_latency_fit"]++
		}
	}
	s.LowRTT = &timestampFits{Count: len(low)}
	s.LowRTT.Request, _ = fit(low, 1)
	s.LowRTT.Mid, _ = fit(low, .5)
	s.LowRTT.Response, _ = fit(low, 0)
	if s.LowRTT.Response != nil {
		r, _ := theilSen(low)
		s.LowRTT.Robust = &r
	}
	s.assessCalibration(obs)
	s.buildRateEstimates()
	if rate > 0 {
		delay := -1000 * s.Startup / rate
		motion := float64(result.CommandIntervalMS) - delay
		if delay >= 0 {
			s.Delay = &delay
			if motion > 0 {
				s.Motion = &motion
			}
		}
	}
	return s
}

// median sorts its scratch slice in place. Raw positions remain in wire order.
func median(v []float64) float64 {
	sort.Float64s(v)
	return (v[len(v)/2] + v[(len(v)-1)/2]) / 2
}

// Theil-Sen uses all pair slopes on the same response clock as the OLS
// estimate. RMS includes the very outliers that motivate this comparison.
func theilSen(obs []observation) (float64, float64) {
	var slopes, offsets []float64
	for i, p := range obs {
		for _, q := range obs[:i] {
			slopes = append(slopes, (p.y-q.y)/(p.t-q.t))
		}
	}
	rate := median(slopes)
	for _, v := range obs {
		offsets = append(offsets, v.y-rate*v.t)
	}
	intercept := median(offsets)
	var sum float64
	for _, v := range offsets {
		sum += math.Pow(v-intercept, 2)
	}
	return rate, math.Sqrt(sum / float64(len(obs)))
}

func (s *trackingStats) robustFit(obs []observation) {
	rate, rms := theilSen(obs)
	delta := rate - tracking.Sidereal
	s.Robust = &rate
	s.RobustRMS = &rms
	s.RobustError = &delta
	if s.Latency.Request == nil || s.Latency.Mid == nil {
		return
	}
	a, b, c := *s.Latency.Request, *s.Latency.Mid, *s.Steady
	sensitivity := max(a, b, c) - min(a, b, c)
	s.Sensitivity = &sensitivity
}
