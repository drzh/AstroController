package drivers

import (
	"context"
	"encoding/hex"
	"net"
	"time"

	"astrocontroller/core/transport"
)

// A trace belongs to one serial scan. Only samples may use raw chunk
// logging. Device scans supply decoded, matched frames individually.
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

func (t *Trace) add(direction string, b []byte) {
	if t == nil || len(b) == 0 || len(*t) >= 48 {
		return
	}
	*t = append(*t, Entry{time.Now().UnixMilli(), direction, hex.EncodeToString(b[:min(len(b), 64)])})
}
func (c *recorded) Write(b []byte) (int, error) {
	n, err := c.Conn.Write(b)
	c.trace.add("tx", b[:n])
	return n, err
}
func (c *recorded) Read(b []byte) (int, error) {
	n, err := c.Conn.Read(b)
	c.trace.add("rx", b[:n])
	return n, err
}
