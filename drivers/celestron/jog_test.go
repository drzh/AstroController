package celestron_test

import (
	"astrocontroller/core/mount"
	"astrocontroller/drivers/celestron"
	"encoding/hex"
	"io"
	"net"
	"testing"
	"time"
)

func TestJogWireOrder(t *testing.T) {
	for _, direction := range []struct {
		axis     mount.Axis
		positive bool
		tx, rx   string
	}{
		{mount.RA, true, "3b0420102401a7", "3b0410202401a7"},
		{mount.RA, false, "3b0420102501a6", "3b0410202501a6"},
		{mount.DEC, true, "3b0420112401a6", "3b0411202401a6"},
		{mount.DEC, false, "3b0420112501a5", "3b0411202501a5"},
	} {
		for _, mode := range []string{"normal", "released_before_ack", "lost_start", "bad_start", "lost_zero", "wrong_echo", "lost_second", "lost_link", "cancelled"} {
			t.Run(direction.tx+"/"+mode, func(t *testing.T) {
				client, peer := net.Pipe()
				defer peer.Close()
				peer.SetDeadline(time.Now().Add(4 * time.Second))
				release, active := make(chan struct{}), make(chan struct{})
				if mode == "cancelled" {
					close(release)
				}
				result := make(chan mount.JogResult, 1)
				go func() {
					result <- celestron.JogOnce(client, direction.axis, direction.positive, 1, release, func() { close(active) })
					client.Close()
				}()
				read := func(tx string) {
					t.Helper()
					data := make([]byte, len(tx)/2)
					if _, err := io.ReadFull(peer, data); err != nil || hex.EncodeToString(data) != tx {
						t.Fatal("wire order", tx, hex.EncodeToString(data), err)
					}
				}
				reply := func(raw string) {
					t.Helper()
					data, _ := hex.DecodeString(raw)
					if _, err := peer.Write(data); err != nil {
						t.Fatal(err)
					}
				}
				ra, dec := "3b0420102400a8", "3b0420112400a7"
				ar, dr := "3b0410202401a7", "3b0411202401a6"
				if direction.axis == mount.DEC {
					ra, dec, ar, dr = dec, ra, dr, ar
				}
				if mode == "cancelled" {
					if n, err := peer.Read(make([]byte, 1)); n != 0 || err != io.EOF {
						t.Fatal("cancelled start")
					}
					if (<-result).Attempted {
						t.Fatal("unexpected attempt")
					}
					return
				}
				read(direction.tx)
				switch mode {
				case "bad_start":
					reply(direction.tx + "3b0410202401a8")
				case "lost_start":
					// A start timeout must attempt zero on the same open connection.
				case "released_before_ack":
					close(release)
				default:
					reply(direction.tx + direction.rx)
					select {
					case <-active:
					case <-time.After(time.Second):
						t.Fatal("missing ACK")
					}
					if mode == "lost_link" {
						peer.Close()
						if out := <-result; !out.Attempted || out.RA || out.DEC {
							t.Fatal(out)
						}
						return
					}
					close(release)
				}
				read(ra)
				if mode == "released_before_ack" {
					reply(direction.tx + direction.rx)
				}
				ok := mode == "normal" || mode == "released_before_ack"
				if ok || mode == "lost_second" {
					reply(ra + ar)
				}
				if mode == "wrong_echo" {
					reply(direction.tx + ar)
				}
				read(dec)
				if ok {
					reply(dec + dr)
				}
				if n, err := peer.Read(make([]byte, 1)); n != 0 || err != io.EOF {
					t.Fatal("extra command")
				}
				out := <-result
				if !out.Attempted || (out.StartAck && out.RA && out.DEC) != ok || out.StartMS > out.ZeroMS || out.ZeroMS > out.EndMS {
					t.Fatal(out)
				}
			})
		}
	}
}

func TestJogRates(t *testing.T) {
	// Rate 5 is transcribed verbatim from stream 5, packets 235, 258, 302 and 345.
	captured := []string{"3b0420102505a2", "3b0420102405a3", "3b0420112405a2", "3b0420112505a1"}
	for i, raw := range captured {
		for rate := 0; rate <= 10; rate++ {
			client, peer := net.Pipe()
			peer.SetDeadline(time.Now().Add(time.Second))
			end := make(chan mount.JogResult, 1)
			go func() {
				end <- celestron.JogOnce(client, mount.Axis(i/2), i == 1 || i == 2, rate, make(chan struct{}), func() {})
				client.Close()
			}()
			b := make([]byte, 7)
			n, err := io.ReadFull(peer, b)
			peer.Close()
			result := <-end
			if rate == 0 || rate == 10 {
				if err != io.EOF || n != 0 || result.Attempted {
					t.Fatal("invalid rate", rate)
				}
				continue
			}
			want, _ := hex.DecodeString(raw)
			want[5] = byte(rate)
			want[6] += 5 - byte(rate)
			if err != nil || !result.Attempted || string(b) != string(want) {
				t.Fatalf("rate %d got %x, want %x", rate, b, want)
			}
		}
	}
}
