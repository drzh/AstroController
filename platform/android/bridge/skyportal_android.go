package bridge

import (
	"context"
	"net"
	"syscall"
	"time"

	"astrocontroller/core/transport"
	"astrocontroller/server"
)

// SkyPortalWiFi binds an unconnected socket to the checked Wi-Fi network.
// The descriptor is borrowed for this callback only.
type SkyPortalWiFi interface {
	Bind(fd int64) bool
}

// StartInspect is only used by the Android Inspect build. Check the route
// on each manual scan. There is no DNS, default-network fallback or retry.
func StartInspect(dir string, wifi SkyPortalWiFi, display Display) (string, error) {
	return startSkyPortal(dir, "inspect", wifi, display)
}

func StartJog(dir string, wifi SkyPortalWiFi, display Display) (string, error) {
	return startSkyPortal(dir, "jog", wifi, display)
}

func StartZeroCheck(dir string, wifi SkyPortalWiFi, display Display) (string, error) {
	return startSkyPortal(dir, "stopcheck", wifi, display)
}

func startSkyPortal(dir, mode string, wifi SkyPortalWiFi, display Display) (string, error) {
	if wifi == nil {
		return "", server.ErrWiFi
	}
	dial := func(limit time.Duration) transport.Open {
		return func(ctx context.Context) (net.Conn, error) {
			d := net.Dialer{Timeout: limit, Control: func(_, _ string, c syscall.RawConn) error {
				bound := false
				err := c.Control(func(fd uintptr) { bound = wifi.Bind(int64(fd)) })
				if err != nil || !bound {
					return server.ErrWiFi
				}
				return nil
			}}
			return d.DialContext(ctx, "tcp4", "1.2.3.4:2000")
		}
	}
	return start(dir, mode, dial(2500*time.Millisecond), dial(3*time.Second), display)
}
