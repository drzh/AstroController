package server

import (
	"context"
	"net"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestJogNoHTTPControl(t *testing.T) {
	var opens atomic.Int32
	open := func(context.Context) (net.Conn, error) { opens.Add(1); return nil, ErrWiFi }
	s, err := NewJog("8765", filepath.Join(t.TempDir(), "prefs.json"), open)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Shutdown()
	s.sessions["local"] = time.Time{}
	s.inspect.clients["local"] = &inspectionClient{Generation: 1}
	for _, path := range []string{"connect", "device", "sample", "zero-check", "tracking_zero", "arm", "jog", "start", "manual", "tracking", "raw", "authorize", "simulate", "stop", "disconnect"} {
		w := postLocal(s, path, confirmZero(1))
		if w.Code != 403 {
			t.Fatal(path, w.Code)
		}
	}
	if opens.Load() != 0 {
		t.Fatal("HTTP attempted device traffic")
	}
	s.InterruptJog()
	if s.inspect.jog.JogStatus().Phase != "locked" {
		t.Fatal("interrupt armed the device")
	}
}
