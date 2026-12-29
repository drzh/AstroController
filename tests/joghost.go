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
		for step := 0; ; step++ {
			f, err := protocol.ReadStrict(r)
			if err != nil {
				return
			}
			req, _ := f.Encode()
			data := []byte{1}
			if f.Command == protocol.Version {
				data = []byte{5, 7}
			}
			if step == 6 && os.Args[2] == "fault" {
				return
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
