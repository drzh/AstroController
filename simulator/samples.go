package simulator

import (
	"bufio"
	"context"
	"net"
	"time"

	"astrocontroller/core/protocol"
	"astrocontroller/core/transport"
)

// The endpoints below exist for a single, serial, read-only diagnostic run.
// They have no external address parameter or connection to the Demo motor.
func AUXSample(fault string) (transport.Open, func(), error) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, nil, err
	}
	closed := make(chan struct{})
	go func() {
		for {
			c, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				c.SetDeadline(time.Now().Add(2 * time.Second))
				q, err := protocol.Read(bufio.NewReader(c))
				if err != nil || !q.Query() {
					return
				}
				if q.To == protocol.DEC && fault == "dec_timeout" {
					<-closed
					return
				}
				data := []byte{5, 7}
				if q.Command == protocol.Position {
					// Fixed synthetic positions 90 and 270 degrees.
					data = []byte{0x40, 0, 0}
					if q.To == protocol.DEC {
						data[0] = 0xc0
					}
				}
				echo, _ := q.Encode()
				reply, _ := (protocol.Frame{From: q.To, To: q.From, Command: q.Command, Data: data}).Encode()
				if q.To == protocol.RA && fault == "ra_invalid" {
					reply[len(reply)-1] ^= 1
				}
				c.Write(append(echo, reply[:2]...))
				c.Write(reply[2:])
			}()
		}
	}()
	return func(ctx context.Context) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "tcp4", listener.Addr().String())
	}, func() { close(closed); listener.Close() }, nil
}

func SynScanSample(fault string) (transport.Open, func(), error) {
	// Fixed, independently encoded fixtures. 0x100000 counts per revolution.
	replies := map[string]string{
		":e1\r": "=032F00\r", ":e2\r": "=032F00\r",
		":a1\r": "=000010\r", ":a2\r": "=000010\r",
		":j1\r": "=000084\r", ":j2\r": "=00007C\r",
	}
	server, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		return nil, nil, err
	}
	go func() {
		var packet [32]byte
		for {
			n, from, err := server.ReadFrom(packet[:])
			if err != nil {
				return
			}
			answer, ok := replies[string(packet[:n])]
			if !ok || packet[2] == '2' && fault == "dec_timeout" {
				continue
			}
			if packet[2] == '1' && fault == "ra_invalid" {
				answer = "=XXXXXX\r"
			}
			server.WriteTo([]byte(answer), from)
			server.WriteTo([]byte(answer), from) // duplicate must not leak into the next query
		}
	}()
	// Reserve each port until the run ends. A delayed reply carries no
	// sequence number and cannot be distinguished on a reused socket.
	var held []net.Conn
	return func(ctx context.Context) (net.Conn, error) {
			c, err := (&net.Dialer{}).DialContext(ctx, "udp4", server.LocalAddr().String())
			if err != nil {
				return nil, err
			}
			held = append(held, c)
			return &reservedDatagram{c}, nil
		}, func() {
			server.Close()
			for _, c := range held {
				c.Close()
			}
		}, nil
}

type reservedDatagram struct{ net.Conn }

func (c *reservedDatagram) Close() error { return c.SetDeadline(time.Now()) }
