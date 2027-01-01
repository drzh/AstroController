package server

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"net/netip"
	"os"
	"strings"
	"sync"
	"time"
	"unicode"

	"astrocontroller/core/mount"
	"astrocontroller/core/safety"
	"astrocontroller/core/tracking"
	"astrocontroller/core/transport"
	"astrocontroller/drivers"
	"astrocontroller/web"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type instrument struct {
	Name    string `json:"name"`
	Model   string `json:"model"`
	Adapter string `json:"adapter"`
	IP      string `json:"ip"`
	Port    int    `json:"port"`
}

func (d instrument) valid() bool {
	_, ok := drivers.Lookup(d.Model, d.Adapter)
	if !ok || d.Name == "" || len([]rune(d.Name)) > 32 || strings.TrimSpace(d.Name) != d.Name || strings.IndexFunc(d.Name, unicode.IsControl) >= 0 {
		return false
	}
	// Addresses are inert profile metadata. Empty IP is permitted for samples.
	if d.IP != "" {
		ip, err := netip.ParseAddr(d.IP)
		if err != nil || !ip.Is4() || ip.IsUnspecified() || ip.IsMulticast() {
			return false
		}
	}
	return d.Port > 0 && d.Port <= 65535
}
func (d instrument) same(other instrument) bool {
	return d.Name == other.Name && d.Model == other.Model && d.Adapter == other.Adapter
}

// labPreferences cannot arm a mount. Only the offline model reads them.
type labPreferences struct {
	Mode       string  `json:"mode"`
	South      bool    `json:"south"`
	Multiplier float64 `json:"multiplier"`
	Seconds    int     `json:"seconds"`
}

func (p labPreferences) valid() bool {
	switch p.Seconds {
	case 0, 30, 60, 120, 300, 600, 900, 1800, 3600:
	default:
		return false
	}
	if p.Mode == "off" || p.Multiplier < 0.1 || p.Multiplier > 2 {
		return false
	}
	_, err := tracking.Rate(p.Mode, p.Multiplier, p.South)
	return err == nil
}

type deviceFile struct {
	Lab          *labPreferences `json:"lab,omitempty"`
	KeepScreenOn bool            `json:"keepScreenOn"`
	Schema       int             `json:"schemaVersion"`
	Language     string          `json:"language"`
	Theme        string          `json:"theme"`
	Devices      []instrument    `json:"devices"`
}

func (f deviceFile) valid() bool {
	if (f.Lab != nil && !f.Lab.valid()) || f.Schema != 1 || len(f.Devices) > 32 || (f.Language != "zh" && f.Language != "en") || (f.Theme != "night" && f.Theme != "day") {
		return false
	}
	for i, d := range f.Devices {
		if !d.valid() {
			return false
		}
		for _, prior := range f.Devices[:i] {
			if prior.same(d) {
				return false
			}
		}
	}
	return true
}

// Inspect has no controller or motor. Only the Android Inspect host supplies
// a fixed SkyPortal connector. Profile addresses never enter the connector.
type inspection struct {
	jog           *safety.Supervisor
	reports       *reportStore
	jogSimulation bool
	desktopJog    bool
	check         safety.ZeroCheck
	open          transport.Open
	scanning      bool
	mu            sync.Mutex
	file          deviceFile
	clients       map[string]*inspectionClient
}

type inspectionClient struct {
	Zero       *zeroReport
	Generation uint64      `json:"generation"`
	Busy       bool        `json:"busy"`
	Report     *scanReport `json:"report,omitempty"`
	cancel     context.CancelFunc
}

type scanReport struct {
	AppVersion      string              `json:"appVersion,omitempty"`
	Motion          string              `json:"motion,omitempty"`
	Comparison      *positionComparison `json:"comparison,omitempty"`
	ComparisonIssue string              `json:"comparisonIssue,omitempty"`
	Trace           drivers.Trace       `json:"trace,omitempty"`
	Model           string              `json:"model"`
	Adapter         string              `json:"adapter"`
	Driver          string              `json:"driver"`
	Source          string              `json:"source"`
	Scenario        string              `json:"scenario"`
	RA              drivers.AxisResult  `json:"ra"`
	DEC             drivers.AxisResult  `json:"dec"`
}

func NewReadOnly(port, path string) (*Server, error) {
	return NewInspector(port, path, nil)
}

// NewInspector accepts an optional platform capability for a fixed endpoint.
func NewInspector(port, path string, open transport.Open) (*Server, error) {
	return newInspection(port, path, open, nil)
}

