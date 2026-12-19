// Package celestron implements the two read-only AUX simulator queries.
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
	req := protocol.Frame{From: protocol.App, To: axis, Command: cmd}
	if !req.Query() {
		c.Close()
		return nil, errors.New("query denied")
	}
	raw, err := req.Encode()
	if err != nil {
		c.Close()
		return nil, err
	}
	return transport.Exchange(ctx, c, raw, func(stream io.Reader) ([]byte, error) {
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
			if f.From == axis && f.To == protocol.App && f.Command == cmd && len(f.Data) == size {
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
	return fmt.Sprintf("%d.%02d", data[0], data[1]), nil
}
func (r Reader) PositionDegrees(ctx context.Context, a mount.Axis) (float64, error) {
	b, err := r.read(ctx, a, protocol.Position)
	if err != nil {
		return 0, err
	}
	count := int(b[0])<<16 | int(b[1])<<8 | int(b[2])
	return float64(count) * 360 / (1 << 24), nil
}
