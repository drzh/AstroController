package drivers

import (
	"context"
	"errors"
	"net"
	"time"

	"astrocontroller/core/mount"
	"astrocontroller/core/transport"
	"astrocontroller/simulator"
)

// OpenSample never accepts a network address. Each generated endpoint is
// bound to loopback and owned by this scan, including its lifetime.
func OpenSample(model, adapter, fault string, trace *Trace) (mount.Reader, func(), error) {
	c, ok := Lookup(model, adapter)
	if !ok || (fault != "" && fault != "dec_timeout" && fault != "ra_invalid") {
		return nil, nil, errors.New("invalid sample")
	}
	var open transport.Open
	var closeSample func()
	var err error
	switch c.Driver {
	case "celestron-aux":
		open, closeSample, err = simulator.AUXSample(fault)
	case "skywatcher-mc":
		open, closeSample, err = simulator.SynScanSample(fault)
	default:
		return nil, nil, errors.New("no sample")
	}
	if err != nil {
		return nil, nil, err
	}
	return c.reader(trace.wrap(open)), closeSample, nil
}

// Keep error codes free of addresses and network implementation details.
func Failure(err error) string {
	var ne net.Error
	if errors.Is(err, context.DeadlineExceeded) || errors.As(err, &ne) && ne.Timeout() {
		return "timeout"
	}
	if errors.Is(err, context.Canceled) {
		return "cancelled"
	}
	return "invalid_reply"
}

// A position receipt is distinct from the first valid result on an axis,
// which may be a firmware reply. Retain monotonic time only in memory.
type PositionReceipt struct {
	ElapsedMS  float64   `json:"elapsedMs"`
	Count      uint32    `json:"count"`
	ReceivedAt int64     `json:"receivedAt"`
	Received   time.Time `json:"-"`
}

type AxisResult struct {
	Position     *PositionReceipt `json:"position,omitempty"`
	VersionError string           `json:"versionError,omitempty"`
	Version      string           `json:"version,omitempty"`
	Degrees      *float64         `json:"degrees,omitempty"`
	Error        string           `json:"error,omitempty"`
	ElapsedMS    float64          `json:"elapsedMs"`
	SampledAt    int64            `json:"sampledAt"`
}

func ReadAxis(ctx context.Context, reader mount.Reader, axis mount.Axis) AxisResult {
	start := time.Now()
	ctx, cancel := context.WithTimeout(ctx, 600*time.Millisecond)
	defer cancel()
	var result AxisResult
	v, err := reader.Version(ctx, axis)
	if err == nil {
		result.Version = v
		var deg float64
		deg, err = reader.PositionDegrees(ctx, axis)
		if err == nil {
			result.Degrees = &deg
		}
	}
	if err != nil {
		result.Error = Failure(err)
	}
	result.ElapsedMS = float64(time.Since(start).Microseconds()) / 1000
	result.SampledAt = time.Now().UnixMilli()
	return result
}
