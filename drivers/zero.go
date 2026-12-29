package drivers

import (
	"context"
	"errors"
	"net"

	"astrocontroller/core/mount"
	"astrocontroller/core/protocol"
	"astrocontroller/drivers/celestron"
)

// Only the separately authorized Zero Check host constructs this probe.
// Both firmware checks and acknowledgements must use the same connection.
type ZeroProbe struct {
	Conn  net.Conn
	Trace *Trace
}

func (z ZeroProbe) Version(ctx context.Context, a mount.Axis) (string, error) {
	if a != mount.RA && a != mount.DEC {
		return "", errors.New("invalid axis")
	}
	b, err := celestron.ZeroCheckVersion(ctx, z.Conn, protocol.RA+byte(a), z.Trace.add)
	if err != nil {
		return "", err
	}
	return celestron.VersionString(b), nil
}
func (z ZeroProbe) ManualZero(ctx context.Context, a mount.Axis) error {
	if a != mount.RA && a != mount.DEC {
		return errors.New("invalid axis")
	}
	return celestron.ManualZero(ctx, z.Conn, protocol.RA+byte(a), z.Trace.add)
}
