package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
)

// A profile holds only mappings. Device identifiers are hashed by the client.
type profile struct {
	Schema     int      `json:"schemaVersion"`
	Buttons    []int    `json:"buttons"`
	Axes       []int    `json:"axes"`
	InvertRA   bool     `json:"invertRA"`
	InvertDEC  bool     `json:"invertDEC"`
	DeadZone   float64  `json:"deadZone"`
	Hysteresis float64  `json:"hysteresis"`
	Keys       []string `json:"keys"`
}

var deviceID = regexp.MustCompile("^[a-f0-9]{64}$")
var keyCode = regexp.MustCompile("^(Key[A-Z]|Digit[0-9]|Arrow(Up|Down|Left|Right)|(Shift|Control)(Left|Right)|Numpad[0-9])$")

func distinct(indices []int, max int) bool {
	seen := map[int]bool{}
	for _, i := range indices {
		if i == -1 {
			continue
		}
		if i < 0 || i >= max || seen[i] {
			return false
		}
		seen[i] = true
	}
	return true
}

func (p profile) valid(keyboard bool) bool {
	if p.Schema != 1 {
		return false
	}
	if keyboard {
		if len(p.Keys) != 5 || len(p.Buttons)+len(p.Axes) != 0 {
			return false
		}
		seen := map[string]bool{}
		for _, k := range p.Keys {
			if seen[k] || !keyCode.MatchString(k) {
				return false
			}
			seen[k] = true
		}
		return true
	}
	return len(p.Keys) == 0 && len(p.Buttons) == 13 && p.Buttons[1] >= 0 && p.Buttons[6] >= 0 &&
		distinct(p.Buttons, 128) && len(p.Axes) == 6 && distinct(p.Axes, 32) &&
		p.DeadZone >= .05 && p.DeadZone <= .9 && p.Hysteresis >= 0 && p.Hysteresis < p.DeadZone
}

func (s *Server) profile(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	keyboard := id == "keyboard"
	if !keyboard && !deviceID.MatchString(id) {
		fail(w, 400, "invalid_profile")
		return
	}
	path := filepath.Join(filepath.Dir(s.path), "profiles", id+".json")
	var p profile
	if r.Method == "GET" {
		b, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			reply(w, 200, nil)
			return
		}
		if err != nil || json.Unmarshal(b, &p) != nil || !p.valid(keyboard) {
			fail(w, 500, "invalid_profile")
			return
		}
	} else {
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		if !decode(r, &p) || !p.valid(keyboard) {
			fail(w, 400, "invalid_profile")
			return
		}
		s.configMu.Lock()
		err := save(path, p)
		s.configMu.Unlock()
		if err != nil {
			fail(w, 500, "save_failed")
			return
		}
	}
	reply(w, 200, p)
}
