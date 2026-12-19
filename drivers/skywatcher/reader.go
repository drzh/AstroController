// Package skywatcher implements an offline subset of the Motor Controller
// Command Set, not the SynScan App protocol. See docs/PROTOCOL.md.
package skywatcher

import (
	"context"
	"encoding/hex"
	"errors"
	"io"
	"strings"

	"astrocontroller/core/mount"
	"astrocontroller/core/transport"
)

type Reader struct{ Open transport.Open }

func (r Reader) query(ctx context.Context, a mount.Axis, cmd byte) ([]byte, error) {
	if a > mount.DEC || (cmd != 'e' && cmd != 'a' && cmd != 'j') {
		return nil, errors.New("query denied")
	}
	c, err := r.Open(ctx)
	if err != nil {
		return nil, err
	}
	return transport.Exchange(ctx, c, []byte{':', cmd, '1' + byte(a), '\r'}, func(src io.Reader) ([]byte, error) {
		// One datagram only. The extra byte detects a valid-looking prefix
		// followed by any trailing bytes, including a second reply.
		var packet [9]byte
		n, err := src.Read(packet[:])
		if err != nil {
			return nil, err
		}
		if n != 8 || packet[0] != '=' || packet[7] != '\r' {
			return nil, errors.New("invalid datagram")
		}
		out := make([]byte, 3)
		_, err = hex.Decode(out, packet[1:7])
		return out, err
	})
}

func (r Reader) Version(ctx context.Context, a mount.Axis) (string, error) {
	b, err := r.query(ctx, a, 'e')
	if err != nil {
		return "", err
	}
	// Keep the raw version code, without inferring a firmware release.
	return strings.ToUpper(hex.EncodeToString(b)), nil
}
func count(b []byte) int { return int(b[0]) | int(b[1])<<8 | int(b[2])<<16 }
func (r Reader) PositionDegrees(ctx context.Context, a mount.Axis) (float64, error) {
	scale, err := r.query(ctx, a, 'a')
	if err != nil {
		return 0, err
	}
	rev := count(scale)
	if rev == 0 {
		return 0, errors.New("invalid axis scale")
	}
	pos, err := r.query(ctx, a, 'j')
	if err != nil {
		return 0, err
	}
	units := (count(pos) - 0x800000) % rev
	if units < 0 {
		units += rev
	}
	return float64(units) * 360 / float64(rev), nil
}
