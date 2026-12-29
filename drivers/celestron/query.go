// Package celestron implements AUX queries and a separate zero-only diagnostic.
package celestron

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"

	"astrocontroller/core/mount"
	"astrocontroller/core/protocol"
	"astrocontroller/core/transport"
)

func Query(ctx context.Context, c net.Conn, axis, cmd byte) ([]byte, error) {
	defer c.Close()
	return query(ctx, c, axis, cmd, false, nil)
}

// ReadEchoed is for a single serial SkyPortal scan. Require the matching
// echo before accepting a reply, so a previously queued frame cannot count.
func ReadEchoed(ctx context.Context, c net.Conn, axis, cmd byte, record func(string, []byte)) ([]byte, error) {
	return query(ctx, c, axis, cmd, true, record)
}

func query(ctx context.Context, c net.Conn, axis, cmd byte, requireEcho bool, record func(string, []byte)) ([]byte, error) {
	req := protocol.Frame{From: protocol.App, To: axis, Command: cmd}
	if !req.Query() {
		return nil, errors.New("query denied")
	}
	raw, err := req.Encode()
	if err != nil {
		return nil, err
	}
	return transport.ExchangeOnStream(ctx, c, raw, func(stream io.Reader) ([]byte, error) {
		if record != nil {
			record("tx", raw)
		}
		r := bufio.NewReader(io.LimitReader(stream, 4096))
		size := 2
		if cmd == protocol.Position {
			size = 3
		}
		for {
			f, err := protocol.Read(r)
			if err != nil {
				return nil, err
			}
			if requireEcho && f.Query() && f.To == axis && f.Command == cmd {
				requireEcho = false
				if record != nil {
					record("echo", raw)
				}
			}
			if !requireEcho && f.From == axis && f.To == protocol.App && f.Command == cmd && len(f.Data) == size {
				if record != nil {
					encoded, _ := f.Encode()
					record("rx", encoded)
				}
				return f.Data, nil
			}
		}
	})
}

type Reader struct{ Open transport.Open }

func (r Reader) read(ctx context.Context, a mount.Axis, cmd byte) ([]byte, error) {
	if a > mount.DEC {
		return nil, errors.New("invalid axis")
	}
	c, err := r.Open(ctx)
	if err != nil {
		return nil, err
	}
	return Query(ctx, c, protocol.RA+byte(a), cmd)
}
func (r Reader) Version(ctx context.Context, a mount.Axis) (string, error) {
	data, err := r.read(ctx, a, protocol.Version)
	if err != nil {
		return "", err
	}
	return VersionString(data), nil
}
func VersionString(data []byte) string {
	return fmt.Sprintf("%d.%02d", data[0], data[1])
}
func (r Reader) PositionDegrees(ctx context.Context, a mount.Axis) (float64, error) {
	b, err := r.read(ctx, a, protocol.Position)
	if err != nil {
		return 0, err
	}
	return Degrees(b), nil
}
func Degrees(b []byte) float64 {
	count := int(b[0])<<16 | int(b[1])<<8 | int(b[2])
	return float64(count) * 360 / (1 << 24)
}
