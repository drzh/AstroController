package celestron

import (
	"astrocontroller/core/mount"
	"astrocontroller/core/protocol"
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"os"
	"testing"
	"time"
)

func readCapture(t *testing.T, id string) []mount.JogFrame {
	t.Helper()
	data, err := os.ReadFile("../../docs/acceptance/AstroController_20261230_" + id + "_sidereal_north.txt")
	if err != nil {
		t.Fatal(err)
	}
	var d struct {
		Trace      []mount.JogFrame
		AppVersion string
		Source     string
	}
	if err := json.Unmarshal(data, &d); err != nil || d.AppVersion != "0.7.4" || d.Source != "skyportal" {
		t.Fatal(err, d.AppVersion)
	}
	return d.Trace
}

func TestFieldTransactions(t *testing.T) {
	for _, tc := range []struct {
		id   string
		late int
	}{{"163536_951", 0}, {"163710_665", 1}, {"163903_217", 1}, {"164011_021", 0}} {
		b := Audit(75, readCapture(t, tc.id))
		if b.Late != tc.late || b.Unmatched != 0 || b.Ambiguous != 0 || !b.confirmed(0) || !b.confirmed(1) {
			t.Fatal(tc.id, b)
		}
		if tc.id == "163903_217" {
			var found bool
			for _, tx := range b.Transactions {
				if tx.Kind == "POSITION" && tx.Axis == "DEC" && tx.RTT == 614 && tx.Status == "late" {
					found = true
				}
			}
			if !found {
				t.Fatal("614 ms response lost during audit")
			}
		}
		if tc.id == "163710_665" && (len(b.Attempts) != 3 || b.start.RTT != 451 || b.Attempts[0].RTT != 150 || b.Attempts[2].Status != "missing") {
			t.Fatal(b)
		}
	}
}

func TestStartupTimeoutWireReplay(t *testing.T) {
	trace := readCapture(t, "163710_665")
	var frames [][]byte
	for _, f := range trace {
		if len(frames) == 0 && f.Hex != "3b06201006003c295f" {
			continue
		}
		data, _ := hex.DecodeString(f.Hex)
		frames = append(frames, data)
	}
	for _, mode := range []string{"batch", "fragmented", "ambiguous", "split_start", "dec_first", "dec_first_split"} {
		t.Run(mode, func(t *testing.T) {
			client, peer := net.Pipe()
			defer client.Close()
			defer peer.Close()
			peer.SetDeadline(time.Now().Add(4 * time.Second))
			done := make(chan mount.JogResult, 1)
			go func() {
				done <- RunSidereal(client, mount.SiderealTrial{Seconds: 60, Profile: "Calibration B"}, make(chan struct{}), func() { t.Error("resumed after late ACK") })
			}()
			read := func(want []byte) {
				data := make([]byte, len(want))
				if _, err := io.ReadFull(peer, data); err != nil || !bytes.Equal(data, want) {
					t.Fatalf("%x want %x %v", data, want, err)
				}
			}
			read(frames[0])
			if mode == "split_start" {
				peer.Write(frames[3][:4])
			}
			read(frames[1])
			read(frames[2])
			order := []int{3, 4, 5, 6, 7, 8}
			if mode == "ambiguous" {
				order = []int{3, 5, 6, 4, 7, 8}
			}
			if mode == "dec_first" || mode == "dec_first_split" {
				order = []int{3, 4, 6, 8, 5, 7}
			}
			var batch []byte
			for _, idx := range order {
				batch = append(batch, frames[idx]...)
			}
			if mode == "split_start" {
				batch = batch[4:]
			}
			if mode == "fragmented" || mode == "dec_first_split" {
				for _, c := range batch {
					if _, err := peer.Write([]byte{c}); err != nil {
						t.Fatal(err)
					}
				}
			} else if _, err := peer.Write(batch); err != nil {
				t.Fatal(err)
			}
			if mode == "ambiguous" {
				read(frames[1])
				peer.Close()
			}
			result := <-done
			if !result.DEC || result.TimeoutReason != "START_timeout" || result.RA != (mode != "ambiguous") || result.StartAck != result.RA {
				t.Fatal(result)
			}
			if mode != "ambiguous" && result.ZeroAttempts != [2]int{1, 1} {
				t.Fatal(result)
			}
		})
	}
}

