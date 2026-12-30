package server

import (
	"math"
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
	Target    float64 `json:"targetArcsec"`
	Travel    float64 `json:"actualArcsec"`
}

type latency struct {
	Mean     float64  `json:"meanRttMs"`
	Max      int64    `json:"maxRttMs"`
	Request  *float64 `json:"requestArcsecPerSec,omitempty"`
	Mid      *float64 `json:"midpointArcsecPerSec,omitempty"`
	Response *float64 `json:"responseArcsecPerSec,omitempty"`
}

type trackingStats struct {
	Points        []trackingPoint `json:"positions"`
	Steady        *float64        `json:"steadyArcsecPerSec,omitempty"`
	Delay         *float64        `json:"estimatedStartupMs,omitempty"`
	Motion        *float64        `json:"estimatedMotionMs,omitempty"`
	RateError     float64         `json:"rateErrorArcsecPerSec"`
	Percent       float64         `json:"rateErrorPercent"`
	Startup       float64         `json:"startupOffsetArcsec"`
	RMS           float64         `json:"fitResidualRmsArcsec"`
	Max           float64         `json:"maxResidualArcsec"`
	Count         int             `json:"sampleCount"`
	Anomalies     int             `json:"anomalyCount"`
	Missing       int             `json:"missingCount"`
	PositionError float64         `json:"cumulativeErrorArcsec"`
	Latency       latency         `json:"communicationLatency"`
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
	s := &trackingStats{}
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
		if (sample.Axis != "RA" && sample.Axis != "DEC") || ms <= last[axis] || (result.CommandIntervalMS > 0 && ms >= result.CommandIntervalMS) || rtt < 0 || rtt > 400 || rtt > ms {
			s.Anomalies++
			continue
		}
		initial := before[axis].Count
		change, ok := celestron.ComparePositions(initial, sample.Count, time.Duration(ms)*time.Millisecond)
		if !ok {
			s.Anomalies++
			continue
		}
		last[axis] = ms
		t := float64(ms) / 1000
		target := t * tracking.Sidereal
		if axis == mount.DEC {
			target = 0
		}
		s.Latency.Mean += float64(rtt)
		s.Latency.Max = max(s.Latency.Max, rtt)
		delta := change.DeltaArcsec - target
		s.Points = append(s.Points, trackingPoint{sample.Axis, ms, math.Mod(float64(initial)+target/scale, turn), sample.Count, delta, target, change.DeltaArcsec})
		if axis == mount.RA {
			s.PositionError = delta
			if ms >= 1000 {
				obs = append(obs, observation{t, float64(rtt) / 1000, change.DeltaArcsec})
			}
		}
	}
	if len(s.Points) > 0 {
		s.Latency.Mean /= float64(len(s.Points))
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
