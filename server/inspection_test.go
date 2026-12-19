package server

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func TestReadOnlyBoundary(t *testing.T) {
	dir := t.TempDir()
	demoPath := filepath.Join(dir, "demo", "preferences.json")
	if err := save(demoPath, Preferences{Schema: 1, Language: "en", Theme: "day", CalibrationPPM: 1234}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "real", "devices.json")
	ts := httptest.NewUnstartedServer(nil)
	_, port, _ := net.SplitHostPort(ts.Listener.Addr().String())
	app, err := NewReadOnly(port, path)
	if err != nil {
		t.Fatal(err)
	}
	ts.Config.Handler = app
	ts.Start()
	defer ts.Close()
	defer app.Shutdown()
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	token := ""
	call := func(path, body string, want int) string {
		t.Helper()
		method := "GET"
		if body != "" {
			method = "POST"
		}
		req, err := http.NewRequestWithContext(ctx, method, ts.URL+"/api/v1/"+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Origin", ts.URL)
		res, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != want {
			t.Fatal(path, res.StatusCode, string(b), err)
		}
		return string(b)
	}
	call("status", "", 401)
	auth := map[string]string{}
	if err = json.Unmarshal([]byte(call("session", "", 200)), &auth); err != nil {
		t.Fatal(err)
	}
	token = auth["token"]
	u, _ := url.Parse(ts.URL)
	ws, _, err := websocket.Dial(ctx, "ws://"+u.Host+"/api/v1/ws", &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {ts.URL}}})
	if err != nil {
		t.Fatal(err)
	}
	defer ws.CloseNow()
	if err = wsjson.Write(ctx, ws, auth); err != nil {
		t.Fatal(err)
	}
	var msg struct {
		State struct {
			ReadOnly bool
			Motion   string
		}
		Error string
	}
	if err = wsjson.Read(ctx, ws, &msg); err != nil || !msg.State.ReadOnly || msg.State.Motion != "UNKNOWN" {
		t.Fatal(err, msg)
	}
	if !strings.Contains(call("capabilities", "", 200), "BLOCKED_ON_HARDWARE") {
		t.Fatal("unguarded")
	}
	call("connect", "{}", 409)
	for _, p := range []string{"manual", "tracking", "release", "stop", "interrupt", "authorize", "simulate", "calibration", "profile", "manual-policy", "raw"} {
		call(p, "{}", 403)
		if err = wsjson.Write(ctx, ws, map[string]string{"action": p}); err != nil {
			t.Fatal(err)
		}
		msg.Error = ""
		if err = wsjson.Read(ctx, ws, &msg); err != nil || msg.Error != "read_only" {
			t.Fatal(err, p, msg)
		}
	}
	call("device", `{"name":"A","model":"cg5","adapter":"synscan","ip":"","port":2000}`, 400)
	call("device", `{"name":"A","model":"cg5","adapter":"skyportal","ip":"","port":2000,"calibrationPPM":3}`, 400)
	call("device", `{"name":"A","model":"cg5","adapter":"skyportal","ip":"192.0.2.1","port":2000}`, 200)
	call("device", `{"name":"B","model":"cg5","adapter":"skyportal","ip":"192.0.2.2","port":2100}`, 200)
	call("device", `{"name":"A","model":"heq5","adapter":"synscan","ip":"","port":11880}`, 200)
	call("device", `{"name":"A","model":"cg5","adapter":"skyportal","ip":"","port":2200}`, 200)
	reopened, err := NewReadOnly(port, path)
	if err != nil {
		t.Fatal(err)
	}
	f := reopened.inspect.file
	if len(f.Devices) != 3 || f.Devices[0].Port != 2200 || f.Devices[1].Port != 2100 || f.Devices[2].Port != 11880 || f.Language != "zh" {
		t.Fatal(f)
	}
	if prefs, err := load(demoPath); err != nil || prefs.CalibrationPPM != 1234 {
		t.Fatal(prefs, err)
	}
	call("sample", `{"model":"cg5","adapter":"synscan","generation":1}`, 400)
	call("sample", `{"model":"cg5","adapter":"skyportal","generation":1,"ip":"192.0.2.1"}`, 400)
	first := call("sample", `{"model":"cg5","adapter":"skyportal","generation":1}`, 200)
	if strings.Contains(first, "trace") || strings.Contains(first, "192.0.2") || !strings.Contains(first, `"degrees":90`) {
		t.Fatal(first)
	}
	call("sample", `{"model":"cg5","adapter":"skyportal","generation":1}`, 409)
	call("disconnect", "{}", 200)
	if !strings.Contains(call("status", "", 200), `"report":null`) {
		t.Fatal("report survived disconnect")
	}
	if err := os.WriteFile(path, []byte(`{"schemaVersion":9}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewReadOnly(port, path); err == nil {
		t.Fatal("accepted unknown schema")
	}
}

func TestCancelledSampleDoesNotReplaceNextResult(t *testing.T) {
	app, err := NewReadOnly("8765", filepath.Join(t.TempDir(), "real", "devices.json"))
	if err != nil {
		t.Fatal(err)
	}
	app.sessions["local"] = time.Time{}
	app.inspect.clients["local"] = &inspectionClient{Generation: 1}
	defer app.Shutdown()
	post := func(path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "http://localhost:8765/api/v1/"+path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer local")
		req.Header.Set("Origin", "http://localhost:8765")
		w := httptest.NewRecorder()
		app.ServeHTTP(w, req)
		return w
	}
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		done <- post("sample", `{"model":"cg5","adapter":"skyportal","scenario":"dec_timeout","generation":1}`)
	}()
	deadline := time.Now().Add(time.Second)
	for {
		app.inspect.mu.Lock()
		busy := app.inspect.clients["local"].Busy
		app.inspect.mu.Unlock()
		if busy {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("scan did not start")
		}
		time.Sleep(time.Millisecond)
	}
	if w := post("disconnect", "{}"); w.Code != 200 {
		t.Fatal(w.Code)
	}
	if w := post("sample", `{"model":"heq5","adapter":"synscan","generation":3}`); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := <-done; w.Code != 409 || !strings.Contains(w.Body.String(), "stale") {
		t.Fatal(w.Code, w.Body.String())
	}
	result := app.inspect.clients["local"].Report
	if result == nil || result.Model != "heq5" || result.RA.Error != "" || result.DEC.Error != "" {
		t.Fatal(result)
	}
}
