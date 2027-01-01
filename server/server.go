package server

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"astrocontroller/core/safety"
	"astrocontroller/web"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

const Version = "0.8.0"

type Server struct {
	sup        *safety.Supervisor
	inspect    *inspection
	port, path string
	configMu   sync.Mutex
	prefs      Preferences
	mu         sync.Mutex
	// Zero expiry denotes an authenticated, live WebSocket.
	sessions      map[string]time.Time
	closed        bool
	files         http.Handler
	screenChanged func(bool)
}

func New(port, path string, sup *safety.Supervisor) (*Server, error) {
	p, err := load(path)
	if err != nil {
		return nil, err
	}
	if sup != nil {
		sup.SetInitialPolicy(p.ManualDuringTracking, p.CalibrationPPM)
	}
	files, err := web.Handler(web.Files, Version)
	if err != nil {
		return nil, err
	}
	return &Server{sup: sup, port: port, path: path, prefs: p, sessions: map[string]time.Time{}, files: files}, nil
}

func reply(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(data)
}
func fail(w http.ResponseWriter, code int, reason string) {
	reply(w, code, map[string]string{"error": reason})
}

func (s *Server) issue(w http.ResponseWriter) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, v := range s.sessions {
		if !v.IsZero() && time.Now().After(v) {
			delete(s.sessions, k)
		}
	}
	if len(s.sessions) >= 64 {
		fail(w, 429, "session_limit")
		return
	}
	token := rand.Text()
	s.sessions[token] = time.Now().Add(30 * time.Second)
	reply(w, 200, map[string]string{"token": token})
}

func (s *Server) activate(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || !s.sessions[id].After(time.Now()) {
		return false
	}
	s.sessions[id] = time.Time{}
	return true
}
func (s *Server) active(id string) bool {
	expiry, ok := s.sessions[id]
	return ok && expiry.IsZero()
}

func (s *Server) run(id string, in safety.Intent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.active(id) {
		return errors.New("unauthorized")
	}
	return s.sup.Apply(id, in)
}
func (s *Server) revoke(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, id)
	if s.inspect != nil {
		s.inspect.remove(id)
	} else {
		s.sup.Close(id)
	}
}

func decode(r *http.Request, dst any) bool {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	return d.Decode(dst) == nil && d.Decode(new(any)) == io.EOF
}

// LocalSessionHandler limits session issuance to a locally displayed key.
// The browser sends the key in a header after removing the URL fragment.
func (s *Server) LocalSessionHandler(key string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/session" && subtle.ConstantTimeCompare([]byte(key), []byte(r.Header.Get("X-Demo-Key"))) != 1 {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		s.ServeHTTP(w, r)
	})
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; object-src 'none'; form-action 'none'")
	w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
	if r.Host != "127.0.0.1:"+s.port && r.Host != "localhost:"+s.port {
		fail(w, 403, "host")
		return
	}
	origin := r.Header.Get("Origin")
	if (origin != "" || r.Method != "GET" || r.URL.Path == "/api/v1/ws") && origin != "http://"+r.Host {
		fail(w, 403, "origin")
		return
	}
	if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		fail(w, 403, "cross_site")
		return
	}
	if !strings.HasPrefix(r.URL.Path, "/api/v1/") {
		if r.Method != "GET" {
			fail(w, 405, "method")
			return
		}
		s.files.ServeHTTP(w, r)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/")
	if r.Method == "GET" {
		switch path {
		case "session":
			s.issue(w)
			return
		case "ws":
			s.socket(w, r)
			return
		}
	}
	id, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	s.mu.Lock()
	authorized := ok && s.active(id)
	s.mu.Unlock()
	if !authorized {
		fail(w, 401, "unauthorized")
		return
	}
	if path == "screen" && r.Method == "POST" {
		s.screenAPI(w, r)
		return
	}
	if s.inspect != nil {
		s.inspectionAPI(w, r, id, path)
		return
	}
	if path == "profile" && (r.Method == "GET" || r.Method == "POST") {
		s.profile(w, r)
		return
	}
	switch r.Method {
	case "GET":
		switch path {
		case "status":
			reply(w, 200, s.sup.Status(id))
			return
		case "capabilities":
			reply(w, 200, map[string]any{"version": Version, "demo": true, "hardware": false, "leaseMs": safety.Lease.Milliseconds(), "limitMs": safety.Limit.Milliseconds()})
			return
		case "config":
			s.configMu.Lock()
			p := s.prefs
			s.configMu.Unlock()
			reply(w, 200, p)
			return
		}
	case "POST":
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		switch path {
		case "config":
			var p Preferences
			if !decode(r, &p) || !p.valid() {
				fail(w, 400, "config")
				return
			}
			s.configMu.Lock()
			p.KeepScreenOn = s.prefs.KeepScreenOn
			p.ManualDuringTracking = s.prefs.ManualDuringTracking
			p.CalibrationPPM = s.prefs.CalibrationPPM
			err := save(s.path, p)
			if err == nil {
				s.prefs = p
			}
			s.configMu.Unlock()
			if err != nil {
				fail(w, 500, "save_failed")
				return
			}
			reply(w, 200, p)
			return
		case "manual-policy", "calibration":
			var in safety.Intent
			if !decode(r, &in) || (path == "manual-policy" && in.Enabled == nil) || (path == "calibration" && in.CalibrationPPM == nil) {
				fail(w, 400, "invalid_body")
				return
			}
			in.Action = path
			s.configMu.Lock()
			err := s.run(id, in)
			if err != nil {
				s.configMu.Unlock()
				fail(w, 409, err.Error())
				return
			}
			if path == "manual-policy" {
				s.prefs.ManualDuringTracking = *in.Enabled
			} else {
				s.prefs.CalibrationPPM = *in.CalibrationPPM
			}
			err = save(s.path, s.prefs)
			s.configMu.Unlock()
			if err != nil {
				fail(w, 500, "save_failed")
				return
			}
			reply(w, 200, s.sup.Status(id))
			return
		case "connect", "authorize", "disconnect", "tracking", "stop", "fail-stop", "simulate":
			var in safety.Intent
			if path != "stop" && !decode(r, &in) {
				fail(w, 400, "invalid_body")
				return
			}
			in.Action = path
			if err := s.run(id, in); err != nil {
				fail(w, 409, err.Error())
				return
			}
			reply(w, 200, s.sup.Status(id))
			return
		}
	}
	fail(w, 404, "unknown_route")
}

