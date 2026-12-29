package safety

import (
	"context"
	"errors"
	"time"

	"astrocontroller/core/mount"
)

const jogReadyWindow = 15 * time.Second

type OpenJog func(context.Context) (mount.JogDevice, error)

type JogInput struct {
	Action       string `json:"action"`
	Generation   uint64 `json:"generation"`
	Seq          uint64 `json:"seq"`
	SentAt       int64  `json:"sentAt"`
	Direction    string `json:"direction"`
	Clear        bool   `json:"clear"`
	Power        bool   `json:"power"`
	Exclusive    bool   `json:"exclusive"`
	Stationary   bool   `json:"stationary"`
	AcceptMotion bool   `json:"acceptMotion"`
}

type JogState struct {
	Generation  uint64          `json:"generation"`
	Phase       string          `json:"phase"`
	Motion      string          `json:"motion"`
	Reason      string          `json:"reason,omitempty"`
	Direction   string          `json:"direction,omitempty"`
	Versions    [2]string       `json:"versions"`
	Preflight   [2]bool         `json:"preflight"`
	RemainingMS int64           `json:"remainingMs"`
	Result      mount.JogResult `json:"result"`
}

type jogControl struct {
	state  JogState
	open   OpenJog
	run    *jogRun
	closed bool
}

type jogRun struct {
	begin, stop, done chan struct{}
	cancel            context.CancelFunc
	last              uint64
}

var ErrJog = errors.New("jog rejected")

// NewJog exposes no simulator, calibration, tracking or arbitrary rate.
func NewJog(now Clock, open OpenJog) *Supervisor {
	return &Supervisor{now: now, jog: &jogControl{open: open, state: JogState{Phase: "locked", Motion: "UNKNOWN", Generation: 1}}}
}

func (s *Supervisor) JogStatus() JogState {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.jog.state
	if st.Phase == "ready" || st.Phase == "starting" || st.Phase == "held" {
		st.RemainingMS = max(0, s.limit.Sub(s.now()).Milliseconds())
	}
	return st
}

func (s *Supervisor) haltJogLocked(reason string) {
	j := s.jog
	if j.run == nil {
		if j.state.Phase != "fault" && (reason == "interrupt" || reason == "stale" || reason == "invalid") {
			j.state.Generation++
			if j.state.Phase == "locked" {
				j.state.Reason = reason
			}
		}
		return
	}
	if j.state.Phase == "stopping" {
		return
	}
	j.state.Phase = "stopping"
	j.state.Reason = reason
	j.state.Generation++
	close(j.run.stop)
	j.run.cancel() // cancels only the checks, never an in-flight zero
}

func (s *Supervisor) HaltJog(reason string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.haltJogLocked(reason)
}

// Once closed, no delayed input can arm this instance. Wait outside the
// mutex for bounded zero attempts before the Android host replaces it.
func (s *Supervisor) CloseJog() {
	s.mu.Lock()
	s.jog.closed = true
	s.haltJogLocked("closed")
	run := s.jog.run
	s.mu.Unlock()
	if run != nil {
		<-run.done
	}
}

func (s *Supervisor) expireJogLocked(at time.Time) {
	switch s.jog.state.Phase {
	case "ready":
		if !at.Before(s.limit) {
			s.haltJogLocked("expired")
		}
	case "held", "starting":
		if !at.Before(s.limit) {
			s.haltJogLocked("limit")
		} else if !at.Before(s.deadline) {
			s.haltJogLocked("lease")
		}
	}
}

func (s *Supervisor) JogInput(in JogInput) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	j := s.jog
	if in.Action == "stop" || in.Action == "release" {
		s.haltJogLocked(in.Action)
		return nil
	}
	now := s.now()
	s.expireJogLocked(now)
	age := now.Sub(time.UnixMilli(in.SentAt))
	if j.closed || in.Generation != j.state.Generation || age < 0 || age > 250*time.Millisecond || in.Seq == 0 {
		s.haltJogLocked("stale")
		return ErrJog
	}
	if in.Action == "arm" && j.run == nil && j.state.Phase != "fault" && in.Clear && in.Exclusive && in.Stationary && in.Power && in.AcceptMotion && in.Direction == "" {
		ctx, cancel := context.WithCancel(context.Background())
		run := &jogRun{begin: make(chan struct{}), stop: make(chan struct{}), done: make(chan struct{}), last: in.Seq, cancel: cancel}
		j.state = JogState{Phase: "checking", Generation: j.state.Generation + 1, Motion: "UNKNOWN"}
		j.run = run
		go s.jogWorker(ctx, run)
		go s.jogWatch(run)
		return nil
	}
	valid := in.Direction == "ra+" || in.Direction == "ra-" || in.Direction == "dec+" || in.Direction == "dec-"
	if j.run != nil && in.Seq > j.run.last && valid {
		j.run.last = in.Seq
		if in.Action == "start" && j.state.Phase == "ready" {
			j.state.Phase = "starting"
			j.state.Direction = in.Direction
			s.limit = now.Add(Limit)
			s.deadline = now.Add(Lease - age)
			close(j.run.begin)
			return nil
		}
		if in.Action == "hold" && (j.state.Phase == "starting" || j.state.Phase == "held") && j.state.Direction == in.Direction {
			s.deadline = now.Add(Lease - age)
			return nil
		}
	}
	s.haltJogLocked("invalid")
	return ErrJog
}

