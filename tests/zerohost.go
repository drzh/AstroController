//go:build ignore

// A browser test host with no hardware dialer.
package main

import (
	"bufio"
	"context"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"

	"astrocontroller/server"
)

func fixture(context.Context) (net.Conn, error) {
	a, b := net.Pipe()
	go func() {
		defer b.Close()
		for _, pair := range [][2]string{
			{"3b032010fecf", "3b051020fe0507c1"},
			{"3b032011fece", "3b051120fe0507c0"},
			{"3b0420102400a8", "3b0410202401a7"},
			{"3b0420112400a7", "3b0411202401a6"},
		} {
			q := make([]byte, len(pair[0])/2)
			if _, err := io.ReadFull(b, q); err != nil || hex.EncodeToString(q) != pair[0] {
				return
			}
			rx, _ := hex.DecodeString(pair[1])
			if _, err := b.Write(append(q, rx...)); err != nil {
				return
			}
		}
	}()
	return a, nil
}
func main() {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	defer l.Close()
	_, port, _ := net.SplitHostPort(l.Addr().String())
	app, err := server.NewZeroCheck(port, filepath.Join(os.Args[1], "prefs.json"), fixture)
	if err != nil {
		panic(err)
	}
	defer app.Shutdown()
	go http.Serve(l, app)
	fmt.Println("http://" + l.Addr().String() + "/#test")
	bufio.NewScanner(os.Stdin).Scan()
}
