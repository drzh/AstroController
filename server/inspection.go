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
	"astrocontroller/drivers"
	"astrocontroller/web"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

const version = "0.5.0"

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

type deviceFile struct {
	Schema   int          `json:"schemaVersion"`
	Language string       `json:"language"`
	Theme    string       `json:"theme"`
	Devices  []instrument `json:"devices"`
}

func (f deviceFile) valid() bool {
	if f.Schema != 1 || len(f.Devices) > 32 || (f.Language != "zh" && f.Language != "en") || (f.Theme != "night" && f.Theme != "day") {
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

// A read-only server has no controller, motor, or physical dialer. The address
// in a saved profile is deliberately absent from the scan request and log.
type inspection struct {
	mu      sync.Mutex
	file    deviceFile
	clients map[string]*inspectionClient
}

type inspectionClient struct {
	Generation uint64      `json:"generation"`
	Busy       bool        `json:"busy"`
	Report     *scanReport `json:"report,omitempty"`
	cancel     context.CancelFunc
}

type scanReport struct {
	Trace    drivers.Trace      `json:"trace,omitempty"`
	Model    string             `json:"model"`
	Adapter  string             `json:"adapter"`
	Driver   string             `json:"driver"`
	Source   string             `json:"source"`
	Scenario string             `json:"scenario"`
	RA       drivers.AxisResult `json:"ra"`
	DEC      drivers.AxisResult `json:"dec"`
}

func NewReadOnly(port, path string) (*Server, error) {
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
	assets, err := fs.Sub(web.Inspect, "inspect")
	if err != nil {
		return nil, err
	}
	return &Server{port: port, path: path, sessions: map[string]time.Time{}, files: http.FileServerFS(assets),
		inspect: &inspection{file: cfg, clients: make(map[string]*inspectionClient)}}, nil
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
	return map[string]any{"motion": "UNKNOWN", "connection": "DISCONNECTED", "source": "offline", "hardware": false, "readOnly": true, "generation": c.Generation, "busy": c.Busy, "report": c.Report}
}
func (x *inspection) socket(ctx context.Context, ws *websocket.Conn, id string) {
	x.mu.Lock()
	c := &inspectionClient{Generation: 1}
	x.clients[id] = c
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
	defer x.mu.Unlock()
	c := x.clients[id]
	if c == nil {
		fail(w, 401, "unauthorized")
		return
	}
	if r.Method == "GET" {
		switch path {
		case "status":
			reply(w, 200, x.status(c))
		case "capabilities":
			reply(w, 200, map[string]any{"version": version, "demo": false, "readOnly": true, "hardware": false, "motion": false, "reason": "BLOCKED_ON_HARDWARE", "combinations": drivers.Catalog()})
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
	switch path {
	case "connect":
		fail(w, 409, "BLOCKED_ON_HARDWARE")
	case "config", "device", "forget":
		next := x.file
		next.Devices = append([]instrument{}, x.file.Devices...)
		if path == "config" {
			var ui struct {
				Language string
				Theme    string
			}
			if !decode(r, &ui) {
				fail(w, 400, "invalid_body")
				return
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
	case "sample":
		var in struct {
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
		if c.Busy || c.Generation != in.Generation {
			fail(w, 409, "stale")
			return
		}
		c.clear()
		gen := c.Generation
		ctx, cancel := context.WithCancel(r.Context())
		c.Busy, c.cancel = true, cancel
		// Never hold the session mutex during I/O. A disconnect invalidates
		// this generation even if a driver returns just after cancellation.
		x.mu.Unlock()
		report, err := sample(ctx, combo, in.Scenario, in.Trace)
		cancel()
		x.mu.Lock()
		if c.Generation != gen || x.clients[id] != c {
			fail(w, 409, "stale")
			return
		}
		c.Busy, c.cancel = false, nil
		if err != nil {
			fail(w, 400, "sample_failed")
			return
		}
		c.Report = report
		reply(w, 200, x.status(c))
	default:
		fail(w, 403, "read_only")
	}
}

func sample(ctx context.Context, combo drivers.Combination, scenario string, detailed bool) (*scanReport, error) {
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
