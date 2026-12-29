// Package safety supervises Demo, Zero Check and one-shot manual jogs.
package safety

import (
	"astrocontroller/core/mount"
	"astrocontroller/core/tracking"
	"errors"
	"sync"
	"time"
)

const (
	Lease = 500 * time.Millisecond
	Limit = 2 * time.Second
)

type Clock func() time.Time
type Intent struct {
	CalibrationPPM *int    `json:"calibrationPPM,omitempty"`
	Enabled        *bool   `json:"enabled,omitempty"`
	Fault          string  `json:"fault"`
	Action         string  `json:"action"`
	Generation     uint64  `json:"generation"`
	Seq            uint64  `json:"seq"`
	SentAt         int64   `json:"sentAt"`
	Mode           string  `json:"mode"`
	Multiplier     float64 `json:"multiplier"`
	South          bool    `json:"south"`
	Direction      string  `json:"direction"`
	Speed          int     `json:"speed"`
}
type Status struct {
	Confirmed            mount.Confirmation `json:"confirmed"`
	CalibrationPPM       int                `json:"calibrationPPM"`
	AxisRates            mount.Rates        `json:"axisRates,omitzero"`
	ManualDuringTracking bool               `json:"manualDuringTracking"`
	Fault                string             `json:"fault"`
	LeaseMS              int64              `json:"leaseMs"`
	LimitMS              int64              `json:"limitMs"`

	Generation      uint64         `json:"generation"`
	Connection      string         `json:"connection"`
	Motion          string         `json:"motion"`
	Owner           bool           `json:"owner"`
	NeutralRequired bool           `json:"neutralRequired"`
	Mode            string         `json:"mode"`
	Rate            float64        `json:"rate"`
	Direction       string         `json:"direction"`
	Speed           int            `json:"speed"`
	Position        mount.Position `json:"position"`
	Versions        [2]string      `json:"versions"`
	Reason          string         `json:"reason"`
}
type Supervisor struct {
	jog             *jogControl
	mu              sync.Mutex
	now             Clock
	device          mount.Controller
	state           Status
	owner           string
	last            map[string]uint64
	deadline, limit time.Time
}

func New(device mount.Controller, now Clock) *Supervisor {
	return &Supervisor{device: device, now: now, state: Status{ManualDuringTracking: true, Connection: "DISCONNECTED", Motion: "OFF", Mode: "off", Generation: 1}, last: make(map[string]uint64)}
}

// SetInitialPolicy is only used during construction, before the first session.
func (s *Supervisor) SetInitialPolicy(enabled bool, ppm int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state.Generation == 1 && tracking.ValidCalibration(ppm) {
		s.state.CalibrationPPM = ppm
		s.state.ManualDuringTracking = enabled
	}
}

// Stopping is synchronous in Demo. Invalidate every previously issued intent,
// even on failure. A missing acknowledgement revokes both axes.
func (s *Supervisor) stop(at time.Time, why string) error {
	p := &s.state
	// Releasing an in-lease correction removes just the manual component.
	// All other stop paths, including timeout, target zero on both axes.
	target, mode := 0.0, "off"
	if why == "released" && p.Motion == "MANUAL" {
		target, mode = p.Rate, p.Mode
	}
	p.Generation++
	p.Reason = why
	p.Direction = ""
	p.Rate, p.Speed = 0, 0
	p.Mode = "off"
	fault := p.Fault
	p.Fault = ""
	switch fault {
	case "fail-stop":
		p.Confirmed = mount.Confirmation{}
	case "lost-ack", "lost-ra-ack", "lost-dec-ack":
		// On an injected lost ACK, also cancel any retained tracking.
		p.Confirmed = s.device.SetRates(at, 0, 0)
		p.Confirmed.RA = p.Confirmed.RA && fault == "lost-dec-ack"
		p.Confirmed.DEC = p.Confirmed.DEC && fault == "lost-ra-ack"
	default:
		p.Confirmed = s.device.SetRates(at, target, 0)
	}
	if !p.Confirmed.Both() {
		p.Motion, p.Connection, p.Reason, p.Mode = "UNKNOWN", "FAULT", "stop_failed", "unknown"
		s.owner = ""
		return errors.New("stop_failed")
	}
	p.Motion = "OFF"
	if target != 0 {
		p.Motion, p.Rate, p.Mode = "TRACKING", target, mode
	}
	if p.Connection == "FAULT" {
		p.Connection = "READ_ONLY"
	}
	return nil
}

func (s *Supervisor) startRates(now time.Time, ra, dec float64) error {
	p := &s.state
	p.Confirmed = s.device.SetRates(now, ra, dec)
	if p.Confirmed.Both() {
		return nil
	}
	if err := s.stop(now, "rate_failed"); err != nil {
		return err
	}
	s.owner = ""
	p.Connection = "READ_ONLY"
	return errors.New("rate_failed")
}

func (s *Supervisor) tick(now time.Time) {
	if s.state.Motion == "MANUAL" && !now.Before(s.deadline) {
		s.state.NeutralRequired = true
		s.stop(s.deadline, "timeout")
	}
}

// Check expires manual leases even if a WebSocket writer stalls.
func (s *Supervisor) Check() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tick(s.now())
}

func (s *Supervisor) Status(id string) Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	s.tick(now)
	p := s.state
	p.Owner = id != "" && s.owner == id
	p.Position = s.device.Position(now)
	if p.Motion == "TRACKING" || p.Motion == "MANUAL" {
		p.AxisRates = s.device.Rates()
	}
	if p.Motion == "MANUAL" {
		p.LeaseMS = s.deadline.Sub(now).Milliseconds()
		p.LimitMS = s.limit.Sub(now).Milliseconds()
	}
	return p
}

