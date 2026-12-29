package drivers

import (
	"context"
	"net"
	"time"

	"astrocontroller/core/protocol"
	"astrocontroller/drivers/celestron"
)

// ReadSkyPortal consumes one connection. The three queries observed in the
// capture come first. Missing DEC firmware must not hide either position.
func ReadSkyPortal(ctx context.Context, conn net.Conn, trace *Trace) (ra, dec AxisResult) {
	defer conn.Close()
	ra.Error, dec.Error = "skipped", "skipped"
	ra.VersionError, dec.VersionError = "skipped", "skipped"
	for _, step := range []struct {
		axis, command byte
		result        *AxisResult
	}{
		{protocol.RA, protocol.Version, &ra},
		{protocol.RA, protocol.Position, &ra},
		{protocol.DEC, protocol.Position, &dec},
		{protocol.DEC, protocol.Version, &dec},
	} {
		start := time.Now()
		data, err := celestron.ReadEchoed(ctx, conn, step.axis, step.command, trace.add)
		result := step.result
		result.ElapsedMS += float64(time.Since(start).Microseconds()) / 1000
		if step.command == protocol.Version {
			if err != nil {
				result.VersionError = Failure(err)
				break
			}
			result.VersionError = ""
			result.Version = celestron.VersionString(data)
		} else {
			if err != nil {
				result.Error = Failure(err)
				break
			}
			result.Error = ""
			now := time.Now()
			result.Position = &PositionReceipt{ElapsedMS: float64(now.Sub(start)) / float64(time.Millisecond), Count: celestron.Count(data), ReceivedAt: now.UnixMilli(), Received: now}
			degrees := celestron.Degrees(data)
			result.Degrees = &degrees
		}
		// Age even a partial result from the first valid reading on this axis.
		if result.SampledAt == 0 {
			result.SampledAt = time.Now().UnixMilli()
		}
	}
	return
}
