package safety

import (
	"context"
	"errors"
	"time"

	"astrocontroller/core/mount"
)

const jogReadyWindow = 15 * time.Second
const zeroObservationWindow = 5 * time.Second

type OpenJog func(context.Context) (mount.JogDevice, error)

type JogInput struct {
	AcceptTrackingZero bool   `json:"acceptTrackingZero"`
	Rate               int    `json:"rate"`
	Action             string `json:"action"`
	Generation         uint64 `json:"generation"`
	Seq                uint64 `json:"seq"`
	SentAt             int64  `json:"sentAt"`
	Direction          string `json:"direction"`
	Clear              bool   `json:"clear"`
	Power              bool   `json:"power"`
	Exclusive          bool   `json:"exclusive"`
	Stationary         bool   `json:"stationary"`
	AcceptMotion       bool   `json:"acceptMotion"`
}

type JogState struct {
	TrackingZero    bool                  `json:"trackingZero,omitempty"`
	ZeroAttempted   [2]bool               `json:"trackingZeroAttempted"`
	ZeroAck         [2]bool               `json:"trackingZeroAck"`
	FollowUp        [2]*mount.JogPosition `json:"followUp"`
	Rate            int                   `json:"rate"`
	ArmedAt         int64                 `json:"armedAt,omitempty"`
	PressedAt       int64                 `json:"pressedAt,omitempty"`
	StopRequestedAt int64                 `json:"stopRequestedAt,omitempty"`
	Before          [2]*mount.JogPosition `json:"before"`
	After           [2]*mount.JogPosition `json:"after"`
	PositionIssue   string                `json:"positionIssue,omitempty"`
	Trace           *[]mount.JogFrame     `json:"trace,omitempty"`
	Generation      uint64                `json:"generation"`
	Phase           string                `json:"phase"`
	Motion          string                `json:"motion"`
	Reason          string                `json:"reason,omitempty"`
	Direction       string                `json:"direction,omitempty"`
	Versions        [2]string             `json:"versions"`
	Preflight       [2]bool               `json:"preflight"`
	RemainingMS     int64                 `json:"remainingMs"`
	Result          mount.JogResult       `json:"result"`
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

// NewJog permits a bounded manual jog or the separate tracking-zero diagnostic.
func NewJog(now Clock, open OpenJog) *Supervisor {
	return &Supervisor{now: now, jog: &jogControl{open: open, state: JogState{Phase: "locked", Motion: "UNKNOWN", Generation: 1}}}
}

func (s *Supervisor) JogStatus() JogState {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.jog.state
	if st.Phase == "observing" || st.Phase == "ready" || st.Phase == "starting" || st.Phase == "held" {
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
	if j.state.Phase == "measuring" && !j.state.TrackingZero {
		if reason == "closed" {
			j.run.cancel()
		}
		return
	}
	if j.state.Phase == "stopping" {
		return
	}
	j.state.StopRequestedAt = s.now().UnixMilli()
	j.state.Phase = "stopping"
	j.state.Reason = reason
	j.state.Generation++
	close(j.run.stop)
	j.run.cancel() // Manual stop writes run independently of this context.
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
	case "observing":
		if !at.Before(s.limit) {
			s.jog.state.Phase = "sampling"
			close(s.jog.run.begin)
		}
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
	confirmed := in.Clear && in.Exclusive && in.Stationary && in.Power
	manual := in.Action == "arm" && in.AcceptMotion && !in.AcceptTrackingZero && in.Rate >= 1 && in.Rate <= 9
	trackingZero := in.Action == "tracking_zero" && in.AcceptTrackingZero && !in.AcceptMotion && in.Rate == 0
	if (manual || trackingZero) && confirmed && in.Direction == "" && j.run == nil && j.state.Phase != "fault" {
		ctx, cancel := context.WithCancel(context.Background())
		run := &jogRun{begin: make(chan struct{}), stop: make(chan struct{}), done: make(chan struct{}), last: in.Seq, cancel: cancel}
		j.state = JogState{Phase: "checking", TrackingZero: trackingZero, Rate: in.Rate, ArmedAt: now.UnixMilli(), Generation: j.state.Generation + 1, Motion: "UNKNOWN"}
		j.run = run
		go s.jogWorker(ctx, run, trackingZero)
		go s.jogWatch(run)
		return nil
	}
	valid := in.Direction == "ra+" || in.Direction == "ra-" || in.Direction == "dec+" || in.Direction == "dec-"
	if j.run != nil && !j.state.TrackingZero && !in.AcceptTrackingZero && in.Seq > j.run.last && valid && in.Rate == 0 && !in.AcceptMotion {
		j.run.last = in.Seq
		if in.Action == "start" && j.state.Phase == "ready" {
			j.state.Phase = "starting"
			j.state.Direction = in.Direction
			j.state.PressedAt = in.SentAt
			s.limit = now.Add(mount.JogLimit - age)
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

func (s *Supervisor) jogWorker(lifetime context.Context, run *jogRun, trackingZero bool) {
	budget := 13 * time.Second
	if trackingZero {
		// Dial, two versions, six positions, two replies and the observation interval.
		budget = 34 * time.Second
	}
	ctx, finishChecks := context.WithTimeout(lifetime, budget)
	defer finishChecks()
	var result mount.JogResult
	var frames []mount.JogFrame
	reason := "connect_failed"
	defer func() {
		run.cancel()
		s.mu.Lock()
		defer s.mu.Unlock()
		j := s.jog
		j.state.Result = result
		if frames != nil {
			j.state.Trace = &frames
		}
		j.state.Generation++
		if j.state.Reason == "" {
			j.state.Reason = reason
		}
		switch {
		case trackingZero && j.state.ZeroAttempted[mount.RA]:
			if j.state.ZeroAck[mount.RA] && j.state.ZeroAck[mount.DEC] {
				j.state.Phase = "done"
			} else {
				j.state.Phase = "fault"
				j.state.Reason = "tracking_zero_unconfirmed"
			}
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
	defer func() {
		dev.Close()
		frames = dev.Frames()
	}()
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
	if trackingZero {
		reason = s.checkTrackingZero(ctx, run, dev)
		return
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
	if !s.readPositions(ctx, dev, beforeZero, mount.RA) {
		reason = "position_failed"
		return
	}
	finishChecks()
	s.mu.Lock()
	if lifetime.Err() != nil || s.jog.state.Phase != "checking" {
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
	rate := s.jog.state.Rate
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
	result = dev.Jog(axis, dir == "ra+" || dir == "dec+", rate, run.stop, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.jog.state.Phase == "starting" {
			s.jog.state.Phase = "held"
		}
	})
	if !result.Attempted || !result.StartAck || !result.RA || !result.DEC {
		return
	}

	// Release cancels the preflight context. Post-stop reads have a separate
	// lifetime and start only once both zero ACKs are confirmed.
	s.mu.Lock()
	if s.jog.closed {
		s.mu.Unlock()
		return
	}
	s.haltJogLocked("link")
	post, cancelPost := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancelPost()
	run.cancel = cancelPost
	s.jog.state.Phase = "measuring"
	s.jog.state.Result = result
	s.mu.Unlock()
	s.readPositions(post, dev, afterZero, axis)
}

type sampleStage string

const (
	beforeZero sampleStage = "before"
	afterZero  sampleStage = "after"
	followUp   sampleStage = "followUp"
)

func (s *Supervisor) readPositions(ctx context.Context, dev mount.JogDevice, stage sampleStage, first mount.Axis) bool {
	// Read the selected motor first after stopping. A failed query ends the
	// exchange. Never reuse unmatched bytes as the other motor's sample.
	for _, axis := range []mount.Axis{first, mount.RA + mount.DEC - first} {
		count, err := dev.Position(ctx, axis)
		now := s.now()
		s.mu.Lock()
		st := &s.jog.state
		if err != nil || ctx.Err() != nil {
			st.PositionIssue = string(stage)
			s.mu.Unlock()
			return false
		}
		sample := &mount.JogPosition{Count: count, At: now.UnixMilli(), Received: now}
		switch stage {
		case beforeZero:
			st.Before[axis] = sample
		case afterZero:
			st.After[axis] = sample
		case followUp:
			st.FollowUp[axis] = sample
		}
		s.mu.Unlock()
	}
	return true
}

// The zero-only workflow never arms manual controls or issues a nonzero rate.
// Interruptions close the current exchange and invalidate the remaining steps.
func (s *Supervisor) checkTrackingZero(ctx context.Context, run *jogRun, dev mount.JogDevice) string {
	if !s.readPositions(ctx, dev, beforeZero, mount.RA) {
		return "position_failed"
	}
	for _, axis := range []mount.Axis{mount.RA, mount.DEC} {
		s.mu.Lock()
		if ctx.Err() != nil {
			s.mu.Unlock()
			return "cancelled"
		}
		s.jog.state.Phase = "zeroing"
		s.jog.state.ZeroAttempted[axis] = true
		s.mu.Unlock()
		if dev.TrackingZero(ctx, axis) != nil {
			return "tracking_zero_unconfirmed"
		}
		s.mu.Lock()
		s.jog.state.ZeroAck[axis] = true
		s.mu.Unlock()
	}
	s.mu.Lock()
	if ctx.Err() != nil {
		s.mu.Unlock()
		return "cancelled"
	}
	s.jog.state.Phase = "measuring"
	s.mu.Unlock()
	if !s.readPositions(ctx, dev, afterZero, mount.RA) {
		return "position_failed"
	}

	s.mu.Lock()
	if ctx.Err() != nil {
		s.mu.Unlock()
		return "cancelled"
	}
	s.jog.state.Phase = "observing"
	s.limit = s.now().Add(zeroObservationWindow)
	s.mu.Unlock()
	select {
	case <-ctx.Done():
		return "cancelled"
	case <-run.begin:
	}
	if !s.readPositions(ctx, dev, followUp, mount.RA) {
		return "position_failed"
	}
	return "sampled"
}