// Close revokes a controller even when the browser cannot send a release.
func (s *Supervisor) Close(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.last, id)
	s.tick(s.now())
	if id != "" && id == s.owner {
		s.disconnect(s.now(), "session_closed")
	}
}

func (s *Supervisor) disconnect(now time.Time, why string) error {
	s.owner = ""
	if err := s.stop(now, why); err != nil {
		return err
	}
	s.state.Connection = "DISCONNECTED"
	s.state.Versions = [2]string{}
	return nil
}

func (s *Supervisor) Apply(id string, in Intent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	p := &s.state
	if id == "" {
		return errors.New("unauthorized")
	}
	s.tick(now)
	if in.Action == "interrupt" {
		if s.owner != id {
			return nil
		}
		return s.stop(now, "interrupted")
	}
	if in.Action == "stop" {
		return s.stop(now, "stopped")
	}
	if in.Generation != p.Generation || in.Seq <= s.last[id] || now.Sub(time.UnixMilli(in.SentAt)).Abs() > Lease {
		return errors.New("stale")
	}
	s.last[id] = in.Seq
	switch in.Action {
	case "calibration":
		if s.owner != "" && s.owner != id {
			return errors.New("not_owner")
		}
		if p.Motion != "OFF" || p.NeutralRequired {
			return errors.New("busy")
		}
		if in.CalibrationPPM == nil || !tracking.ValidCalibration(*in.CalibrationPPM) {
			return errors.New("invalid_calibration")
		}
		p.CalibrationPPM = *in.CalibrationPPM
		p.Generation++
		return nil
	case "manual-policy":
		if s.owner != "" && s.owner != id {
			return errors.New("not_owner")
		}
		if in.Enabled == nil || p.Motion == "MANUAL" || p.Motion == "UNKNOWN" {
			return errors.New("busy")
		}
		p.ManualDuringTracking = *in.Enabled
		p.Generation++
		return nil
	case "connect":
		if p.Connection != "DISCONNECTED" {
			return errors.New("already_connected")
		}
		p.Versions = s.device.Versions()
		if p.Versions[0] == "" || p.Versions[1] == "" {
			return errors.New("missing_axis")
		}
		p.Connection = "READ_ONLY"
		p.Generation++
		p.Reason = ""
		return nil
	case "authorize":
		if p.Connection != "READ_ONLY" || s.owner != "" {
			return errors.New("unavailable")
		}
		p.Connection = "READY"
		p.Generation++
		s.owner = id
		return nil
	case "disconnect":
		if p.Connection == "READ_ONLY" {
			return s.disconnect(now, "disconnected")
		}
	}
	if s.owner != id || p.Connection != "READY" {
		return errors.New("not_owner")
	}
	switch in.Action {
	case "disconnect":
		return s.disconnect(now, "disconnected")
	case "fail-stop":
		p.Fault = "fail-stop"
		return nil
	case "simulate":
		switch in.Fault {
		case "link-loss":
			p.Fault = ""
			return s.disconnect(now, "link_loss")
		case "link-loss-running":
			p.Fault = "fail-stop"
			return s.disconnect(now, "link_loss")
		case "lost-ack", "lost-ra-ack", "lost-dec-ack", "fail-stop", "drop-heartbeats", "":
			p.Fault = in.Fault
			return nil
		default:
			return errors.New("invalid_fault")
		}
	case "release":
		if p.Motion == "MANUAL" {
			if err := s.stop(now, "released"); err != nil {
				return err
			}
		}
		p.NeutralRequired = false
		return nil
	case "tracking":
		if in.Mode == "off" {
			if p.Motion == "MANUAL" {
				return errors.New("busy")
			}
			return s.stop(now, "stopped")
		}
		if p.Motion != "OFF" || p.NeutralRequired {
			return errors.New("busy")
		}
		r, err := tracking.CalibratedRate(in.Mode, in.Multiplier, in.South, p.CalibrationPPM)
		if err != nil {
			return err
		}
		p.Motion, p.Mode, p.Rate, p.Reason = "TRACKING", in.Mode, r, ""
		return s.startRates(now, r, 0)
	case "manual":
		if p.Motion == "TRACKING" && !p.ManualDuringTracking {
			return errors.New("manual_disabled")
		}
		if p.NeutralRequired || (p.Motion != "OFF" && p.Motion != "MANUAL" && p.Motion != "TRACKING") {
			return errors.New("busy")
		}
		if p.Motion == "MANUAL" && (in.Direction != p.Direction || in.Speed != p.Speed) {
			return errors.New("release_first")
		}
		if in.Speed < 1 || in.Speed > 4 {
			return errors.New("invalid_speed")
		}
		var ra, dec float64
		speed := float64(in.Speed) * 60
		switch in.Direction {
		case "ra+":
			ra = speed
		case "ra-":
			ra = -speed
		case "dec+":
			dec = speed
		case "dec-":
			dec = -speed
		default:
			return errors.New("invalid_direction")
		}
		if p.Motion == "OFF" || p.Motion == "TRACKING" {
			s.limit = now.Add(Limit)
			s.deadline = now
			p.Motion, p.Direction, p.Speed, p.Reason = "MANUAL", in.Direction, in.Speed, ""
			if err := s.startRates(now, p.Rate+ra, dec); err != nil {
				return err
			}
		}
		if p.Fault == "drop-heartbeats" && now.Before(s.deadline) {
			return nil
		}
		s.deadline = now.Add(Lease)
		if s.deadline.After(s.limit) {
			s.deadline = s.limit
		}
		return nil
	}
	return errors.New("invalid_action")
}