func newInspection(port, path string, open transport.Open, check safety.ZeroCheck) (*Server, error) {
	cfg := deviceFile{Schema: 1, Theme: "night", Language: "zh", Devices: []instrument{}}
	b, err := os.ReadFile(path)
	if err == nil {
		var stored deviceFile
		if json.Unmarshal(b, &stored) != nil || !stored.valid() {
			return nil, errors.New("invalid read-only profiles")
		}
		cfg = stored
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	var assets fs.FS
	if check == nil {
		assets, err = fs.Sub(web.Inspect, "inspect")
	} else {
		assets, err = fs.Sub(web.StopCheck, "stopcheck")
	}
	if err != nil {
		return nil, err
	}
	files, err := web.Handler(assets, Version)
	if err != nil {
		return nil, err
	}
	return &Server{port: port, path: path, sessions: map[string]time.Time{}, files: files,
		inspect: &inspection{check: check, open: open, file: cfg, clients: make(map[string]*inspectionClient)}}, nil
}
func (c *inspectionClient) clear() {
	if c.cancel != nil {
		c.cancel()
	}
	*c = inspectionClient{Generation: c.Generation + 1}
}
func (x *inspection) remove(id string) {
	x.mu.Lock()
	defer x.mu.Unlock()
	if c := x.clients[id]; c != nil {
		c.clear()
		delete(x.clients, id)
	}
}
func (x *inspection) status(c *inspectionClient) map[string]any {
	source := "offline"
	if c.Report != nil {
		source = c.Report.Source
	}
	if x.check != nil {
		return map[string]any{"motion": "UNKNOWN", "connection": "DISCONNECTED", "readOnly": false, "zeroCheck": true, "generation": c.Generation, "busy": c.Busy, "report": c.Zero}
	}
	return map[string]any{"motion": "UNKNOWN", "connection": "DISCONNECTED", "source": source, "hardware": x.open != nil, "readOnly": true, "generation": c.Generation, "busy": c.Busy, "report": c.Report}
}
func (x *inspection) socket(ctx context.Context, ws *websocket.Conn, id string) {
	x.mu.Lock()
	if x.jog != nil && len(x.clients) > 0 {
		x.mu.Unlock()
		return
	}
	c := &inspectionClient{Generation: 1}
	x.clients[id] = c
	if x.jog != nil {
		x.mu.Unlock()
		x.jogSocket(ctx, ws)
		return
	}
	initial := x.status(c)
	x.mu.Unlock()
	if wsjson.Write(ctx, ws, map[string]any{"state": initial}) != nil {
		return
	}
	for {
		if _, _, err := ws.Read(ctx); err != nil {
			return
		}
		// No application messages (including STOP) can dispatch to a driver.
		if wsjson.Write(ctx, ws, map[string]string{"error": "read_only"}) != nil {
			return
		}
	}
}

func (s *Server) inspectionAPI(w http.ResponseWriter, r *http.Request, id, path string) {
	x := s.inspect
	x.mu.Lock()
	if x.jog != nil && (path == "diagnostic-report" || path == "reports" || strings.HasPrefix(path, "reports/")) {
		authorized := x.clients[id] != nil
		x.mu.Unlock()
		if !authorized {
			fail(w, 401, "unauthorized")
			return
		}
		if path == "diagnostic-report" {
			x.diagnosticExport(w, r)
		} else {
			st := x.jog.JogStatus()
			active := st.Phase != "locked" && st.Phase != "done" && st.Phase != "fault"
			x.reports.serve(w, r, path, active)
		}
		return
	}
	defer x.mu.Unlock()
	c := x.clients[id]
	if c == nil {
		fail(w, 401, "unauthorized")
		return
	}
	if x.jog != nil && path != "config" {
		fail(w, 403, "jog_socket_only")
		return
	}
	if r.Method == "GET" {
		switch path {
		case "status":
			reply(w, 200, x.status(c))
		case "capabilities":
			if x.check != nil {
				reply(w, 200, map[string]any{"version": Version, "zeroCheck": true, "readOnly": false, "motion": false, "hardware": true})
				return
			}
			cap := map[string]any{"version": Version, "demo": false, "readOnly": true, "hardware": x.open != nil, "motion": false, "combinations": drivers.Catalog()}
			if x.open == nil {
				cap["reason"] = "BLOCKED_ON_HARDWARE"
			}
			reply(w, 200, cap)
		case "config":
			reply(w, 200, x.file)
		default:
			fail(w, 404, "unknown_route")
		}
		return
	}
	if r.Method != "POST" {
		fail(w, 405, "method")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if x.check != nil && path != "config" && path != "disconnect" {
		if path == "zero-check" {
			x.verifyZero(w, r, id, c)
		} else {
			fail(w, 403, "zero_only")
		}
		return
	}
	switch path {
	case "config", "device", "forget":
		next := x.file
		next.Devices = append([]instrument{}, x.file.Devices...)
		if path == "config" {
			var ui struct {
				Language string
				Lab      *labPreferences
				Theme    string
			}
			if !decode(r, &ui) {
				fail(w, 400, "invalid_body")
				return
			}
			if ui.Lab != nil {
				if x.jog == nil || !ui.Lab.valid() {
					fail(w, 400, "invalid_lab")
					return
				}
				next.Lab = ui.Lab
			}
			next.Language, next.Theme = ui.Language, ui.Theme
		} else {
			var d instrument
			if !decode(r, &d) || !d.valid() {
				fail(w, 400, "invalid_device")
				return
			}
			found := -1
			for i, old := range next.Devices {
				if old.same(d) {
					found = i
					break
				}
			}
			if path == "forget" {
				if found < 0 {
					fail(w, 404, "invalid_device")
					return
				}
				next.Devices = append(next.Devices[:found], next.Devices[found+1:]...)
			} else if found >= 0 {
				next.Devices[found] = d
			} else {
				next.Devices = append(next.Devices, d)
			}
		}
		if !next.valid() {
			fail(w, 400, "invalid_config")
			return
		}
		if save(s.path, next) != nil {
			fail(w, 500, "save_failed")
			return
		}
		x.file = next
		reply(w, 200, next)
	case "disconnect":
		c.clear()
		reply(w, 200, x.status(c))
	case "sample", "connect":
		live := path == "connect"
		if live && x.open == nil {
			fail(w, 409, "BLOCKED_ON_HARDWARE")
			return
		}
		var in struct {
			ComparePrevious          bool
			Confirm                  bool
			Model, Adapter, Scenario string
			Trace                    bool
			Generation               uint64
		}
		if !decode(r, &in) {
			fail(w, 400, "invalid_body")
			return
		}
		combo, ok := drivers.Lookup(in.Model, in.Adapter)
		if !ok {
			fail(w, 400, "invalid_device")
			return
		}
		if in.Confirm != live || in.ComparePrevious && !live || live && (combo.Model != "cg5" || combo.Adapter != "skyportal" || in.Scenario != "") {
			fail(w, 403, "read_only")
			return
		}
		if c.Busy || c.Generation != in.Generation || (live && x.scanning) {
			fail(w, 409, "stale")
			return
		}
		// The client can request comparison only with its own preceding
		// report. Neither reference counts nor timestamps come from the UI.
		var previous *scanReport
		if in.ComparePrevious {
			previous = c.Report
		}
		c.clear()
		gen := c.Generation
		if live {
			x.scanning = true
		}
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		c.Busy, c.cancel = true, cancel
		// Never hold the session mutex during I/O. A disconnect invalidates
		// this generation even if a driver returns just after cancellation.
		x.mu.Unlock()
		var report *scanReport
		var err error
		if live {
			report, err = readSkyPortal(ctx, combo, x.open, in.Trace)
		} else {
			report, err = sample(ctx, combo, in.Scenario, in.Trace)
		}
		cancel()
		x.mu.Lock()
		if live {
			x.scanning = false
		}
		if c.Generation != gen || x.clients[id] != c {
			fail(w, 409, "stale")
			return
		}
		c.Busy, c.cancel = false, nil
		if err != nil {
			switch {
			case errors.Is(err, ErrWiFi):
				fail(w, 409, "wifi_required")
			case live:
				fail(w, 502, "connect_failed")
			default:
				fail(w, 400, "sample_failed")
			}
			return
		}
		if in.ComparePrevious {
			report.compare(previous)
		}
		c.Report = report
		reply(w, 200, x.status(c))
	default:
		fail(w, 403, "read_only")
	}
}

var ErrWiFi = errors.New("SkyPortal Wi-Fi required")

func readSkyPortal(ctx context.Context, combo drivers.Combination, open transport.Open, detailed bool) (*scanReport, error) {
	conn, err := open(ctx)
	if err != nil {
		return nil, err
	}
	out := &scanReport{AppVersion: Version, Motion: "UNKNOWN", Model: combo.Model, Adapter: combo.Adapter, Driver: combo.Driver, Source: "skyportal", Scenario: "read_once"}
	var trace *drivers.Trace
	if detailed {
		trace = &out.Trace
	}
	out.RA, out.DEC = drivers.ReadSkyPortal(ctx, conn, trace)
	return out, ctx.Err()
}

func sample(ctx context.Context, combo drivers.Combination, scenario string, detailed bool) (*scanReport, error) {
	if scenario == "position_pair" && combo.Model == "cg5" && combo.Adapter == "skyportal" {
		return captureSample(combo)
	}
	var trace *drivers.Trace
	if detailed {
		trace = new(drivers.Trace)
	}
	reader, done, err := drivers.OpenSample(combo.Model, combo.Adapter, scenario, trace)
	if err != nil {
		return nil, err
	}
	defer done()
	out := &scanReport{Model: combo.Model, Adapter: combo.Adapter, Driver: combo.Driver, Source: "loopback", Scenario: scenario}
	out.RA = drivers.ReadAxis(ctx, reader, mount.RA)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	out.DEC = drivers.ReadAxis(ctx, reader, mount.DEC)
	if trace != nil {
		out.Trace = *trace
	}
	return out, ctx.Err()
}
