package server

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"astrocontroller/core/transport"
)

func postLocal(s *Server, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", "http://localhost:8765/api/v1/"+path, strings.NewReader(body))
	r.Header.Set("Origin", "http://localhost:8765")
	r.Header.Set("Authorization", "Bearer local")
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}

func confirmZero(gen uint64) string {
	return fmt.Sprintf(`{"generation":%d,"safeSetup":true,"exclusive":true,"powerReady":true,"confirmZeroOnly":true,"sentAt":%d,"trace":true}`, gen, time.Now().UnixMilli())
}

func zeroApp(t *testing.T, open transport.Open) *Server {
	t.Helper()
	app, err := NewZeroCheck("8765", filepath.Join(t.TempDir(), "zero.json"), open)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Shutdown)
	app.sessions["local"] = time.Time{}
	app.inspect.clients["local"] = &inspectionClient{Generation: 1}
	return app
}

func TestZeroRoutes(t *testing.T) {
	var opens atomic.Int32
	open := func(ctx context.Context) (net.Conn, error) { opens.Add(1); return nil, ErrWiFi }
	app := zeroApp(t, open)
	for _, path := range []string{"connect", "sample", "authorize", "tracking", "stop", "manual", "device", "raw", "simulate"} {
		if w := postLocal(app, path, confirmZero(1)); w.Code != 403 {
			t.Fatal(path, w.Code)
		}
	}
	for _, body := range []string{`{"generation":1}`, confirmZero(1), strings.Replace(confirmZero(2), "{", `{"rate":0,`, 1), strings.Replace(confirmZero(2), "{", `{"ip":"127.0.0.1",`, 1)} {
		if w := postLocal(app, "zero-check", body); w.Code < 400 {
			t.Fatal(w.Code)
		}
	}
	if opens.Load() != 0 {
		t.Fatal("unauthorized connection")
	}
	if w := postLocal(app, "zero-check", confirmZero(2)); w.Code != 409 || opens.Load() != 1 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := postLocal(app, "zero-check", confirmZero(2)); w.Code != 409 || opens.Load() != 1 {
		t.Fatal("replay")
	}
	inspect, err := NewInspector("8765", filepath.Join(t.TempDir(), "inspect.json"), open)
	if err != nil {
		t.Fatal(err)
	}
	defer inspect.Shutdown()
	inspect.sessions["local"] = time.Time{}
	inspect.inspect.clients["local"] = &inspectionClient{Generation: 1}
	if w := postLocal(inspect, "zero-check", confirmZero(1)); w.Code != 403 || opens.Load() != 1 {
		t.Fatal("Inspect allowed a write")
	}
}

