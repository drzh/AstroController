package drivers_test

import (
	"context"
	"encoding/hex"
	"io"
	"net"
	"testing"
	"time"

	"astrocontroller/drivers"
)

// The official app capture (packets 37/39, 138/140 and 141/143) and the
// user's Inspect read_once log share the same first three queries. Only
// Inspect queried DEC firmware. Positions differ between the two sessions.
var inspectExchanges = [...]struct{ tx, rx string }{
	{"3b032010fecf", "3b051020fe0507c1"},
	{"3b03201001cc", "3b06102001fffffecd"},
	{"3b03201101cb", "3b06112001000000c8"},
	{"3b032011fece", "3b051120fe0507c0"},
}

func TestSkyPortalCapture(t *testing.T) {
	for _, mode := range []string{"inspect", "slow_position", "missing_dec_version", "no_echo", "bad_checksum", "timeout", "wrong_axis"} {
		t.Run(mode, func(t *testing.T) {
			exchanges := inspectExchanges
			// Two counts before wrap on RA, an actual zero (not missing) on DEC.
			wantRA, wantDEC := 0xFFFFFE, 0
			if mode == "slow_position" {
				exchanges[2].rx = "3b06112001fff9ac24"
				wantDEC = 0xfff9ac
			}
			if mode == "missing_dec_version" {
				exchanges[1].rx = "3b0610200104821231"
				exchanges[2].rx = "3b06112001fff9ac24"
				wantRA, wantDEC = 0x048212, 0xfff9ac
			}
			client, peer := net.Pipe()
			defer peer.Close()
			peer.SetDeadline(time.Now().Add(3 * time.Second))
			type results struct {
				ra, dec drivers.AxisResult
				log     drivers.Trace
			}
			done := make(chan results, 1)
			go func() {
				var r results
				r.ra, r.dec = drivers.ReadSkyPortal(t.Context(), client, &r.log)
				done <- r
			}()
			for i, pair := range exchanges {
				b := make([]byte, 6)
				if _, err := io.ReadFull(peer, b); err != nil || hex.EncodeToString(b) != pair.tx {
					t.Fatalf("query %d: %x %v", i, b, err)
				}
				s := pair.tx + pair.rx
				if mode == "missing_dec_version" && i == 3 {
					peer.Close()
					break
				}
				if i == 0 {
					switch mode {
					case "timeout":
						s = pair.tx
					case "no_echo":
						s = pair.rx
					case "bad_checksum":
						s = pair.tx + "3b051020fe0507c2"
					case "wrong_axis":
						s = pair.tx + exchanges[3].rx
					case "missing_dec_version":
						// Discard a stale pre-echo reply and unrelated text. Neither may leak to trace.
						s = "3b051020fe0508c0" + "616263" + s
					}
				}
				bytes, _ := hex.DecodeString(s)
				if i == 2 && mode == "slow_position" {
					// The echo plus first reply byte arrived separately (capture packets 272 and 274).
					if _, err := peer.Write(bytes[:7]); err != nil {
						t.Fatal(err)
					}
					time.Sleep(1100 * time.Millisecond)
					bytes = bytes[7:]
				}
				if i == 1 {
					peer.Write(bytes[:4])
					bytes = bytes[4:]
				}
				if _, err := peer.Write(bytes); err != nil {
					t.Fatal(err)
				}
				if i == 0 && mode != "inspect" && mode != "slow_position" && mode != "missing_dec_version" {
					if mode != "timeout" {
						peer.Close()
					}
					break
				}
			}
			if n, err := peer.Read(make([]byte, 1)); n != 0 || err == nil {
				t.Fatal("unexpected write")
			}
			r := <-done
			if mode != "inspect" && mode != "slow_position" && mode != "missing_dec_version" {
				if r.ra.Version != "" || r.ra.VersionError == "" || r.dec.Error != "skipped" || len(r.log) > 2 {
					t.Fatal(r)
				}
				if mode == "timeout" && r.ra.VersionError != "timeout" {
					t.Fatal(r)
				}
				return
			}
			if r.ra.Error != "" || r.ra.VersionError != "" || r.ra.Version != "5.07" || r.ra.Degrees == nil || *r.ra.Degrees != float64(wantRA)*360/(1<<24) ||
				r.dec.Degrees == nil || *r.dec.Degrees != float64(wantDEC)*360/(1<<24) || r.dec.Error != "" {
				t.Fatal(r)
			}
			if mode == "missing_dec_version" {
				if r.dec.Version != "" || r.dec.VersionError == "" || len(r.log) != 10 {
					t.Fatal(r)
				}
			} else if r.dec.VersionError != "" || r.dec.Version != "5.07" || len(r.log) != 12 {
				t.Fatal(r)
			}
			if r.ra.Position == nil || r.dec.Position == nil || r.ra.Position.Count != uint32(wantRA) || r.dec.Position.Count != uint32(wantDEC) || r.ra.Position.ReceivedAt < r.ra.SampledAt || mode == "slow_position" && r.dec.Position.ElapsedMS < 1000 {
				t.Fatal("position receipt", r.ra.Position, r.dec.Position)
			}
			for i, e := range r.log {
				pair := exchanges[i/3]
				if e.Hex != []string{pair.tx, pair.tx, pair.rx}[i%3] || e.Direction != []string{"tx", "echo", "rx"}[i%3] {
					t.Fatal(e)
				}
			}
		})
	}
}

func TestSkyPortalCancelledBeforeWrite(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	a, b := net.Pipe()
	defer b.Close()
	ra, dec := drivers.ReadSkyPortal(ctx, a, nil)
	if ra.VersionError != "cancelled" || dec.Degrees != nil {
		t.Fatal(ra, dec)
	}
	if _, err := b.Read(make([]byte, 1)); err != io.EOF {
		t.Fatal(err)
	}
}
