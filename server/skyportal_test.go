package server

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestManualInspectionOnly(t *testing.T) {
	var opens atomic.Int32
	connected := make(chan net.Conn, 1)
	app, err := NewInspector("8765", filepath.Join(t.TempDir(), "devices.json"), func(ctx context.Context) (net.Conn, error) {
		if opens.Add(1) > 1 {
			return nil, ErrWiFi
		}
		a, b := net.Pipe()
		connected <- b
		return a, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Shutdown()
	for _, id := range []string{"a", "b"} {
		app.sessions[id] = time.Time{}
		app.inspect.clients[id] = &inspectionClient{Generation: 1}
	}
	post := func(id, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "http://localhost:8765/api/v1/"+path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+id)
		req.Header.Set("Origin", "http://localhost:8765")
		w := httptest.NewRecorder()
		app.ServeHTTP(w, req)
		return w
	}
	const allowed = `{"model":"cg5","adapter":"skyportal","generation":1,"confirm":true}`
	for _, body := range []string{
		`{"model":"cg5","adapter":"skyportal","generation":1}`,
		`{"model":"heq5","adapter":"synscan","generation":1,"confirm":true}`,
		`{"model":"cg5","adapter":"skyportal","generation":1,"confirm":true,"scenario":"dec_timeout"}`,
		`{"model":"cg5","adapter":"skyportal","generation":1,"confirm":true,"ip":"192.0.2.12"}`,
		`{"model":"cg5","adapter":"skyportal","generation":1,"confirm":true,"raw":"invalid"}`,
		`{"model":"cg5","adapter":"skyportal","generation":0,"confirm":true}`,
	} {
		if w := post("a", "connect", body); w.Code < 400 {
			t.Fatal(body, w.Code)
		}
	}
	for _, path := range []string{"sample", "raw", "stop", "manual", "tracking", "authorize"} {
		if w := post("a", path, allowed); w.Code != 403 {
			t.Fatal(path, w.Code)
		}
	}
	if opens.Load() != 0 {
		t.Fatal("unconfirmed open")
	}
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() { done <- post("a", "connect", allowed) }()
	var peer net.Conn
	select {
	case peer = <-connected:
	case <-time.After(2 * time.Second):
		t.Fatal("connection missing")
	}
	defer peer.Close()
	if w := post("b", "connect", allowed); w.Code != 409 || opens.Load() != 1 {
		t.Fatal("overlapping scan")
	}
	if w := post("a", "disconnect", "{}"); w.Code != 200 {
		t.Fatal(w.Code)
	}
	if w := <-done; w.Code != 409 || app.inspect.clients["a"].Report != nil {
		t.Fatal("stale response")
	}
	if w := post("a", "connect", allowed); w.Code != 409 || opens.Load() != 1 {
		t.Fatal("replayed request")
	}
	if w := post("b", "connect", allowed); w.Code != 409 || !strings.Contains(w.Body.String(), "wifi_required") || opens.Load() != 2 {
		t.Fatal(w.Body.String())
	}
}

func TestManualReadReport(t *testing.T) {
	for _, detailed := range []bool{false, true} {
		client, peer := net.Pipe()
		defer peer.Close()
		app, err := NewInspector("8765", filepath.Join(t.TempDir(), "devices.json"), func(context.Context) (net.Conn, error) { return client, nil })
		if err != nil {
			t.Fatal(err)
		}
		defer app.Shutdown()
		app.sessions["a"] = time.Time{}
		app.inspect.clients["a"] = &inspectionClient{Generation: 1}
		go func() {
			defer peer.Close()
			for _, reply := range []string{"3b051020fe0507c1", "3b0610200104821231", "3b06112001fff9ac24"} {
				data, _ := hex.DecodeString(reply)
				echo := make([]byte, 6)
				if _, err := io.ReadFull(peer, echo); err != nil {
					return
				}
				if _, err := peer.Write(append(echo, data...)); err != nil {
					return
				}
			}
			// Simulate disconnect before the DEC firmware reply.
			io.ReadFull(peer, make([]byte, 6))
		}()
		body := `{"model":"cg5","adapter":"skyportal","generation":1,"confirm":true`
		if detailed {
			body += `,"trace":true`
		}
		req := httptest.NewRequest("POST", "http://localhost:8765/api/v1/connect", strings.NewReader(body+"}"))
		req.Header.Set("Authorization", "Bearer a")
		req.Header.Set("Origin", "http://localhost:8765")
		w := httptest.NewRecorder()
		app.ServeHTTP(w, req)
		var state struct {
			Motion, Connection, Source string
			Generation                 int
			Busy                       bool
			Report                     *scanReport
		}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &state) != nil || state.Report == nil {
			t.Fatal(w.Body.String())
		}
		r := state.Report
		if state.Source != "skyportal" || state.Motion != "UNKNOWN" || state.Connection != "DISCONNECTED" || state.Busy || state.Generation != 2 ||
			r.Source != "skyportal" || r.RA.Version != "5.07" || r.RA.Degrees == nil || r.DEC.Degrees == nil || r.DEC.Version != "" || r.DEC.VersionError == "" || (len(r.Trace) > 0) != detailed {
			t.Fatal(w.Body.String())
		}
	}
}