// Golden replies are from the submitted Inspect log and PCAPdroid packets
// 44/46 and 47/49. All socket I/O here is confined to an in-memory pipe.
func TestZeroFrames(t *testing.T) {
	for _, mode := range []string{"ok", "version", "wrong_axis", "echo_only", "corrupt", "wrong_data", "no_echo", "lost_dec", "bad_then_good", "dirty_version"} {
		t.Run(mode, func(t *testing.T) {
			c, peer := net.Pipe()
			defer peer.Close()
			app := zeroApp(t, func(context.Context) (net.Conn, error) { return c, nil })
			done := make(chan *httptest.ResponseRecorder, 1)
			go func() { done <- postLocal(app, "zero-check", confirmZero(1)) }()
			peer.SetDeadline(time.Now().Add(3 * time.Second))
			for i, q := range []struct{ tx, rx string }{
				{"3b032010fecf", "3b051020fe0507c1"},
				{"3b032011fece", "3b051120fe0507c0"},
				{"3b0420102400a8", "3b0410202401a7"},
				{"3b0420112400a7", "3b0411202401a6"},
			} {
				raw := make([]byte, len(q.tx)/2)
				if _, err := io.ReadFull(peer, raw); err != nil || hex.EncodeToString(raw) != q.tx {
					t.Fatalf("step %d sent %x %v", i, raw, err)
				}
				frame := q.tx + q.rx
				abort := false
				if i == 0 && mode == "dirty_version" {
					frame = q.tx + "3b051020fe0507c2" + q.rx
					abort = true
				}
				if i == 1 && mode == "version" {
					frame = q.tx + "3b051120fe0508bf"
					abort = true
				}
				if i == 2 {
					switch mode {
					case "wrong_axis":
						frame = q.tx + "3b0411202401a6"
						abort = true
					case "echo_only":
						frame = q.tx
						abort = true
					case "bad_then_good":
						frame = q.tx + "3b0410202401a8" + q.rx
						abort = true
					case "corrupt":
						frame = q.tx + "3b0410202401a8"
						abort = true
					case "wrong_data":
						frame = q.tx + "3b0410202400a8"
						abort = true
					case "no_echo":
						frame = q.rx
						abort = true
					}
				}
				if i == 3 && mode == "lost_dec" {
					frame = q.tx
					abort = true
				}
				packet, err := hex.DecodeString(frame)
				if err != nil {
					t.Fatal(err)
				}
				if _, err = peer.Write(packet[:3]); err != nil {
					t.Fatal(err)
				}
				if _, err = peer.Write(packet[3:]); err != nil {
					t.Fatal(err)
				}
				if abort {
					if mode == "corrupt" || mode == "echo_only" || mode == "lost_dec" {
						peer.Close()
					}
					break
				}
			}
			if n, err := peer.Read(make([]byte, 1)); n != 0 || err == nil {
				t.Fatal("extra write")
			}
			w := <-done
			var result struct {
				Motion string
				Report *zeroReport
			}
			if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Report == nil {
				t.Fatal(w.Code, w.Body.String())
			}
			r := result.Report
			if result.Motion != "UNKNOWN" || r.Motion != "UNKNOWN" || r.RA.Ack != (mode == "ok" || mode == "lost_dec") || r.DEC.Ack != (mode == "ok") {
				t.Fatal(r)
			}
			if r.Timing.RA.VersionMS == nil || (r.Timing.RA.ManualZeroMS != nil) != (mode != "version" && mode != "dirty_version") ||
				(r.Timing.DEC.ManualZeroMS != nil) != r.RA.Ack || mode == "lost_dec" && r.Timing.DEC.Error != "connection_lost" || mode == "corrupt" && r.Timing.RA.Error != "invalid_reply" {
				t.Fatal("unexpected timing", mode, r.Timing)
			}
			if mode == "ok" && len(r.Trace) != 12 {
				t.Fatal("missing trace")
			}
			if mode == "version" && (len(r.Trace) != 6 || r.DEC.Status != "mismatch") {
				t.Fatal("firmware check")
			}
			if mode == "lost_dec" && r.DEC.Status != "unconfirmed" {
				t.Fatal(r)
			}
		})
	}
}

func TestCancelZeroDuringPreflight(t *testing.T) {
	c, peer := net.Pipe()
	defer peer.Close()
	app := zeroApp(t, func(context.Context) (net.Conn, error) { return c, nil })
	peer.SetDeadline(time.Now().Add(3 * time.Second))
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() { done <- postLocal(app, "zero-check", confirmZero(1)) }()
	raw := make([]byte, 6)
	if _, err := io.ReadFull(peer, raw); err != nil || hex.EncodeToString(raw) != "3b032010fecf" {
		t.Fatal("preflight", err)
	}
	if w := postLocal(app, "zero-check", confirmZero(2)); w.Code != 409 {
		t.Fatal("parallel request", w.Code)
	}
	if w := postLocal(app, "disconnect", "{}"); w.Code != 200 {
		t.Fatal("cancel", w.Code)
	}
	if n, err := peer.Read(raw); n != 0 || err != io.EOF {
		t.Fatal("preflight continued", n, err)
	}
	if w := <-done; w.Code != 409 || strings.Contains(w.Body.String(), "report") {
		t.Fatal(w.Code, w.Body.String())
	}
}
