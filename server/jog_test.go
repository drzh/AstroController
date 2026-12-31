package server

import (
	"astrocontroller/core/safety"
	"context"
	"net"
	"net/http/httptest"
	"os"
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

func TestLabPreferencesNeverArm(t *testing.T) {
	path := filepath.Join(t.TempDir(), "prefs.json")
	load := func() *Server {
		s, err := NewJog("8765", path, func(context.Context) (net.Conn, error) { t.Fatal("unexpected connection"); return nil, ErrWiFi })
		if err != nil {
			t.Fatal(err)
		}
		s.sessions["local"] = time.Time{}
		s.inspect.clients["local"] = &inspectionClient{Generation: 1}
		return s
	}
	s := load()
	defer s.Shutdown()
	update := func(lab string) int {
		return postLocal(s, "config", `{"language":"en","theme":"day","lab":`+lab+"}").Code
	}
	for _, v := range []string{
		`{"mode":"custom","multiplier":0.09}`,
		`{"mode":"custom","multiplier":2.01}`,
		`{"mode":"off","multiplier":1}`,
		`{"mode":"sidereal","multiplier":1,"seconds":31}`,
		`{"mode":"custom","multiplier":1,"start":true}`,
	} {
		if update(v) != 400 {
			t.Fatal(v)
		}
	}
	if update(`{"mode":"custom","south":true,"multiplier":2,"seconds":0}`) != 200 {
		t.Fatal("save")
	}
	if postLocal(s, "config", `{"language":"zh","theme":"night"}`).Code != 200 {
		t.Fatal("theme")
	}
	next := load()
	defer next.Shutdown()
	if next.inspect.file.Lab == nil || *next.inspect.file.Lab != (labPreferences{Mode: "custom", South: true, Multiplier: 2}) || next.inspect.jog.JogStatus().Phase != "locked" {
		t.Fatal("invalid reload")
	}
}

func TestJogUnconfirmedStopSurvivesHostRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "prefs.json")
	if err := save(path+".motion", true); err != nil {
		t.Fatal(err)
	}
	open := func(context.Context) (net.Conn, error) { t.Fatal("unexpected mount connection"); return nil, ErrWiFi }
	app, err := NewJog("8765", path, open)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Shutdown()
	jog := app.inspect.jog
	jog.DisconnectJog()
	st := jog.JogStatus()
	if !st.PowerCycleRequired || st.Phase != "fault" || st.Motion != "UNKNOWN" {
		t.Fatal(st)
	}
	in := safety.JogInput{Action: "arm_sidereal", Seconds: 300, AcceptSidereal: true, Clear: true, Stationary: true, Power: true, Exclusive: true, Seq: 1, Generation: st.Generation, SentAt: time.Now().UnixMilli()}
	if jog.JogInput(in) == nil {
		t.Fatal("armed without power cycle")
	}
	in = safety.JogInput{Action: "recover_power_cycle", Stationary: true, Seq: 2, Generation: st.Generation, SentAt: time.Now().UnixMilli()}
	if jog.JogInput(in) == nil {
		t.Fatal("recovered without confirmation")
	}
	in.PowerCycled = true
	in.SentAt = time.Now().UnixMilli()
	in.Seq++
	if err := jog.JogInput(in); err != nil {
		t.Fatal(err)
	}
	if st := jog.JogStatus(); st.PowerCycleRequired || st.Phase != "locked" {
		t.Fatal(st)
	}
	if b, err := os.ReadFile(path + ".motion"); err != nil || string(b) != "false\n" {
		t.Fatal(string(b), err)
	}
}

func TestDesktopJogSessionKey(t *testing.T) {
	app, err := NewJog("8765", filepath.Join(t.TempDir(), "prefs.json"), func(context.Context) (net.Conn, error) {
		t.Fatal("session issuance opened a mount socket")
		return nil, ErrWiFi
	})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Shutdown()
	handler := app.LocalSessionHandler("launch-key")
	for key, want := range map[string]int{"": 403, "wrong": 403, "launch-key": 200} {
		req := httptest.NewRequest("GET", "http://127.0.0.1:8765/api/v1/session", nil)
		req.Header.Set("X-Demo-Key", key)
		out := httptest.NewRecorder()
		handler.ServeHTTP(out, req)
		if out.Code != want {
			t.Fatal(out.Code, want)
		}
	}
}
