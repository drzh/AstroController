package celestron

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"net"

	"astrocontroller/core/protocol"
	"astrocontroller/core/transport"
)

// ZeroCheckVersion requires a clean echo and reply on the test connection.
func ZeroCheckVersion(ctx context.Context, c net.Conn, axis byte, record func(string, []byte)) ([]byte, error) {
	return checkExchange(ctx, c, protocol.Frame{From: protocol.App, To: axis, Command: protocol.Version}, record)
}

// ManualZero uses the fixed manual zero from packets 44 and 47.
// A matching reply does not establish a physical stop.
func ManualZero(ctx context.Context, c net.Conn, axis byte, record func(string, []byte)) error {
	const movePositive = 0x24
	_, err := checkExchange(ctx, c, protocol.Frame{From: protocol.App, To: axis, Command: movePositive, Data: []byte{0}}, record)
	return err
}

// Both fixed zero frames were observed on this CG-5 in the v0.6.7 report.
func trackingZeroFrame(axis byte) (protocol.Frame, error) {
	var command byte
	switch axis {
	case protocol.RA:
		command = 0x06
	case protocol.DEC:
		command = 0x07
	default:
		return protocol.Frame{}, errors.New("invalid tracking axis")
	}
	return protocol.Frame{
		From: protocol.App, To: axis, Command: command, Data: []byte{0, 0, 0},
	}, nil
}

func TrackingZero(ctx context.Context, c net.Conn, axis byte) error {
	request, err := trackingZeroFrame(axis)
	if err != nil {
		return err
	}
	_, err = checkExchange(ctx, c, request, nil)
	return err
}

// JogPosition rejects extra, malformed and mismatched frames before arming.
func JogPosition(ctx context.Context, c net.Conn, axis byte) (uint32, error) {
	b, err := checkExchange(ctx, c, protocol.Frame{From: protocol.App, To: axis, Command: protocol.Position}, nil)
	if err != nil {
		return 0, err
	}
	return Count(b), nil
}

func checkExchange(ctx context.Context, c net.Conn, request protocol.Frame, record func(string, []byte)) ([]byte, error) {
	if request.To != protocol.RA && request.To != protocol.DEC {
		return nil, errors.New("invalid axis")
	}
	raw, err := request.Encode()
	if err != nil {
		return nil, err
	}
	timeout := VersionTimeout
	switch request.Command {
	case protocol.Position:
		timeout = CheckedPositionTimeout
	case 0x06, 0x07:
		// Packet 171 completes a DEC zero reply after 1.117 s.
		timeout = DECStopTimeout
	}
	return transport.ExchangeWithTimeout(ctx, c, raw, timeout, func(stream io.Reader) ([]byte, error) {
		if record != nil {
			record("tx", raw)
		}
		r := bufio.NewReaderSize(stream, 64)
		echo, err := protocol.ReadStrict(r)
		if err != nil {
			return nil, err
		}
		encoded, err := echo.Encode()
		if err != nil || !bytes.Equal(raw, encoded) {
			return nil, errors.New("unexpected echo")
		}
		if record != nil {
			record("echo", encoded)
		}
		f, err := protocol.ReadStrict(r)
		if err != nil {
			return nil, err
		}
		if f.From != request.To || f.To != protocol.App || f.Command != request.Command || r.Buffered() != 0 {
			return nil, errors.New("unexpected diagnostic reply")
		}
		if request.Command == protocol.Position {
			if len(f.Data) != 3 {
				return nil, errors.New("invalid position")
			}
		} else if request.Command == protocol.Version {
			if len(f.Data) != 2 {
				return nil, errors.New("invalid version")
			}
		} else if !bytes.Equal(f.Data, []byte{1}) {
			return nil, errors.New("invalid zero acknowledgement")
		}
		if record != nil {
			encoded, err = f.Encode()
			if err != nil {
				return nil, err
			}
			record("rx", encoded)
		}
		return f.Data, nil
	})
}