// The Go timer is independent of WebView paint, network reads and JS timers.
func (s *Supervisor) jogWatch(run *jogRun) {
	ticker := time.NewTicker(15 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-run.done:
			return
		case <-run.stop:
			return
		case <-ticker.C:
			s.mu.Lock()
			if s.jog.run == run {
				s.expireJogLocked(s.now())
			}
			s.mu.Unlock()
		}
	}
}

func (s *Supervisor) jogWorker(lifetime context.Context, run *jogRun) {
	ctx, finishChecks := context.WithTimeout(lifetime, 7*time.Second)
	defer finishChecks()
	var result mount.JogResult
	reason := "connect_failed"
	defer func() {
		run.cancel()
		s.mu.Lock()
		defer s.mu.Unlock()
		j := s.jog
		j.state.Result = result
		j.state.Generation++
		if j.state.Reason == "" {
			j.state.Reason = reason
		}
		switch {
		case result.Attempted && (!result.StartAck || !result.RA || !result.DEC):
			j.state.Phase = "fault"
			j.state.Reason = "unconfirmed"
		case result.Attempted:
			j.state.Phase = "done"
		default:
			j.state.Phase = "locked"
		}
		j.run = nil
		close(run.done)
	}()
	dev, err := s.jog.open(ctx)
	if err != nil {
		return
	}
	defer dev.Close()
	for _, axis := range []mount.Axis{mount.RA, mount.DEC} {
		if ctx.Err() != nil {
			return
		}
		v, err := dev.Version(ctx, axis)
		if err != nil {
			reason = "version_failed"
			return
		}
		s.mu.Lock()
		s.jog.state.Versions[axis] = v
		s.mu.Unlock()
		if v != "5.07" {
			reason = "mismatch"
			return
		}
	}
	for _, axis := range []mount.Axis{mount.RA, mount.DEC} {
		if ctx.Err() != nil {
			return
		}
		if err := dev.ManualZero(ctx, axis); err != nil {
			reason = "zero_failed"
			return
		}
		s.mu.Lock()
		s.jog.state.Preflight[axis] = true
		s.mu.Unlock()
	}
	s.mu.Lock()
	if ctx.Err() != nil || s.jog.state.Phase != "checking" {
		s.mu.Unlock()
		return
	}
	s.jog.state.Phase = "ready"
	s.jog.state.Generation++
	s.limit = s.now().Add(jogReadyWindow)
	s.mu.Unlock()
	select {
	case <-run.stop:
		return
	case <-run.begin:
	}
	s.mu.Lock()
	s.expireJogLocked(s.now())
	if s.jog.state.Phase != "starting" {
		s.mu.Unlock()
		return
	}
	dir := s.jog.state.Direction
	s.mu.Unlock()
	axis := mount.RA
	if dir == "dec+" || dir == "dec-" {
		axis = mount.DEC
	}
	// Never put a nonzero frame onto a link left idle during arming
	// without first seeing a fresh reply from the selected controller.
	verify, cancel := context.WithTimeout(lifetime, 250*time.Millisecond)
	version, err := dev.Version(verify, axis)
	alive := err == nil && verify.Err() == nil && version == "5.07"
	cancel()
	if !alive {
		reason = "version_failed"
		return
	}
	s.mu.Lock()
	s.expireJogLocked(s.now())
	allowed := s.jog.state.Phase == "starting"
	s.mu.Unlock()
	if !allowed {
		return
	}
	reason = "link"
	result = dev.Jog(axis, dir == "ra+" || dir == "dec+", run.stop, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.jog.state.Phase == "starting" {
			s.jog.state.Phase = "held"
		}
	})
}
