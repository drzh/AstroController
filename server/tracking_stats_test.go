package server

import (
	"astrocontroller/core/mount"
	"encoding/json"
	"math"
	"math/rand"
	"os"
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

func TestLatencyBasesAndBadSamples(t *testing.T) {
	before := [2]*mount.JogPosition{{Count: 0xfffffe}, {}}
	samples := []mount.TrackingSample{}
	for i := int64(0); i < 5; i++ {
		sent := 500 + 5000*i
		rtt := 10 + 30*i
		samples = append(samples, mount.TrackingSample{Axis: "RA", RequestMS: sent, At: sent + rtt, ElapsedMS: sent + rtt, Count: uint32(0xfffffe+(sent-100)/5) & 0xffffff})
	}
	samples = append(samples, samples[4], mount.TrackingSample{Axis: "RA", ElapsedMS: 23000, RTTMS: 3001}, mount.TrackingSample{Axis: "DEC", ElapsedMS: 23000, Count: 1 << 24})
	s := measureTracking(mount.JogResult{Samples: &samples, CommandIntervalMS: 24900}, before)
	if s.Anomalies != 3 || s.Count != 4 || s.Missing != 5 || s.Latency.Max != 130 || s.Latency.Mean != 70 || s.RMS > 1e-6 ||
		!(*s.Latency.Request > *s.Latency.Mid && *s.Latency.Mid > *s.Steady) || math.Abs(*s.Latency.Request-200*1296000.0/(1<<24)) > 1e-6 {
		t.Fatal(s)
	}
	samples[3].Count += 100
	s = measureTracking(mount.JogResult{Samples: &samples, CommandIntervalMS: 24900}, before)
	if s.Max < 4 || s.RMS < 2 {
		t.Fatal(s)
	}
}

// Replay unmodified earlier reports through the current estimator. The 120 s
// setting ended early and is included for timing sensitivity only.
func TestArchivedTimingSensitivity(t *testing.T) {
	for _, tc := range []struct {
		id                string
		request, midpoint float64
	}{
		{"123357_167", 14.926002, 14.927699},
		{"123544_366", 14.929908, 14.929013},
		{"150102_588", 14.930814, 14.930163},
		{"150239_035", 14.928798, 14.928793},
		{"150628_847", 14.929262, 14.929351},
	} {
		data, err := os.ReadFile("../docs/acceptance/AstroController_20261230_" + tc.id + "_sidereal_north.txt")
		if err != nil {
			t.Fatal(err)
		}
		var log jogReport
		if err := json.Unmarshal(data, &log); err != nil {
			t.Fatal(err)
		}
		s := measureTracking(log.Result, log.Before)
		if log.Source != "skyportal" || s.Steady == nil || math.Abs(*s.Steady-*log.Stats.Steady) > 1e-8 ||
			math.Abs(*s.Latency.Request-tc.request) > 1e-6 || math.Abs(*s.Latency.Mid-tc.midpoint) > 1e-6 ||
			s.Anomalies != 0 || s.Missing != 0 {
			t.Fatalf("%s: %+v", tc.id, s)
		}
	}
}

func TestFieldCalibrationAndSpike(t *testing.T) {
	for _, id := range []string{"163536_951", "163903_217", "164011_021"} {
		data, err := os.ReadFile("../docs/acceptance/AstroController_20261230_" + id + "_sidereal_north.txt")
		if err != nil {
			t.Fatal(err)
		}
		var log jogReport
		if err = json.Unmarshal(data, &log); err != nil {
			t.Fatal(err)
		}
		s := measureTracking(log.Result, log.Before)
		if s.Robust == nil || math.Abs(*s.Steady-*log.Stats.Steady) > 1e-8 || s.Latency.Max != log.Stats.Latency.Max {
			t.Fatal(s)
		}
		t.Log(id, *s.Robust, *s.RobustRMS, *s.Sensitivity, s.Quality, s.Latency)
		if id == "164011_021" {
			a, b := s.Points[20], s.Points[22]
			if a.ElapsedMS != 50690 || !a.HighRTT || math.Abs(a.Error+2.392) > .001 || math.Abs(b.Error+.569) > .001 || s.Quality != "degraded" || s.Latency.P99 != 189 || s.Latency.High != 1 {
				t.Fatal(a, b, s.Latency)
			}
		}
	}
}

func TestRobustClockNoise(t *testing.T) {
	rng := rand.New(rand.NewSource(75))
	for _, rate := range []float64{14.8, 15.2} {
		for _, jitter := range []bool{false, true} {
			var rows []mount.TrackingSample
			for i := 0; i < 12; i++ {
				ms := int64(500 + i*5000)
				rtt := int64(35)
				if jitter {
					rtt += rng.Int63n(40)
				}
				count := uint32(0xfffffe+int(math.Round(rate*float64(ms-120)/1000*(1<<24)/1296000))) & 0xffffff
				rows = append(rows, mount.TrackingSample{Axis: "RA", Count: count, ElapsedMS: ms + rtt, RTTMS: rtt}, mount.TrackingSample{Axis: "DEC", ElapsedMS: ms + 2*rtt, RTTMS: rtt})
			}
			before := [2]*mount.JogPosition{{Count: 0xfffffe}, {}}
			res := mount.JogResult{Samples: &rows, CommandIntervalMS: 59900}
			s := measureTracking(res, before)
			if math.Abs(*s.Robust-rate) > .02 || (s.Latency.Jitter > 0) != jitter || *s.Delay < 100 || *s.Delay > 240 {
				t.Fatal(s)
			}
			rows = rows[:6]
			if short := measureTracking(res, before); short.Robust != nil || short.Quality != "insufficient" || short.Missing != 18 {
				t.Fatal(short)
			}
		}
	}
}

func TestTrackingLongRTTSensitivity(t *testing.T) {
	before := [2]*mount.JogPosition{{Count: 0xfffffe}, {}}
	var samples []mount.TrackingSample
	for i, rtt := range []int64{30, 30, 579, 897, 1097, 2568, 30, 30} {
		tx := int64(1000 + 5000*i)
		count := (0xfffffe + uint32(tx/5)) & 0xffffff
		samples = append(samples, mount.TrackingSample{Axis: "RA", ElapsedMS: tx + rtt, RTTMS: rtt, Count: count})
	}
	stats := measureTracking(mount.JogResult{Samples: &samples}, before)
	if stats.ValidSamples != 8 || stats.Latency.High != 4 || stats.HighRatio != .5 || stats.LowRTT.Count != 4 || stats.Robust == nil || stats.LowRTT.Robust == nil || stats.Quality != "degraded" || stats.RecommendationEligible {
		t.Fatal(stats)
	}
	if math.Abs(*stats.Steady-*stats.LowRTT.Response) < .01 {
		t.Fatal("fit did not include the slow samples")
	}
}

func TestCalibrationQualityKnownRatesAcrossWrap(t *testing.T) {
	before := [2]*mount.JogPosition{{Count: 0xfffffc}, {}}
	for _, rate := range []float64{14.929, 15.041067} {
		for _, asymmetric := range []bool{false, true} {
			var rows []mount.TrackingSample
			rng := rand.New(rand.NewSource(79))
			for i := int64(0); i < 24; i++ {
				sent := 500 + i*5000
				rtt := int64(60)
				latch := sent + 15
				if asymmetric {
					rtt = 100 + rng.Int63n(2901)
					latch = sent + 50 // The downlink varies independently of the uplink.
				}
				count := uint32(int64(before[0].Count)+int64(math.Round(rate*float64(latch)/1000*(1<<24)/1296000))) & 0xffffff
				rows = append(rows, mount.TrackingSample{Axis: "RA", ElapsedMS: sent + rtt, RTTMS: rtt, Count: count},
					mount.TrackingSample{Axis: "DEC", ElapsedMS: sent + rtt + 20, RTTMS: 20})
			}
			stats := measureTracking(mount.JogResult{Samples: &rows, CommandIntervalMS: 119900}, before)
			q := stats.Calibration
			if q.SpanMS < 100000 || q.Uncertainty == nil || q.Weighted == nil || q.HourlyError == nil ||
				stats.Points[0].Unwrapped <= int(before[0].Count) || math.Abs(*stats.Latency.Request-rate) > .0015 {
				t.Fatal(rate, asymmetric, stats, q)
			}
			if asymmetric {
				if stats.Quality != "degraded" || stats.RecommendationEligible || q.LatencyBins[3] == 0 ||
					q.Excluded["high_rtt_low_latency_fit"] == 0 || *q.Uncertainty < math.Abs(*stats.Latency.Request-*stats.Steady) {
					t.Fatal(q, stats)
				}
			} else if stats.Quality != "excellent" || !stats.RecommendationEligible || math.Abs(*stats.Robust-rate) > .001 {
				t.Fatal(stats, q)
			}
		}
	}
}

func TestCalibrationRateErrorsUseOneMethodPerRow(t *testing.T) {
	stats := trackingStats{}
	rates := []float64{14.929, 15.01, 15.02, 15.04, 15.041}
	stats.Steady = &rates[0]
	stats.Latency.Request = &rates[1]
	stats.Latency.Mid = &rates[2]
	stats.Robust = &rates[3]
	stats.Calibration.Weighted = &rates[4]
	stats.buildRateEstimates()
	if len(stats.Fits) != len(rates) || stats.PrimaryMethod != "theil_sen_response" {
		t.Fatal(stats)
	}
	for i, fit := range stats.Fits {
		if fit.Rate != rates[i] || math.Abs(fit.Error-(fit.Rate-15.041067)) > 1e-12 ||
			math.Abs(fit.Hourly-3600*fit.Error) > 1e-12 || math.Abs(fit.Percent-100*fit.Error/15.041067) > 1e-12 {
			t.Fatal(fit)
		}
	}
}
