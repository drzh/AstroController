package server

import "net/http"

// AttachDisplay is called by the Android host before it serves requests.
// Only the foreground view receives changes. Desktop browsers handle their own locks.
func (s *Server) AttachDisplay(changed func(bool)) {
	s.screenChanged = changed
	enabled := s.prefs.KeepScreenOn
	if s.inspect != nil {
		enabled = s.inspect.file.KeepScreenOn
	}
	changed(enabled)
}

// Store the setting separately from language/theme updates, using each mode's
// existing file and mutex. Screen changes never touch the controller or driver.
func (s *Server) setScreen(enabled bool) error {
	var current *bool
	var file any
	if x := s.inspect; x != nil {
		x.mu.Lock()
		defer x.mu.Unlock()
		current, file = &x.file.KeepScreenOn, &x.file
	} else {
		s.configMu.Lock()
		defer s.configMu.Unlock()
		current, file = &s.prefs.KeepScreenOn, &s.prefs
	}
	previous := *current
	*current = enabled
	if err := save(s.path, file); err != nil {
		*current = previous
		return err
	}
	if s.screenChanged != nil {
		s.screenChanged(enabled)
	}
	return nil
}

func (s *Server) screenAPI(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 256)
	var in struct {
		Enabled *bool `json:"enabled"`
	}
	if !decode(r, &in) || in.Enabled == nil {
		fail(w, 400, "invalid_body")
		return
	}
	if err := s.setScreen(*in.Enabled); err != nil {
		fail(w, 500, "save_failed")
		return
	}
	reply(w, 200, in)
}
