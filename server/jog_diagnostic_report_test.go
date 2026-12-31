package server

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"astrocontroller/core/mount"
	"astrocontroller/core/protocol"
	"astrocontroller/core/safety"
	"bufio"
)

func TestDiagnosticReportRequiresFinishedAuthenticatedRound(t *testing.T) {
	open := func(ctx context.Context) (net.Conn, error) {
		client, server := net.Pipe()
		go func() {
			defer server.Close()
			r := bufio.NewReader(server)
			f, err := protocol.ReadStrict(r)
			if err != nil {
				return
			}
			if f.Command != protocol.Position || len(f.Data) != 0 {
				t.Error(f)
				return
			}
			req, _ := f.Encode()
			reply, _ := (protocol.Frame{From: f.To, To: f.From, Command: f.Command, Data: []byte{0, 0, 1}}).Encode()
			server.Write(append(req, reply...))
			_, _ = r.Peek(1)
		}()
		return client, nil
	}
	app, err := NewSimulatedJog("8765", filepath.Join(t.TempDir(), "prefs.json"), open)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Shutdown()
	now := time.Now().UnixMilli()
	const key = "local-diagnostic"
	app.sessions[key] = time.Time{}
	app.inspect.clients[key] = &inspectionClient{}
	j := app.inspect.jog
	if err := j.JogInput(safety.JogInput{Action: "diagnose", Generation: 1, Seq: 1, SentAt: now, Stationary: true, TrackingOff: true, Exclusive: true, DiagnosticOptions: safety.DiagnosticOptions{Rounds: 100, Interval: 1000, Axes: "RA"}}); err != nil {
		t.Fatal(err)
	}
	at := j.JogStatus().ArmedAt
	get := func(token, format string, stamp int64) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", "http://127.0.0.1:8765/api/v1/diagnostic-report", nil)
		query := req.URL.Query()
		query.Set("format", format)
		query.Set("armedAt", strconv.FormatInt(stamp, 10))
		req.URL.RawQuery = query.Encode()
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		out := httptest.NewRecorder()
		app.ServeHTTP(out, req)
		return out
	}
	if code := get(key, "json", at).Code; code != http.StatusNotFound {
		t.Fatal(code)
	}
	j.DisconnectJog()
	if code := get("", "json", at).Code; code != http.StatusUnauthorized {
		t.Fatal(code)
	}
	if code := get(key, "json", at+1).Code; code != http.StatusNotFound {
		t.Fatal(code)
	}
	out := get(key, "json", at)
	var exported diagnosticReport
	if err := json.Unmarshal(out.Body.Bytes(), &exported); err != nil || out.Code != 200 || exported.Schema != 3 || exported.Source != "simulation" || exported.ArmedAt != at {
		t.Fatal(err, out.Code, out.Body.String())
	}
	out = get(key, "csv", at)
	if !strings.HasPrefix(out.Body.String(), "recordType,schemaVersion") || out.Code != 200 {
		t.Fatal(out.Code, out.Body.String())
	}
}

func TestLongDiagnosticCSV(t *testing.T) {
	report := diagnosticReport{Diagnostics: &safety.Diagnostics{Schema: 3, Rows: make([]safety.DiagnosticRead, 6000)}, Source: "simulation"}
	for i := range report.Rows {
		report.Rows[i] = safety.DiagnosticRead{Kind: "query", LogicalQuery: i + 1, ConnectionGeneration: 1,
			ProbeRow: mount.ProbeRow{Status: "ok", Error: "comma, quotes \" and newline\n"}}
	}
	var b strings.Builder
	if err := writeDiagnosticCSV(&b, report); err != nil {
		t.Fatal(err)
	}
	c := csv.NewReader(strings.NewReader(b.String()))
	columns, err := c.Read()
	if err != nil {
		t.Fatal(err)
	}
	if row, err := c.Read(); err != nil || row[0] != "summary" {
		t.Fatal(row, err)
	}
	count := 0
	for {
		row, err := c.Read()
		if err == io.EOF {
			break
		}
		if err != nil || len(row) != len(columns) || row[24] != report.Rows[0].Error {
			t.Fatal(err, row)
		}
		count++
	}
	if count != 6000 {
		t.Fatal(count)
	}
}
