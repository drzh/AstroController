//go:build (linux && !android) || windows

package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"time"

	"astrocontroller/core/transport"
	"astrocontroller/server"
)

const skyPortalEndpoint = "1.2.3.4:2000"

var skyPortalSubnet = netip.MustParsePrefix("1.2.3.0/28")
var skyPortalGateway = netip.MustParseAddr("1.2.3.4")

func skyPortalHost(prefix netip.Prefix) bool {
	addr := prefix.Addr()
	return prefix.Bits() == skyPortalSubnet.Bits() && addr.Is4() && skyPortalSubnet.Contains(addr) &&
		addr != skyPortalGateway && addr.As4()[3] >= 1 && addr.As4()[3] <= 14
}

func verifiedSkyPortalInterface(name string) (*net.Interface, net.IP, error) {
	nic, err := net.InterfaceByName(name)
	if err != nil || nic.Flags&net.FlagUp == 0 || nic.Flags&net.FlagLoopback != 0 ||
		!portalWiFiGateway(nic) {
		return nil, nil, fmt.Errorf("%w: select the connected SkyPortal Wi-Fi interface with gateway %s", server.ErrWiFi, skyPortalGateway)
	}
	addrs, err := nic.Addrs()
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %v", server.ErrWiFi, err)
	}
	var local net.IP
	for _, addr := range addrs {
		prefix, err := netip.ParsePrefix(addr.String())
		if err == nil && skyPortalHost(prefix) {
			if local != nil {
				return nil, nil, fmt.Errorf("%w: ambiguous SkyPortal host address", server.ErrWiFi)
			}
			local = net.IP(prefix.Addr().AsSlice())
		}
	}
	if local == nil {
		return nil, nil, fmt.Errorf("%w: the selected interface needs a host address on %s", server.ErrWiFi, skyPortalSubnet)
	}
	return nic, local, nil
}

// Inspect the selected Wi-Fi interface at each dial, and pin both the
// interface and source address before touching the fixed endpoint.
func desktopPortalOpener(name string, timeout time.Duration) transport.Open {
	return func(ctx context.Context) (net.Conn, error) {
		nic, local, err := verifiedSkyPortalInterface(name)
		if err != nil {
			return nil, err
		}
		dial := net.Dialer{
			Timeout: timeout, LocalAddr: &net.TCPAddr{IP: local},
			Control: func(_, _ string, raw syscall.RawConn) error {
				var bindErr error
				if err := raw.Control(func(fd uintptr) { bindErr = bindPortalInterface(fd, nic) }); err != nil {
					return err
				}
				if bindErr != nil {
					return fmt.Errorf("%w: %v", server.ErrWiFi, bindErr)
				}
				return nil
			},
		}
		return dial.DialContext(ctx, "tcp4", skyPortalEndpoint)
	}
}

func defaultReportDir(config string) (string, error) {
	if runtime.GOOS != "linux" {
		return filepath.Join(config, "jog", "reports"), nil
	}
	base := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(base) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "AstroController", "reports"), nil
}

func serveDesktopJog(l net.Listener, dir, nic, reports string) error {
	port := strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
	app, err := server.NewJogWithReports(port, filepath.Join(dir, "jog", "preferences.json"), reports,
		desktopPortalOpener(nic, 2500*time.Millisecond), desktopPortalOpener(nic, 3*time.Second))
	if err != nil {
		return err
	}
	app.EnableDesktopJog()
	key := rand.Text()
	srv := http.Server{Handler: app.LocalSessionHandler(key), ReadHeaderTimeout: 3 * time.Second,
		ReadTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan struct{})
	go func() {
		defer close(done)
		<-ctx.Done()
		app.Shutdown()
		_ = srv.Close()
	}()
	log.Printf("AstroController v%s Jog · %s · http://127.0.0.1:%s/#%s", server.Version, nic, port, key)
	err = srv.Serve(l)
	stop()
	<-done
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