func TestGenerationAndSharedAck(t *testing.T) {
	b := Book{generation: 2}
	at := time.Now()
	frame := func(v string) protocol.Frame {
		raw, _ := hex.DecodeString(v)
		f, err := protocol.ReadStrict(bufio.NewReader(bytes.NewReader(raw)))
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	start := frame("3b06201006003c295f")
	zero := frame("3b06201006000000c4")
	ack := frame("3b0410200601c5")
	tx := func(f protocol.Frame) { raw, _ := f.Encode(); b.send(raw, at, 0) }
	tx(start)
	b.receive(2, start, at)
	b.receive(1, ack, at)
	if b.start.Ack != 0 || b.Unmatched != 1 {
		t.Fatal(b)
	}
	tx(zero)
	b.receive(2, zero, at)
	b.receive(2, ack, at)
	b.receive(2, ack, at)
	if b.Ambiguous != 2 || b.start.Ack != 0 || b.confirmed(0) {
		t.Fatal(b)
	}
}

func TestDiagnosticWire(t *testing.T) {
	for _, mode := range []string{"normal", "late", "timeout", "cancel", "lost"} {
		t.Run(mode, func(t *testing.T) {
			c, p := net.Pipe()
			defer c.Close()
			defer p.Close()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			p.SetDeadline(time.Now().Add(2 * time.Second))
			done := make(chan mount.ProbeRow, 1)
			go func() { done <- ProbePosition(ctx, c, mount.DEC, 800*time.Millisecond) }()
			req := make([]byte, 6)
			if _, err := io.ReadFull(p, req); err != nil || hex.EncodeToString(req) != "3b03201101cb" {
				t.Fatal(req, err)
			}
			want := "ok"
			switch mode {
			case "cancel":
				cancel()
				want = "cancelled"
			case "timeout":
				want = "timeout"
			case "lost":
				p.Close()
				want = "tcp_disconnected"
			default:
				if mode == "late" {
					time.Sleep(614 * time.Millisecond)
					want = "late"
				}
				raw, _ := hex.DecodeString("3b03201101cb3b06112001000000c8")
				p.Write(raw)
			}
			row := <-done
			if row.Status != want || row.Timeout != (mode == "late" || mode == "timeout") {
				t.Fatal(row)
			}
		})
	}
}

func TestLateStopAndRetryEvidence(t *testing.T) {
	for _, mode := range []string{"late_dec", "pending_ack", "ambiguous_retry", "coalesced_tail"} {
		t.Run(mode, func(t *testing.T) {
			c, p := net.Pipe()
			defer c.Close()
			defer p.Close()
			p.SetDeadline(time.Now().Add(4 * time.Second))
			stop := make(chan struct{})
			done := make(chan mount.JogResult, 1)
			go func() { done <- SiderealTrial(c, 30, stop, func() { close(stop) }) }()
			read := func(expected string) {
				data := make([]byte, len(expected)/2)
				if _, err := io.ReadFull(p, data); err != nil || hex.EncodeToString(data) != expected {
					t.Fatalf("%x %v", data, err)
				}
			}
			send := func(data string) {
				v, _ := hex.DecodeString(data)
				if _, err := p.Write(v); err != nil {
					t.Fatal(err)
				}
			}
			start, ra, dec := "3b06201006003bb7d2", "3b06201006000000c4", "3b06201107000000c2"
			a, d := "3b0410200601c5", "3b0411200701c3"
			read(start)
			send(start + a)
			read(ra)
			switch mode {
			case "late_dec":
				send(ra + a)
				read(dec)
				time.Sleep(200 * time.Millisecond)
				send(dec + d)
			case "coalesced_tail":
				read(dec)
				send(dec + d + ra + a)
			case "pending_ack":
				send(ra)
				read(dec)
				send(dec + d)
				read(ra)
				send(a)
			case "ambiguous_retry":
				read(dec)
				send(dec + d)
				read(ra)
				send(ra + a)
				p.Close()
			}
			r := <-done
			if !r.DEC || r.RA != (mode != "ambiguous_retry") || (mode == "coalesced_tail" && r.ZeroAttempts[0] != 1) {
				t.Fatal(r)
			}
		})
	}
}
