package server

import (
	"astrocontroller/core/mount"
	"encoding/json"
	"math"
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
	samples = append(samples, samples[4], mount.TrackingSample{Axis: "RA", ElapsedMS: 23000, RTTMS: 450}, mount.TrackingSample{Axis: "DEC", ElapsedMS: 23000, Count: 1 << 24})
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
