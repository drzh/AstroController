package skywatcher

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestDatagramSourceBoundaryAndScale(t *testing.T) {
	server, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	other, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	reader := Reader{Open: func(ctx context.Context) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "udp4", server.LocalAddr().String())
	}}
	if _, err := reader.query(t.Context(), 1, 'X'); err == nil {
		t.Fatal("unexpected command")
	}
	for _, packet := range []string{"=123456\r", "=123", "=123456\r!", "=123456\r=123456\r", "=G12345\r", "!010203\r", "=000000\r"} {
		check := make(chan bool, 1)
		go func() {
			server.SetDeadline(time.Now().Add(time.Second))
			var data [10]byte
			n, peer, err := server.ReadFrom(data[:])
			if err != nil {
				check <- false
				return
			}
			other.WriteTo([]byte("=FFFFFF\r"), peer)
			server.WriteTo([]byte(packet), peer)
			check <- n == 4 && string(data[:n]) == ":e1\r"
		}()
		version, err := reader.Version(t.Context(), 0)
		if !<-check {
			t.Fatal("request")
		}
		if packet == "=123456\r" || packet == "=000000\r" {
			if err != nil || version != packet[1:7] {
				t.Fatal(version, err)
			}
		} else if err == nil {
			t.Fatal("accepted invalid packet", packet)
		}
	}
	go func() {
		var data [10]byte
		_, peer, err := server.ReadFrom(data[:])
		if err == nil {
			server.WriteTo([]byte("=000000\r"), peer)
		}
	}()
	if _, err := reader.PositionDegrees(t.Context(), 1); err == nil || err.Error() != "invalid axis scale" {
		t.Fatal(err)
	}
}
