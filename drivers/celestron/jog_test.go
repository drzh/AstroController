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
		sidereal bool
	}{
		{mount.RA, true, "3b0420102401a7", "3b0410202401a7", false},
		{mount.RA, false, "3b0420102501a6", "3b0410202501a6", false},
		{mount.DEC, true, "3b0420112401a6", "3b0411202401a6", false},
		{mount.DEC, false, "3b0420112501a5", "3b0411202501a5", false},
		{mount.RA, true, "3b06201006003bb7d2", "3b0410200601c5", true},
	} {
		for _, mode := range []string{"normal", "released_before_ack", "lost_start", "bad_start", "lost_zero", "wrong_echo", "premature_zero", "lost_second", "lost_link", "cancelled"} {
			t.Run(direction.tx+"/"+mode, func(t *testing.T) {
				client, peer := net.Pipe()
				defer peer.Close()
				peer.SetDeadline(time.Now().Add(8 * time.Second))
				release, active := make(chan struct{}), make(chan struct{})
				if mode == "cancelled" {
					close(release)
				}
				result := make(chan mount.JogResult, 1)
				go func() {
					onStart := func() { close(active) }
					if direction.sidereal {
						result <- celestron.SiderealNorth(client, release, onStart)
					} else {
						result <- celestron.JogOnce(client, direction.axis, direction.positive, 1, release, onStart)
					}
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
				if direction.sidereal {
					ra, dec = "3b06201006000000c4", "3b06201107000000c2"
					ar, dr = "3b0410200601c5", "3b0411200701c3"
				}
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
				case "premature_zero":
					reply(direction.tx + direction.rx + ra + ar)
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
				if direction.sidereal && !ok {
					if mode != "lost_second" {
						read(ra)
					}
					read(dec)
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

func TestTrackingSampleStopPriority(t *testing.T) {
	for _, mode := range []string{"late_dec_150514", "stop_pending", "timeout", "bad_checksum", "coalesced_late", "ra_retry", "late_ra_during_dec", "ra_lost"} {
		t.Run(mode, func(t *testing.T) {
			client, peer := net.Pipe()
			defer peer.Close()
			defer client.Close()
			peer.SetDeadline(time.Now().Add(6 * time.Second))
			stop := make(chan struct{})
			result := make(chan mount.JogResult, 1)
			go func() { result <- celestron.SiderealTrial(client, 60, stop, func() {}) }()
			read := func(want string) {
				t.Helper()
				raw := make([]byte, len(want)/2)
				if _, err := io.ReadFull(peer, raw); err != nil || hex.EncodeToString(raw) != want {
					t.Fatalf("want %s got %x %v", want, raw, err)
				}
			}
			reply := func(s string) {
				raw, _ := hex.DecodeString(s)
				if _, err := peer.Write(raw); err != nil {
					t.Fatal(err)
				}
			}
			start, position := "3b06201006003bb7d2", "3b03201001cc"
			ra, dec := "3b06201006000000c4", "3b06201107000000c2"
			read(start)
			reply(start + "3b0410200601c5")
			read(position)
			if mode == "stop_pending" {
				close(stop)
				peer.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
			}
			if mode == "late_dec_150514" {
				reply(position + "3b061020010227fba5")
				read("3b03201101cb")
			}
			if mode == "bad_checksum" {
				reply(position + "3b06102001fffffe00")
			}
			read(ra)
			if mode == "bad_checksum" {
				read(dec)
				read(ra)
				read(dec)
				if out := <-result; out.RA || out.DEC || !out.SampleFault {
					t.Fatal(out)
				}
				return
			}
			peer.SetReadDeadline(time.Now().Add(2 * time.Second))
			positionPair := position + "3b06102001fffffecd"
			raPair := ra + "3b0410200601c5"
			decPair := dec + "3b0411200701c3"
			switch mode {
			case "stop_pending", "coalesced_late":
				// The captured position pair and zero pair can arrive in one read.
				// An unpaired ACK makes attribution unsafe, even with a later pair.
				reply("3b0410200601c5" + positionPair + positionPair + raPair)
			case "late_dec_150514":
				reply("3b03201101cb3b06112001290efd94" + raPair)
			case "timeout":
				reply(raPair)
			}
			read(dec)
			if mode == "late_ra_during_dec" {
				reply(raPair + raPair + decPair)
			} else {
				reply(decPair)
			}
			unconfirmedRA := mode == "ra_retry" || mode == "ra_lost" || mode == "stop_pending" ||
				mode == "coalesced_late" || mode == "late_ra_during_dec"
			if unconfirmedRA {
				read(ra)
				if mode == "ra_retry" {
					reply(raPair)
				}
			}
			out := <-result
			if out.RA == unconfirmedRA || !out.DEC || out.SampleFault != (mode != "stop_pending") {
				t.Fatal(out)
			}
			want := 1
			if unconfirmedRA {
				want = 2
			}
			if out.ZeroAttempts != [2]int{want, 1} {
				t.Fatal(out)
			}

		})
	}
}

func TestSiderealProfiles(t *testing.T) {
	for profile, want := range map[string]string{"Original": "3b06201006003bb7d2", "Calibration A": "3b06201006003c2860", "Calibration B": "3b06201006003c295f", "Calibration C": "3b06201006003c2a5e", "0x003C29": "", "Calibration D": "", "": ""} {
		client, peer := net.Pipe()
		peer.SetDeadline(time.Now().Add(time.Second))
		done := make(chan mount.JogResult, 1)
		go func() {
			done <- celestron.RunSidereal(client, mount.SiderealTrial{Seconds: 60, Profile: profile}, make(chan struct{}), func() {})
			client.Close()
		}()
		b := make([]byte, 9)
		n, _ := io.ReadFull(peer, b)
		peer.Close()
		out := <-done
		if hex.EncodeToString(b[:n]) != want || out.Attempted != (want != "") {
			t.Fatalf("%s: %x %+v", profile, b[:n], out)
		}
	}
}
