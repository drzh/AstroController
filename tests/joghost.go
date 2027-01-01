//go:build ignore

// This test process has no mount connector. Every exchange stays in memory.
package main

import (
	"bufio"
	"context"
	"fmt"
	"math"
	"math/rand"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"time"

	"astrocontroller/core/protocol"
	"astrocontroller/core/tracking"
	"astrocontroller/server"
)

// Optional fault injection for the timed_sidereal in-memory peer.
func parameter(key string) float64 {
	value, _ := strconv.ParseFloat(os.Getenv("JOG_SIM_"+key), 64)
	return value
}

var connections atomic.Int32

func fixture(context.Context) (net.Conn, error) {
	serial := connections.Add(1)
	c, p := net.Pipe()
	go func() {
		defer p.Close()
		r := bufio.NewReader(p)
		moving := false
		zeroStep := 0
		positions := 0
		postReads := 0
		axis := byte(0)
		var trackingStart time.Time
		var tracked uint32
		rng := rand.New(rand.NewSource(74))
		position := func() uint32 {
			t := math.Max(0, time.Since(trackingStart).Seconds()-parameter("STARTUP_MS")/1000)
			arcsec := t*(tracking.Sidereal+parameter("BIAS_ARCSEC_S")) + rng.NormFloat64()*parameter("NOISE_ARCSEC")
			return (0xfffffe + uint32(int64(math.Round(arcsec*(1<<24)/1296000)))) & 0xffffff
		}
		var delayedSample []byte
		for {
			f, err := protocol.ReadStrict(r)
			if err != nil {
				return
			}
			req, _ := f.Encode()
			if os.Args[2] == "recover_stop" && serial > 1 {
				if f.Command != protocol.Position {
					panic("non-position frame on recovery socket")
				}
				data := []byte{0xff, 0xff, 0xfe}
				if f.To == protocol.RA {
					data = []byte{0, 0, 3}
				}
				ack, _ := (protocol.Frame{From: f.To, To: f.From, Command: f.Command, Data: data}).Encode()
				if _, err := p.Write(append(req, ack...)); err != nil {
					return
				}
				continue
			}
			if os.Args[2] == "diagnostic_recover" && f.Command != protocol.Position {
				panic("diagnostic sent a non-position frame")
			}
			if os.Args[2] == "diagnostic_recover" && serial == 1 {
				// Keep an unfinished position frame on the old stream and try a
				// late reply plus duplicate ACK after the client has timed out.
				p.Write(append(req, []byte{0x3b, 0x06, 0x10}...))
				time.Sleep(1100 * time.Millisecond)
				if _, err := p.Write([]byte{0x20, 1, 0xff, 0xff, 0xfe, 0xcd, 0x3b, 4, 0x10, 0x20, 6, 1, 0xc5}); err == nil {
					panic("old socket was reused")
				}
				return
			}
			data := []byte{1}
			if f.Command == protocol.Version {
				if os.Args[2] == "lost_version" {
					return
				}
				if os.Args[2] == "timeout_version" {
					// Block until the client times out and closes the pipe.
					_, _ = r.ReadByte()
					return
				}
				data = []byte{5, 7}
			}
			switch f.Command {
			case 0x06, 0x07:
				if f.Command == 0x06 && f.To == protocol.RA && (string(f.Data) == "\x00\x3b\xb7" || string(f.Data) == "\x00\x3c\x28" || string(f.Data) == "\x00\x3c\x29" || string(f.Data) == "\x00\x3c\x2a") {
					if zeroStep != 2 || positions != 2 || moving {
						return
					}
					trackingStart = time.Now()
					moving = true
					axis = f.To
					break
				}
				if len(f.Data) != 3 || f.Data[0] != 0 || f.Data[1] != 0 || f.Data[2] != 0 {
					return
				}
				zeroStep++
				if zeroStep == 3 && !trackingStart.IsZero() {
					tracked = position()
				}
				if os.Args[2] == "lost_tracking_stop" && zeroStep == 3 {
					return
				}
				if os.Args[2] == "lost_zero" && zeroStep == 1 {
					return
				}
			case protocol.Position:
				positions++
				if os.Args[2] == "recover_stop" && zeroStep >= 4 {
					postReads++
					if postReads == 4 {
						return
					} // Simulate a disconnect during the first follow-up.
				}
				if os.Args[2] == "lost_sample" && moving && zeroStep == 2 {
					continue
				}
				data = []byte{0xff, 0xff, 0xfe}
				if zeroStep == 2 && positions == 5 && os.Args[2] == "drift" {
					data = []byte{0, 0, 4}
				}
				if moving && f.To == axis {
					switch os.Args[2] {
					case "post_failure":
						return
					case "timed_sidereal":
						if zeroStep == 2 {
							tracked = position()
						}
						data = []byte{byte(tracked >> 16), byte(tracked >> 8), byte(tracked)}
					case "tracking_drift":
						data = []byte{0, 0, byte(positions)}
					case "unchanged":
					default:
						data = []byte{0, 0, 3}
					}
				}
			case 0x24, 0x25:
				if f.Data[0] > 0 {
					moving = true
					axis = f.To
				} else if moving && os.Args[2] == "fault" {
					return
				}
			}
			ack, _ := (protocol.Frame{From: f.To, To: f.From, Command: f.Command, Data: data}).Encode()
			reply := append(req, ack...)
			if os.Args[2] == "delayed_sample" {
				if f.Command == protocol.Position && moving && zeroStep == 2 {
					delayedSample = reply
					continue
				}
				if f.Command == 0x06 && zeroStep == 3 && len(delayedSample) > 0 {
					reply = append(delayedSample, reply...)
					delayedSample = nil
				}
			}
			if f.Command == protocol.Position && moving && zeroStep == 2 {
				time.Sleep(time.Duration(parameter("RTT_MS")) * time.Millisecond)
			}
			if os.Args[2] == "diagnostic_recover" {
				if _, err := p.Write(reply[:3]); err != nil {
					return
				}
				reply = reply[3:]
			}
			if _, err := p.Write(reply); err != nil {
				return
			}
		}
	}()
	return c, nil
}
func main() {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	defer l.Close()
	_, port, _ := net.SplitHostPort(l.Addr().String())
	app, err := server.NewSimulatedJog(port, filepath.Join(os.Args[1], "prefs.json"), fixture)
	if err != nil {
		panic(err)
	}
	defer app.Shutdown()
	if os.Args[2] == "desktop_jog" {
		app.EnableDesktopJog()
	}
	if os.Args[2] == "desktop_jog" {
		go http.Serve(l, app.LocalSessionHandler("test"))
	} else {
		go http.Serve(l, app)
	}
	fmt.Println("http://" + l.Addr().String() + "/#test")
	bufio.NewScanner(os.Stdin).Scan()
}
