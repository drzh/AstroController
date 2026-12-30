package drivers_test

import (
	"context"
	"encoding/hex"
	"io"
	"net"
	"testing"
	"time"

	"astrocontroller/core/mount"
	"astrocontroller/drivers"
)

func TestJogPositionTrace(t *testing.T) {
	for _, tc := range []struct {
		name, reply string
		valid       bool
	}{
		{"split", "3b06102001fffffecd", true},
		{"partial", "3b06102001", false},
		{"checksum", "3b06102001fffffece", false},
		{"wrong_controller", "3b06112001000000c8", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, peer := net.Pipe()
			link := drivers.NewJogLink(client)
			defer link.Close()
			defer peer.Close()
			peer.SetDeadline(time.Now().Add(2 * time.Second))
			done := make(chan struct{})
			go func() {
				defer close(done)
				defer peer.Close()
				req := make([]byte, 6)
				if _, err := io.ReadFull(peer, req); err != nil {
					return
				}
				reply, _ := hex.DecodeString(tc.reply)
				peer.Write(req[:2])
				peer.Write(append(req[2:], reply[:1]...))
				peer.Write(reply[1:])
			}()
			count, err := link.Position(context.Background(), mount.RA)
			<-done
			if (err == nil) != tc.valid || tc.valid && count != 0xfffffe {
				t.Fatal(count, err)
			}
			frames := link.Frames()
			if len(frames) != 3 || frames[0].Hex != "3b03201001cc" || frames[0].Direction != "tx" ||
				frames[1].Direction != "echo" || frames[1].Hex != frames[0].Hex ||
				frames[2].Direction != "rx" || frames[2].Hex != tc.reply {
				t.Fatal(frames)
			}
		})
	}
}

func TestTrackingZeroFrames(t *testing.T) {
	for _, sample := range []struct {
		axis         mount.Axis
		request, ack string
		valid        bool
	}{
		{mount.RA, "3b06201006000000c4", "3b0410200601c5", true},
		{mount.DEC, "3b06201107000000c2", "3b0411200701c3", true},
		{mount.RA, "3b06201006000000c4", "3b0410202401a7", false},
		{mount.RA, "3b06201006000000c4", "3b0411200701c3", false},
		{mount.RA, "3b06201006000000c4", "3b0410200600c6", false},
		{mount.RA, "3b06201006000000c4", "3b0410200601c4", false},
	} {
		client, peer := net.Pipe()
		link := drivers.NewJogLink(client)
		peer.SetDeadline(time.Now().Add(time.Second))
		finished := make(chan error, 1)
		go func() { finished <- link.TrackingZero(context.Background(), sample.axis) }()
		sent := make([]byte, 9)
		if _, err := io.ReadFull(peer, sent); err != nil || hex.EncodeToString(sent) != sample.request {
			t.Fatalf("wrong TX %x", sent)
		}
		reply, _ := hex.DecodeString(sample.ack)
		if _, err := peer.Write(append(sent, reply...)); err != nil {
			t.Fatal(err)
		}
		if err := <-finished; (err == nil) != sample.valid {
			t.Fatal(sample, err)
		}
		link.Close()
		peer.Close()
	}
}
