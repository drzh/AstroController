package drivers

import (
	"context"
	"errors"
	"io"
	"net"
	"time"

	"astrocontroller/core/mount"
	"astrocontroller/core/protocol"
	"astrocontroller/drivers/celestron"
)

// Durations include the whole request through validation of the reply.
// An absent duration means the step was never attempted.
type ZeroTiming struct {
	VersionMS    *float64 `json:"versionMs,omitempty"`
	ManualZeroMS *float64 `json:"manualZeroMs,omitempty"`
	Error        string   `json:"error,omitempty"`
}
type ZeroTimings struct {
	RA  ZeroTiming `json:"ra"`
	DEC ZeroTiming `json:"dec"`
}

func (z ZeroProbe) recordTime(a mount.Axis, version bool, start time.Time, err error) {
	if z.Timings == nil {
		return
	}
	ms := float64(time.Since(start)) / float64(time.Millisecond)
	axis := &z.Timings.RA
	if a == mount.DEC {
		axis = &z.Timings.DEC
	}
	if version {
		axis.VersionMS = &ms
	} else {
		axis.ManualZeroMS = &ms
	}
	if err != nil {
		axis.Error = Failure(err)
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, net.ErrClosed) {
			axis.Error = "connection_lost"
		}
	}
}

// Only the separately authorized Zero Check host constructs this probe.
// Both firmware checks and acknowledgements must use the same connection.
type ZeroProbe struct {
	Conn    net.Conn
	Trace   *Trace
	Timings *ZeroTimings
}

func (z ZeroProbe) Version(ctx context.Context, a mount.Axis) (string, error) {
	if a != mount.RA && a != mount.DEC {
		return "", errors.New("invalid axis")
	}
	start := time.Now()
	b, err := celestron.ZeroCheckVersion(ctx, z.Conn, protocol.RA+byte(a), z.Trace.add)
	z.recordTime(a, true, start, err)
	if err != nil {
		return "", err
	}
	return celestron.VersionString(b), nil
}
func (z ZeroProbe) ManualZero(ctx context.Context, a mount.Axis) error {
	if a != mount.RA && a != mount.DEC {
		return errors.New("invalid axis")
	}
	start := time.Now()
	err := celestron.ManualZero(ctx, z.Conn, protocol.RA+byte(a), z.Trace.add)
	z.recordTime(a, false, start, err)
	return err
}
