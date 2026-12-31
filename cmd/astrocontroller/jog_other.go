//go:build (!linux && !windows) || android

package main

import (
	"errors"
	"net"
)

func serveDesktopJog(net.Listener, string, string, string) error {
	return errors.New("desktop Jog supports Linux and Windows")
}

func defaultReportDir(config string) (string, error) { return config, nil }
