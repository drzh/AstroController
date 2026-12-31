//go:build (linux && !android) || windows

package main

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"os"
	"testing"
	"time"

	"astrocontroller/server"
)

func TestSkyPortalHost(t *testing.T) {
	for in, want := range map[string]bool{
		"1.2.3.5/28": true, "1.2.3.14/28": true, "1.2.3.0/28": false,
		"1.2.3.4/28": false, "1.2.3.15/28": false, "1.2.3.5/24": false,
		"192.168.4.5/28": false, "fe80::5/64": false,
	} {
		if skyPortalHost(netip.MustParsePrefix(in)) != want {
			t.Fatal(in)
		}
	}
}

func TestDesktopJogRejectsUnverifiedInterface(t *testing.T) {
	if _, err := desktopPortalOpener("missing-astrocontroller-device", time.Second)(context.Background()); !errors.Is(err, server.ErrWiFi) {
		t.Fatal(err)
	}
	nics, err := net.Interfaces()
	if err != nil {
		t.Fatal(err)
	}
	for _, nic := range nics {
		if nic.Flags&net.FlagLoopback == 0 {
			continue
		}
		if _, err := desktopPortalOpener(nic.Name, time.Second)(context.Background()); !errors.Is(err, server.ErrWiFi) {
			t.Fatal(err)
		}
		return
	}
	t.Skip("no loopback interface on " + os.Getenv("GOOS"))
}
