package simulator

import (
	"astrocontroller/core/mount"
	"astrocontroller/core/protocol"
	"bufio"
	"net"
	"time"
)

type TCP struct {
	Position                        func() mount.Position
	Versions                        [2][2]byte
	Delay                           time.Duration
	Echo, Corrupt, Drop, Disconnect bool
}

func (t TCP) Serve(l net.Listener) error {
	slots := make(chan struct{}, 16)
	for {
		c, err := l.Accept()
		if err != nil {
			return err
		}
		select {
		case slots <- struct{}{}:
			go func() { defer func() { <-slots }(); t.Handle(c) }()
		default:
			c.Close()
		}
	}
}

func (t TCP) Handle(c net.Conn) {
	defer c.Close()
	r := bufio.NewReader(c)
	for {
		c.SetDeadline(time.Now().Add(5 * time.Second))
		q, err := protocol.Read(r)
		if err != nil || t.Disconnect {
			return
		}
		if !q.Query() {
			continue
		}
		if t.Echo {
			b, _ := q.Encode()
			if _, err = c.Write(b); err != nil {
				return
			}
		}
		if t.Drop {
			continue
		}
		i := int(q.To - protocol.RA)
		data := t.Versions[i][:]
		if q.Command == protocol.Position {
			p := t.Position()
			deg := []float64{p.RA, p.DEC}[i]
			n := uint32(deg * (1 << 24) / 360)
			data = []byte{byte(n >> 16), byte(n >> 8), byte(n)}
		}
		b, _ := (protocol.Frame{From: q.To, To: q.From, Command: q.Command, Data: data}).Encode()
		if t.Corrupt {
			b[len(b)-1] ^= 1
		}
		time.Sleep(t.Delay)
		if _, err = c.Write(b); err != nil {
			return
		}
	}
}
