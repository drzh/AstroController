package celestron

import (
	"context"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"testing"
	"time"

	"astrocontroller/core/mount"
)

func TestLongDiagnosticReads(t *testing.T) {
	for _, delay := range []int{30, 579, 897, 1097, 2568, 2900, 3100} {
		t.Run(fmt.Sprint(delay), func(t *testing.T) {
			t.Parallel()
			client, peer := net.Pipe()
			defer client.Close()
			defer peer.Close()
			_ = peer.SetDeadline(time.Now().Add(5 * time.Second))
			result := make(chan mount.ProbeRow, 1)
			go func() { result <- ProbePosition(t.Context(), client, mount.RA, 3*time.Second) }()
			req := readHex(t, peer, "3b03201001cc")
			reply, _ := hex.DecodeString("3b06102001fffffecd")
			packet := append(req, reply...)
			// TCP holds the later bytes until the missing leading bytes arrive.
			// The application gets only the first bytes before the delayed suffix.
			sent := time.Now()
			if _, err := peer.Write(packet[:2]); err != nil {
				t.Fatal(err)
			}
			if delay < 3000 {
				time.Sleep(time.Until(sent.Add(time.Duration(delay) * time.Millisecond)))
				if _, err := peer.Write(packet[2:]); err != nil {
					t.Fatal(err)
				}
			}
			row := <-result
			switch {
			case delay > 3000:
				if row.Status != "timeout" || row.Remainder != "3b03" || row.RTT < 2900 || row.RTT >= int64(delay+200) {
					t.Fatal(row)
				}
			case delay > 400:
				if row.Status != "late" || row.Count == nil || *row.Count != 0xfffffe || row.RTT < int64(delay-4) {
					t.Fatal(row)
				}
			default:
				if row.Status != "ok" || row.Count == nil || row.Timeout {
					t.Fatal(row)
				}
			}
		})
	}
}

func readHex(t *testing.T, c net.Conn, want string) []byte {
	t.Helper()
	raw := make([]byte, len(want)/2)
	if _, err := io.ReadFull(c, raw); err != nil || hex.EncodeToString(raw) != want {
		t.Fatalf("received %x, want %s, %v", raw, want, err)
	}
	return raw
}

func sendHex(t *testing.T, c net.Conn, raw string) {
	t.Helper()
	b, err := hex.DecodeString(raw)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = c.Write(b); err != nil {
		t.Fatal(err)
	}
}

// Exercise the driver watchdog and the same cancellation signal the
// supervisor uses for STOP, lease expiry and WebView interruption.
func TestStopDuringLongPositionRead(t *testing.T) {
	for _, mode := range []string{"B", "lease", "limit", "delayed_complete", "timeout"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			c, p := net.Pipe()
			defer c.Close()
			defer p.Close()
			p.SetDeadline(time.Now().Add(6 * time.Second))
			ra, dec := "3b06201006000000c4", "3b06201107000000c2"
			start := "3b06201006003bb7d2"
			decode := func(s string) []byte { b, _ := hex.DecodeString(s); return b }
			limit := 10 * time.Second
			if mode == "limit" {
				limit = 750 * time.Millisecond
			}
			stop := make(chan struct{})
			result := make(chan mount.JogResult, 1)
			go func() {
				result <- runTracking(c, motionFrames{start: decode(start), stop: decode(ra), second: decode(dec), limit: limit}, stop, func() {})
			}()
			readHex(t, p, start)
			sendHex(t, p, start+"3b0410200601c5")
			pos := "3b03201001cc"
			readHex(t, p, pos)
			sent := time.Now()
			sendHex(t, p, pos+"3b0610")
			switch mode {
			case "B":
				close(stop)
			case "lease":
				time.Sleep(500 * time.Millisecond)
				close(stop)
			case "delayed_complete":
				time.Sleep(1097 * time.Millisecond)
				sendHex(t, p, "2001fffffecd")
				readHex(t, p, "3b03201101cb")
				close(stop)
			}
			if mode != "timeout" {
				p.SetReadDeadline(time.Now().Add(400 * time.Millisecond))
			}
			readHex(t, p, ra)
			if mode != "delayed_complete" {
				sendHex(t, p, "2001fffffecd"+ra+"3b0410200601c5")
			} else {
				sendHex(t, p, ra+"3b0410200601c5")
			}
			readHex(t, p, dec)
			sendHex(t, p, dec+"3b0411200701c3")
			out := <-result
			if !out.StartAck || !out.RA || !out.DEC || out.SampleFault != (mode == "timeout") {
				t.Fatal(out)
			}
			if mode == "timeout" && time.Since(sent) < PositionTimeout-10*time.Millisecond {
				t.Fatal("read expired early")
			}
			if mode == "limit" && out.CommandIntervalMS > 900 {
				t.Fatal(out)
			}
			if mode == "delayed_complete" && (len(*out.Samples) != 1 || (*out.Samples)[0].RTTMS < 1000) {
				t.Fatal(out.Samples)
			}
		})
	}
}

func TestVersionUsesReadOnlyDeadline(t *testing.T) {
	c, p := net.Pipe()
	defer c.Close()
	defer p.Close()
	result := make(chan error, 1)
	go func() {
		b, err := ZeroCheckVersion(context.Background(), c, 0x10, nil)
		if err == nil && VersionString(b) != "5.07" {
			err = fmt.Errorf("version %x", b)
		}
		result <- err
	}()
	p.SetDeadline(time.Now().Add(2 * time.Second))
	req := readHex(t, p, "3b032010fecf")
	time.Sleep(1070 * time.Millisecond)
	reply, _ := hex.DecodeString("3b051020fe0507c1")
	if _, err := p.Write(append(req, reply...)); err != nil {
		t.Fatal(err)
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}
}

// Field summary Case B. A half reply blocks the stream for 4085 ms, then the
// late position and both stopping replies arrive together.
func TestSynthetic4085msTrackingReplyDoesNotBlockStopping(t *testing.T) {
	c, p := net.Pipe()
	defer c.Close()
	defer p.Close()
	_ = p.SetDeadline(time.Now().Add(8 * time.Second))
	result := make(chan mount.JogResult, 1)
	go func() { result <- SiderealTrial(c, 300, make(chan struct{}), func() {}) }()
	start, pos := "3b06201006003bb7d2", "3b03201001cc"
	ra, dec := "3b06201006000000c4", "3b06201107000000c2"
	readHex(t, p, start)
	sendHex(t, p, start+"3b0410200601c5")
	readHex(t, p, pos)
	sent := time.Now()
	sendHex(t, p, pos+"3b0610")
	_ = p.SetReadDeadline(sent.Add(3400 * time.Millisecond))
	readHex(t, p, ra)
	_ = p.SetReadDeadline(sent.Add(3900 * time.Millisecond))
	readHex(t, p, dec)
	time.Sleep(time.Until(sent.Add(4085 * time.Millisecond)))
	sendHex(t, p, "2001fffffecd"+ra+"3b0410200601c5"+dec+"3b0411200701c3")
	out := <-result
	if !out.SampleFault || out.TimeoutReason != "POSITION_timeout" || !out.RA || !out.DEC || out.PositionStreamUncertain ||
		out.StopConfirmationMS < 800 || out.StopConfirmationMS >= 3000 || out.ZeroAttempts != [2]int{1, 1} || len(*out.Samples) != 0 {
		t.Fatal(out)
	}
}
