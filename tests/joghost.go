//go:build ignore

// This test process has no mount connector. Every exchange stays in memory.
package main

import (
	"bufio"
	"context"
	"fmt"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"astrocontroller/core/protocol"
	"astrocontroller/core/tracking"
	"astrocontroller/server"
)

func fixture(context.Context) (net.Conn, error) {
	c, p := net.Pipe()
	go func() {
		defer p.Close()
		r := bufio.NewReader(p)
		moving := false
		zeroStep := 0
		positions := 0
		axis := byte(0)
		var trackingStart time.Time
		var tracked uint32
		var delayedSample []byte
		for {
			f, err := protocol.ReadStrict(r)
			if err != nil {
				return
			}
			req, _ := f.Encode()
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
				if f.Command == 0x06 && f.To == protocol.RA && string(f.Data) == "\x00\x3b\xb7" {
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
					counts := math.Round(time.Since(trackingStart).Seconds() * tracking.Sidereal * (1 << 24) / 1296000)
					tracked = (0xfffffe + uint32(counts)) & 0xffffff
				}
				if os.Args[2] == "lost_tracking_stop" && zeroStep == 3 {
					return
				}
				if os.Args[2] == "lost_zero" && zeroStep == 1 {
					return
				}
			case protocol.Position:
				positions++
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
							counts := math.Round(time.Since(trackingStart).Seconds() * tracking.Sidereal * (1 << 24) / 1296000)
							tracked = (0xfffffe + uint32(counts)) & 0xffffff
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
	app, err := server.NewJog(port, filepath.Join(os.Args[1], "prefs.json"), fixture)
	if err != nil {
		panic(err)
	}
	defer app.Shutdown()
	go http.Serve(l, app)
	fmt.Println("http://" + l.Addr().String() + "/#test")
	bufio.NewScanner(os.Stdin).Scan()
}
