//go:build ignore

// This test process has no mount connector. Every exchange stays in memory.
package main

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"

	"astrocontroller/core/protocol"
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
		for {
			f, err := protocol.ReadStrict(r)
			if err != nil {
				return
			}
			req, _ := f.Encode()
			data := []byte{1}
			if f.Command == protocol.Version {
				data = []byte{5, 7}
			}
			switch f.Command {
			case 0x06, 0x07:
				if len(f.Data) != 3 || f.Data[0] != 0 || f.Data[1] != 0 || f.Data[2] != 0 {
					return
				}
				zeroStep++
				if os.Args[2] == "lost_zero" && zeroStep == 1 {
					return
				}
			case protocol.Position:
				positions++
				data = []byte{0xff, 0xff, 0xfe}
				if zeroStep == 2 && positions == 5 && os.Args[2] == "drift" {
					data = []byte{0, 0, 4}
				}
				if moving && f.To == axis {
					switch os.Args[2] {
					case "post_failure":
						return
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
			if _, err := p.Write(append(req, ack...)); err != nil {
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