type update struct {
	State safety.Status `json:"state"`
	Error string        `json:"error,omitempty"`
}

func (s *Server) socket(w http.ResponseWriter, r *http.Request) {
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer c.CloseNow()
	c.SetReadLimit(4096)
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	var auth struct {
		Token string `json:"token"`
	}
	handshake, done := context.WithTimeout(ctx, 3*time.Second)
	err = wsjson.Read(handshake, c, &auth)
	done()
	if err != nil || !s.activate(auth.Token) {
		return
	}
	id := auth.Token
	defer s.revoke(id)
	if s.inspect != nil {
		s.inspect.socket(ctx, c, id)
		return
	}
	events := make(chan string, 8)
	go func() {
		defer cancel()
		for {
			var in safety.Intent
			if wsjson.Read(ctx, c, &in) != nil {
				return
			}
			msg := ""
			switch in.Action {
			case "manual", "release", "stop", "interrupt":
				if err := s.run(id, in); err != nil {
					msg = err.Error()
				}
			default:
				msg = "invalid_action"
			}
			select {
			case events <- msg:
			case <-ctx.Done():
				return
			}
		}
	}()
	// Read-only position and countdown updates share a 5 Hz clock in both
	// tracking and manual mode. Heartbeats renew the lease without driving
	// display cadence. Changes of motion, STOP and errors still go out early.
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	var prev safety.Status
	var ticks int
	for {
		sample := false
		msg := ""
		if prev.Generation != 0 {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				ticks = (ticks + 1) % 4
				sample = ticks == 0
			case msg = <-events:
			}
		}
		state := s.sup.Status(id)
		changed := state
		changed.Position = prev.Position
		changed.LeaseMS, changed.LimitMS = prev.LeaseMS, prev.LimitMS
		if msg == "" && changed == prev && (!sample || state == prev) {
			continue
		}

		timeout, stop := context.WithTimeout(ctx, time.Second)
		err = wsjson.Write(timeout, c, update{state, msg})
		stop()
		if err != nil {
			return
		}
		prev = state
	}
}

// Shutdown invalidates active and pending sessions before the WebView is destroyed.
func (s *Server) Shutdown() {
	if s.inspect != nil && s.inspect.jog != nil {
		s.inspect.jog.CloseJog()
		s.inspect.reports.flush()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	for id := range s.sessions {
		if s.inspect != nil {
			s.inspect.remove(id)
		} else {
			s.sup.Close(id)
		}
	}
	clear(s.sessions)
}
