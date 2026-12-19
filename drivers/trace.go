package drivers

import (
	"context"
	"encoding/hex"
	"net"
	"time"

	"astrocontroller/core/transport"
)

// Only generated sample traffic is eligible for logging. A trace belongs to
// one serial scan. TCP rows are chunks, UDP rows are individual datagrams.
type Entry struct {
	At        int64  `json:"at"`
	Direction string `json:"direction"`
	Hex       string `json:"hex"`
}
type Trace []Entry

func (t *Trace) wrap(open transport.Open) transport.Open {
	if t == nil {
		return open
	}
	return func(ctx context.Context) (net.Conn, error) {
		c, err := open(ctx)
		if err != nil {
			return nil, err
		}
		return &recorded{c, t}, nil
	}
}

type recorded struct {
	net.Conn
	trace *Trace
}

func (c *recorded) add(direction string, b []byte) {
	if len(b) == 0 || len(*c.trace) >= 48 {
		return
	}
	*c.trace = append(*c.trace, Entry{time.Now().UnixMilli(), direction, hex.EncodeToString(b[:min(len(b), 64)])})
}
func (c *recorded) Write(b []byte) (int, error) {
	n, err := c.Conn.Write(b)
	c.add("tx", b[:n])
	return n, err
}
func (c *recorded) Read(b []byte) (int, error) {
	n, err := c.Conn.Read(b)
	c.add("rx", b[:n])
	return n, err
}
