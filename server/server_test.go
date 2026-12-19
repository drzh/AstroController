package server

import (
	"astrocontroller/core/safety"
	"astrocontroller/simulator"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func TestAPI(t *testing.T) {
	sup := safety.New(&simulator.Motor{Firmware: [2]string{"5.07", "5.07"}}, time.Now)
	ts := httptest.NewUnstartedServer(nil)
	_, port, _ := net.SplitHostPort(ts.Listener.Addr().String())
	s, err := New(port, filepath.Join(t.TempDir(), "demo", "prefs.json"), sup)
	if err != nil {
		t.Fatal(err)
	}
	ts.Config.Handler = s
	ts.Start()
	defer ts.Close()
	var token string
	request := func(method, path, body, origin string, want int) string {
		t.Helper()
		r := httptest.NewRequest(method, ts.URL+"/api/v1/"+path, strings.NewReader(body))
		r.Header.Set("Origin", origin)
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != want || w.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Fatalf("%s %d %s", path, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	request("POST", "stop", "", "", 403)
	request("POST", "stop", "", ts.URL, 401)
	request("GET", "ws", "", "https://other.example", 403)
	request("GET", "session", "", "https://other.example", 403)
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest("GET", "http://invalid.example/api/v1/session", nil))
	if w.Code != 403 {
		t.Fatal("invalid host accepted")
	}
	var auth map[string]string
	if json.Unmarshal([]byte(request("GET", "session", "", "", 200)), &auth) != nil {
		t.Fatal("session")
	}
	token = auth["token"]
	request("GET", "status", "", "", 401)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, "ws"+ts.URL[4:]+"/api/v1/ws", &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {ts.URL}}})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	if err = wsjson.Write(ctx, conn, auth); err != nil {
		t.Fatal(err)
	}
	var msg update
	if err = wsjson.Read(ctx, conn, &msg); err != nil || msg.State.Motion != "OFF" {
		t.Fatal(err, msg)
	}
	if s.activate(token) {
		t.Fatal("token replay")
	}
	request("POST", "connect", "{}", "https://other.example", 403)
	request("POST", "connect", `{"address":"forbidden"}`, ts.URL, 400)
	request("POST", "raw", "{}", ts.URL, 404)
	if caps := request("GET", "capabilities", "", "", 200); !strings.Contains(caps, `"hardware":false`) {
		t.Fatal(caps)
	}
	request("POST", "config", `{"schemaVersion":2}`, ts.URL, 400)
	request("POST", "config", `{"schemaVersion":1,"language":"en","theme":"day"}`, ts.URL, 200)
	if p, err := load(s.path); err != nil || p.Language != "en" || p.Theme != "day" {
		t.Fatal(p, err)
	}
	request("GET", "config", "", "", 200)
	for i, action := range []string{"connect", "authorize", "tracking"} {
		body := fmt.Sprintf(`{"generation":%d,"sentAt":%d,"seq":%d,"mode":"sidereal"}`, sup.Status(token).Generation, time.Now().UnixMilli(), i+1)
		request("POST", action, body, ts.URL, 200)
		request("POST", action, body, ts.URL, 409)
	}
	request("POST", "stop", "", ts.URL, 200)
	generation := sup.Status(token).Generation
	command := safety.Intent{Generation: generation, Seq: 4, Action: "manual", Direction: "dec+", Speed: 2, SentAt: time.Now().UnixMilli()}
	for range 2 {
		if err = wsjson.Write(ctx, conn, command); err != nil {
			t.Fatal(err)
		}
	}
	for msg.Error == "" {
		if err = wsjson.Read(ctx, conn, &msg); err != nil {
			t.Fatal(err)
		}
	}
	if msg.Error != "stale" || msg.State.Motion != "MANUAL" {
		t.Fatal(msg)
	}
	conn.CloseNow()
	for sup.Status(token).Connection != "DISCONNECTED" {
		select {
		case <-ctx.Done():
			t.Fatal("stuck session")
		case <-time.After(time.Millisecond):
		}
	}
	request("GET", "status", "", "", 401)
}

func TestTrackingSettingsSurviveRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preferences.json")
	// v0.2 files lack the new field and must start enabled.
	if err := os.WriteFile(path, []byte(`{"schemaVersion":1,"language":"en","theme":"day"}`), 0600); err != nil {
		t.Fatal(err)
	}
	open := func() *Server {
		sup := safety.New(&simulator.Motor{}, time.Now)
		s, err := New("8765", path, sup)
		if err != nil {
			t.Fatal(err)
		}
		s.sessions["user"] = time.Time{}
		return s
	}
	s := open()
	if !s.sup.Status("user").ManualDuringTracking || s.sup.Status("user").CalibrationPPM != 0 {
		t.Fatal("old preferences did not default to enabled")
	}
	post := func(path, body string) {
		req := httptest.NewRequest("POST", "http://localhost:8765/api/v1/"+path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer user")
		req.Header.Set("Origin", "http://localhost:8765")
		w := httptest.NewRecorder()
		s.ServeHTTP(w, req)
		if w.Code != 200 {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
	}
	post("manual-policy", fmt.Sprintf(`{"enabled":false,"seq":1,"generation":1,"sentAt":%d}`, time.Now().UnixMilli()))
	post("calibration", fmt.Sprintf(`{"calibrationPPM":-2345,"seq":2,"generation":2,"sentAt":%d}`, time.Now().UnixMilli()))
	post("config", `{"schemaVersion":1,"language":"zh","theme":"night","calibrationPPM":42}`)
	if status := open().sup.Status("user"); status.CalibrationPPM != -2345 || status.Motion != "OFF" || status.Connection != "DISCONNECTED" {
		t.Fatal(status)
	}
	if open().sup.Status("user").ManualDuringTracking {
		t.Fatal("language change lost policy")
	}
}
