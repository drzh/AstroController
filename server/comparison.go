package server

import (
	"errors"
	"time"

	"astrocontroller/drivers"
	"astrocontroller/drivers/celestron"
)

type axisComparison struct {
	SlowReply bool `json:"slowReply,omitempty"`
	celestron.PositionChange
	FromAt int64 `json:"fromAt,omitempty"`
	ToAt   int64 `json:"toAt,omitempty"`
}

type positionComparison struct {
	RA  axisComparison `json:"ra"`
	DEC axisComparison `json:"dec"`
}

func (s *scanReport) comparable() bool {
	if s == nil || s.Source != "skyportal" || s.Scenario != "read_once" || s.Model != "cg5" || s.Adapter != "skyportal" {
		return false
	}
	for _, a := range []drivers.AxisResult{s.RA, s.DEC} {
		if a.Error != "" || a.VersionError != "" || a.Version == "" || a.Position == nil || a.Degrees == nil {
			return false
		}
	}
	return true
}

func compareAxis(a, b drivers.AxisResult) (axisComparison, string) {
	if a.Version != b.Version {
		return axisComparison{}, "firmware_changed"
	}
	p, q := a.Position, b.Position
	elapsed := q.Received.Sub(p.Received)
	if p.Received.IsZero() || q.Received.IsZero() || elapsed <= 0 || elapsed >= 30*time.Second {
		return axisComparison{}, "interval_invalid"
	}
	change, ok := celestron.ComparePositions(p.Count, q.Count, elapsed)
	if !ok {
		return axisComparison{}, "ambiguous"
	}
	return axisComparison{SlowReply: p.ElapsedMS >= 1000 || q.ElapsedMS >= 1000, PositionChange: change, FromAt: p.ReceivedAt, ToAt: q.ReceivedAt}, ""
}

// A report never points to an earlier report, its trace or its comparison.
// Keep at most a single adjacent pair in the local session.
func (s *scanReport) compare(previous *scanReport) {
	if !previous.comparable() || !s.comparable() {
		s.ComparisonIssue = "incomplete"
		return
	}
	var result positionComparison
	result.RA, s.ComparisonIssue = compareAxis(previous.RA, s.RA)
	if s.ComparisonIssue != "" {
		return
	}
	result.DEC, s.ComparisonIssue = compareAxis(previous.DEC, s.DEC)
	if s.ComparisonIssue == "" {
		s.Comparison = &result
	}
}

// Two completed position replies per axis in PCAPdroid stream 5. Use the
// time of the last byte, including DEC's split reply in packets 382–383.
// No socket, wall-clock sample time, firmware version or generated trace.
func captureSample(combo drivers.Combination) (*scanReport, error) {
	ra, okRA := celestron.ComparePositions(0x04ae55, 0x04b23a, (94507593-89334599)*time.Microsecond)
	dec, okDEC := celestron.ComparePositions(0xfff9c8, 0xfff9c8, (94552127-89387007)*time.Microsecond)
	if !okRA || !okDEC {
		return nil, errors.New("invalid capture sample")
	}
	end := func(c celestron.PositionChange) drivers.AxisResult {
		degrees := float64(c.ToCount) * 360 / (1 << 24)
		return drivers.AxisResult{Degrees: &degrees}
	}
	return &scanReport{AppVersion: Version, Motion: "UNKNOWN", Model: combo.Model, Adapter: combo.Adapter, Driver: combo.Driver, Source: "capture", Scenario: "position_pair",
		RA: end(ra), DEC: end(dec), Comparison: &positionComparison{RA: axisComparison{PositionChange: ra}, DEC: axisComparison{PositionChange: dec}}}, nil
}
