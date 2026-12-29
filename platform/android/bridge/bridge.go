// Package bridge exposes isolated app lifecycles to gomobile.
package bridge

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"net"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	"astrocontroller/core/safety"
	"astrocontroller/core/transport"
	"astrocontroller/server"
	"astrocontroller/simulator"
)

var lifecycle sync.Mutex
var current *instance

type instance struct {
	app    *server.Server
	srv    *http.Server
	cancel context.CancelFunc
}

// Display only changes the foreground window. Implementations post to the UI thread.
type Display interface{ KeepScreenOn(enabled bool) }

func Start(dir string) (string, error)                      { return start(dir, "demo", nil, nil) }
func StartReadOnly(dir string) (string, error)              { return start(dir, "inspect", nil, nil) }
func StartDemo(dir string, display Display) (string, error) { return start(dir, "demo", nil, display) }
func start(dir, mode string, open transport.Open, display Display) (string, error) {
	lifecycle.Lock()
	defer lifecycle.Unlock()
	if current != nil {
		return "", errors.New("already started")
	}
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	_, port, _ := net.SplitHostPort(l.Addr().String())
	var app *server.Server
	var sup *safety.Supervisor
	switch mode {
	case "jog":
		app, err = server.NewJog(port, filepath.Join(dir, "jog", "preferences.json"), open)
	case "stopcheck":
		app, err = server.NewZeroCheck(port, filepath.Join(dir, "stopcheck", "preferences.json"), open)
	case "inspect":
		app, err = server.NewInspector(port, filepath.Join(dir, "real", "devices.json"), open)
	case "demo":
		sup = safety.New(&simulator.Motor{Firmware: [2]string{"5.07", "5.07"}}, time.Now)
		app, err = server.New(port, filepath.Join(dir, "demo", "preferences.json"), sup)
	default:
		err = errors.New("unsupported mode")
	}
	if err != nil {
		l.Close()
		return "", err
	}
	if display != nil {
		app.AttachDisplay(display.KeepScreenOn)
	}
	// A different local app must not be able to obtain a control session.
	// The fragment never appears in HTTP request URLs.
	key := rand.Text()
	ctx, cancel := context.WithCancel(context.Background())
	srv := &http.Server{
		BaseContext: func(net.Listener) context.Context { return ctx },
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/api/v1/session" && subtle.ConstantTimeCompare([]byte(key), []byte(r.Header.Get("X-Demo-Key"))) != 1 {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}
			app.ServeHTTP(w, r)
		}),
		ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384,
	}
	current = &instance{app, srv, cancel}
	go func() { _ = srv.Serve(l) }()
	go func() {
		if sup == nil {
			return
		}
		ticker := time.NewTicker(25 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				sup.Check()
			}
		}
	}()
	return "http://" + l.Addr().String() + "/#" + key, nil
}

func Stop() {
	lifecycle.Lock()
	defer lifecycle.Unlock()
	if current == nil {
		return
	}
	current.app.Shutdown()
	current.cancel()
	current.srv.Close()
	current = nil
}

// InterruptJog lets Android revoke a hold even if WebView is suspended.
func InterruptJog() {
	lifecycle.Lock()
	defer lifecycle.Unlock()
	if current != nil {
		current.app.InterruptJog()
	}
}
