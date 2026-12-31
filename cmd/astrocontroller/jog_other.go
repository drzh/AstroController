//go:build (!linux && !windows) || android

package main

import (
	"errors"
	"net"
)

func serveDesktopJog(net.Listener, string, string) error {
	return errors.New("desktop Jog supports Linux and Windows")
}
