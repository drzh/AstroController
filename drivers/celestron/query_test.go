package celestron_test

import (
	"astrocontroller/core/mount"
	"astrocontroller/core/protocol"
	"astrocontroller/drivers/celestron"
	"astrocontroller/simulator"
	"bytes"
	"context"
	"io"
	"net"
	"testing"
	"time"
)

func TestTCP(t *testing.T) {
	sim := simulator.TCP{Echo: true, Versions: [2][2]byte{{5, 7}, {5, 8}}, Position: func() mount.Position { return mount.Position{RA: 90, DEC: 180} }}
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go sim.Serve(l)
	for _, q := range []struct {
		axis, cmd byte
		want      []byte
	}{
		{16, 254, []byte{5, 7}}, {17, 254, []byte{5, 8}}, {16, 1, []byte{64, 0, 0}}, {17, 1, []byte{128, 0, 0}},
	} {
		c, err := net.Dial("tcp4", l.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		got, err := celestron.Query(t.Context(), c, q.axis, q.cmd)
		if err != nil || !bytes.Equal(got, q.want) {
			t.Fatal(got, err)
		}
	}
}
func TestNegative(t *testing.T) {
	for _, sim := range []simulator.TCP{{Drop: true}, {Corrupt: true}, {Disconnect: true}, {Delay: time.Second}} {
		a, b := net.Pipe()
		go sim.Handle(b)
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Millisecond)
		_, err := celestron.Query(ctx, a, 16, 254)
		cancel()
		if err == nil {
			t.Fatal("fault ignored")
		}
	}
	a, b := net.Pipe()
	defer b.Close()
	if _, err := celestron.Query(t.Context(), a, 16, 0x24); err == nil {
		t.Fatal("write")
	}
	if n, _ := b.Read(make([]byte, 10)); n != 0 {
		t.Fatal("sent")
	}
}
func TestIgnoreUnrelated(t *testing.T) {
	a, b := net.Pipe()
	go func() {
		defer b.Close()
		io.ReadFull(b, make([]byte, 6))
		for _, axis := range []byte{17, 17, 16} {
			f := protocol.Frame{From: axis, To: 32, Command: 254, Data: []byte{5, axis}}
			buf, _ := f.Encode()
			b.Write(buf)
		}
	}()
	data, err := celestron.Query(t.Context(), a, 16, 254)
	if err != nil || !bytes.Equal(data, []byte{5, 16}) {
		t.Fatal(data, err)
	}
}
