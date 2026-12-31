package safety

import (
	"math"
	"slices"
	"sort"
)

var diagnosticRTTBounds = [...]int64{100, 300, 400, 800, 1500, 3000}

type DiagnosticRTT struct {
	Min       int64   `json:"minRttMs"`
	Median    float64 `json:"medianRttMs"`
	Mean      float64 `json:"meanRttMs"`
	P95       int64   `json:"p95RttMs"`
	P99       int64   `json:"p99RttMs"`
	P995      int64   `json:"p99_5RttMs"`
	Max       int64   `json:"maxRttMs"`
	Histogram [7]int  `json:"histogram"`
}

func diagnosticStats(samples []int64) DiagnosticRTT {
	var out DiagnosticRTT
	if len(samples) == 0 {
		return out
	}
	sorted := slices.Clone(samples)
	slices.Sort(sorted)
	n := len(sorted)
	out.Min, out.Max = sorted[0], sorted[n-1]
	out.Median = (float64(sorted[n/2]) + float64(sorted[(n-1)/2])) / 2
	out.P95 = sorted[int(math.Ceil(float64(n)*.95))-1]
	out.P99 = sorted[int(math.Ceil(float64(n)*.99))-1]
	out.P995 = sorted[int(math.Ceil(float64(n)*.995))-1]
	for _, ms := range sorted {
		out.Mean += float64(ms)
		out.Histogram[sort.Search(len(diagnosticRTTBounds), func(i int) bool { return ms <= diagnosticRTTBounds[i] })]++
	}
	out.Mean /= float64(n)
	return out
}
