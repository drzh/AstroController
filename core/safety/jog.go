package safety

import (
	"context"
	"errors"
	"io"
	"time"

	"astrocontroller/core/mount"
)

const jogReadyWindow = 15 * time.Second
const zeroObservationWindow = 5 * time.Second

type OpenJog func(context.Context) (mount.JogDevice, error)

type JogInput struct {
	DiagnosticOptions
	TrackingOff        bool   `json:"trackingOff"`
	RateProfile        string `json:"rateProfile,omitempty"`
	PowerCycled        bool   `json:"powerCycled,omitempty"`
	Seconds            int    `json:"seconds,omitempty"`
	AcceptSidereal     bool   `json:"acceptSidereal"`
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

// FirmwareIssue identifies a failed initial query. It never implies that
// the controller received the request or that either axis has stopped.
type FirmwareIssue struct {
	Axis      string `json:"axis"`
	Kind      string `json:"kind"`
	ElapsedMS int64  `json:"elapsedMs"`
}

func firmwareIssue(axis mount.Axis, elapsed time.Duration, err error) *FirmwareIssue {
	issue := &FirmwareIssue{Axis: "RA", Kind: "exchange_failed", ElapsedMS: elapsed.Milliseconds()}
	if axis == mount.DEC {
		issue.Axis = "DEC"
	}
	var timeout interface{ Timeout() bool }
	switch {
	case errors.Is(err, context.Canceled):
		issue.Kind = "cancelled"
	case errors.As(err, &timeout) && timeout.Timeout():
		issue.Kind = "timeout"
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		issue.Kind = "connection_lost"
	}
	return issue
}

type JogState struct {
	Health                      *CommunicationHealth  `json:"communicationHealth,omitempty"`
	StopVerification            *StopVerification     `json:"stopVerification,omitempty"`
	TransactionGeneration       uint64                `json:"transactionGeneration,omitempty"`
	Diagnostics                 *Diagnostics          `json:"diagnostics,omitempty"`
	RateProfile                 string                `json:"rateProfile,omitempty"`
	StopVerificationCompletedAt int64                 `json:"stopVerificationCompletedAt,omitempty"`
	PowerCycleRequired          bool                  `json:"powerCycleRequired,omitempty"`
	Seconds                     int                   `json:"seconds,omitempty"`
	Sidereal                    bool                  `json:"siderealNorth,omitempty"`
	FirmwareIssue               *FirmwareIssue        `json:"firmwareIssue,omitempty"`
	TrackingZero                bool                  `json:"trackingZero,omitempty"`
	ZeroAttempted               [2]bool               `json:"trackingZeroAttempted"`
	ZeroAck                     [2]bool               `json:"trackingZeroAck"`
	FollowUp                    [2]*mount.JogPosition `json:"followUp"`
	Rate                        int                   `json:"rate"`
	ArmedAt                     int64                 `json:"armedAt,omitempty"`
	PressedAt                   int64                 `json:"pressedAt,omitempty"`
	StopRequestedAt             int64                 `json:"stopRequestedAt,omitempty"`
	Before                      [2]*mount.JogPosition `json:"before"`
	After                       [2]*mount.JogPosition `json:"after"`
	PositionIssue               string                `json:"positionIssue,omitempty"`
	Trace                       *[]mount.JogFrame     `json:"trace,omitempty"`
	Generation                  uint64                `json:"generation"`
	Phase                       string                `json:"phase"`
	Motion                      string                `json:"motion"`
	Reason                      string                `json:"reason,omitempty"`
	Direction                   string                `json:"direction,omitempty"`
	Versions                    [2]string             `json:"versions"`
	Preflight                   [2]bool               `json:"preflight"`
	RemainingMS                 int64                 `json:"remainingMs"`
	Result                      mount.JogResult       `json:"result"`
}

type jogControl struct {
	now              Clock
	monitor          communicationMonitor
	setInterlock     func(bool) error
	reportEvent      func(JogState, string)
	reportDiagnostic func(DiagnosticRead)
	state            JogState
	open             OpenJog
	openDiagnostics  OpenDiagnostics
	stopRecoveryWait func(context.Context, time.Duration) bool
	run              *jogRun
	closed           bool
}

type jogRun struct {
	begin, stop, recheck, done chan struct{}
	cancel                     context.CancelFunc
	last                       uint64
}

var ErrJog = errors.New("jog rejected")

// NewJog owns one mutually exclusive manual, zero or sidereal round.
func NewJog(now Clock, open OpenJog) *Supervisor {
	return &Supervisor{now: now, jog: &jogControl{open: open, now: now, state: JogState{Phase: "locked", Motion: "UNKNOWN", Generation: 1}}}
}

// ConfigureJogInterlock is called before serving the first connection.
func (s *Supervisor) ConfigureJogInterlock(active bool, write func(bool) error) {
	s.jog.setInterlock = write
	if active {
		s.jog.state.Phase = "fault"
		s.jog.state.Reason = "unconfirmed"
		s.jog.state.PowerCycleRequired = true
	}
}

// ConfigureJogReports installs memory-only observers before serving clients.
func (s *Supervisor) ConfigureJogReports(state func(JogState, string), diagnostic func(DiagnosticRead)) {
	s.jog.reportEvent, s.jog.reportDiagnostic = state, diagnostic
}

func (j *jogControl) report(kind string) {
	health := j.monitor.snapshot(j.state, j.now())
	j.state.Health = &health
	if j.reportEvent != nil {
		j.reportEvent(j.state, kind)
	}
}

func (s *Supervisor) JogStatus() JogState {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.jog.state
	if st.Phase == "observing" || st.Phase == "ready" || st.Phase == "starting" || st.Phase == "held" || st.Phase == "tracking" {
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
	// Repeated STOP events (including a physical B plus its WebView event)
	// must not interrupt post-stop reads or close the stop channel twice.
	if j.state.Phase == "recovering" || (j.state.StopVerification != nil && j.state.StopVerification.Recovery != nil) {
		if reason == "closed" || reason == "stop" || reason == "interrupt" {
			j.run.cancel()
		}
		return
	}
	post := j.state.Phase == "measuring" || j.state.Phase == "observing" || j.state.Phase == "sampling"
	if post && !j.state.TrackingZero {
		if reason == "closed" {
			j.run.cancel()
		}
		return
	}
	if j.state.Phase == "stopping" {
		return
	}
	if j.state.StopRequestedAt == 0 {
		j.state.StopRequestedAt = s.now().UnixMilli()
	}
	j.state.Phase = "stopping"
	j.state.Reason = reason
	j.state.Generation++
	close(j.run.stop)
	j.run.cancel() // Stop writes run independently of this context.
	j.report("stop_requested")
}

func (s *Supervisor) HaltJog(reason string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.haltJogLocked(reason)
}

// Once closed, no delayed input can arm this instance. Wait outside the
// mutex for bounded zero attempts before the Android host replaces it.
func (s *Supervisor) CloseJog() { s.closeJog(true) }

// DisconnectJog waits for bounded cleanup before another socket can take
// ownership. The fault state stays in the supervisor.
func (s *Supervisor) DisconnectJog() { s.closeJog(false) }

func (s *Supervisor) closeJog(shutdown bool) {
	s.mu.Lock()
	if shutdown {
		s.jog.closed = true
	}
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
			s.jog.run.recheck <- struct{}{}
		}
	case "ready":
		if !at.Before(s.limit) {
			s.haltJogLocked("expired")
		}
	case "held", "starting", "tracking":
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
	if in.Action == "recover_power_cycle" {
		if j.run != nil || !j.state.PowerCycleRequired || !in.PowerCycled || !in.Stationary || j.setInterlock == nil || j.setInterlock(false) != nil {
			return ErrJog
		}
		j.state = JogState{Phase: "locked", Motion: "UNKNOWN", Generation: j.state.Generation + 1}
		return nil
	}
	if in.PowerCycled {
		return ErrJog
	}
	if in.Action == "diagnose" {
		return s.beginDiagnostics(in, now)
	}
	if in.DiagnosticOptions != (DiagnosticOptions{}) || in.TrackingOff {
		return ErrJog
	}
	confirmed := in.Clear && in.Exclusive && in.Stationary && in.Power
	manual := in.Action == "arm" && in.AcceptMotion && !in.AcceptTrackingZero && !in.AcceptSidereal && in.Rate >= 1 && in.Rate <= 9
	trackingZero := in.Action == "tracking_zero" && in.AcceptTrackingZero && !in.AcceptMotion && !in.AcceptSidereal && in.Rate == 0
	sidereal := in.Action == "arm_sidereal" && in.AcceptSidereal && !in.AcceptMotion && !in.AcceptTrackingZero && in.Rate == 0
	if sidereal && in.Seconds == 0 {
		in.Seconds = 30
	}
	if sidereal && in.RateProfile == "" {
		in.RateProfile = "Original"
	}
	validProfile := (sidereal && mount.SiderealWord(in.RateProfile) != 0) || (!sidereal && in.RateProfile == "")
	validStage := (sidereal && mount.SiderealLimit(in.Seconds) > 0) || (!sidereal && in.Seconds == 0)
	if validProfile && validStage && (manual || trackingZero || sidereal) && confirmed && in.Direction == "" && j.run == nil && j.state.Phase != "fault" {
		ctx, cancel := context.WithCancel(context.Background())
		run := &jogRun{
			begin: make(chan struct{}), stop: make(chan struct{}), recheck: make(chan struct{}, 1),
			done: make(chan struct{}), last: in.Seq, cancel: cancel,
		}
		j.state = JogState{TransactionGeneration: j.state.Generation + 1, Phase: "checking", RateProfile: in.RateProfile, Seconds: in.Seconds, TrackingZero: trackingZero, Sidereal: sidereal, Rate: in.Rate, ArmedAt: now.UnixMilli(), Generation: j.state.Generation + 1, Motion: "UNKNOWN"}
		j.run = run
		j.monitor = communicationMonitor{}
		j.report("begin")
		go s.jogWorker(ctx, run, trackingZero, sidereal, in.Seconds)
		go s.jogWatch(run)
		return nil
	}
	if in.RateProfile == "" && in.Seconds == 0 && j.run != nil && !j.state.TrackingZero && in.Seq > j.run.last && in.Rate == 0 &&
		!in.AcceptMotion && !in.AcceptTrackingZero && !in.AcceptSidereal {
		j.run.last = in.Seq
		if j.state.Sidereal && in.Direction == "" {
			if in.Action == "start_sidereal" && j.state.Phase == "ready" {
				s.beginMotionLocked(in, now, age, mount.SiderealLimit(j.state.Seconds))
				return nil
			}
			if in.Action == "keepalive" && (j.state.Phase == "starting" || j.state.Phase == "tracking") {
				s.deadline = now.Add(Lease - age)
				return nil
			}
		}
		valid := in.Direction == "ra+" || in.Direction == "ra-" || in.Direction == "dec+" || in.Direction == "dec-"
		if !j.state.Sidereal && valid {
			if in.Action == "start" && j.state.Phase == "ready" {
				s.beginMotionLocked(in, now, age, mount.JogLimit)
				return nil
			}
			if in.Action == "hold" && (j.state.Phase == "starting" || j.state.Phase == "held") && j.state.Direction == in.Direction {
				s.deadline = now.Add(Lease - age)
				return nil
			}
		}
	}

	s.haltJogLocked("invalid")
	return ErrJog
}

func (s *Supervisor) beginMotionLocked(in JogInput, now time.Time, age, limit time.Duration) {
	j := s.jog
	j.state.Phase = "starting"
	j.state.Direction = in.Direction
	j.state.PressedAt = in.SentAt
	s.limit = now.Add(limit - age)
	s.deadline = now.Add(Lease - age)
	close(j.run.begin)
}

// The Go timer is independent of WebView paint, network reads and JS timers.
func (s *Supervisor) jogWatch(run *jogRun) {
	ticker := time.NewTicker(15 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-run.done:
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

func (s *Supervisor) jogWorker(lifetime context.Context, run *jogRun, trackingZero, sidereal bool, seconds int) {
	budget := 17 * time.Second
	if sidereal {
		budget = 19 * time.Second
	}
	if trackingZero {
		// Dial, two versions, six positions, two replies and the observation interval.
		budget = 36 * time.Second
	}
	ctx, finishChecks := context.WithTimeout(lifetime, budget)
	defer finishChecks()
	var result mount.JogResult
	interlockSet := false
	var frames []mount.JogFrame
	reason := "connect_failed"
	var issue *FirmwareIssue
	defer func() {
		run.cancel()
		s.mu.Lock()
		defer s.mu.Unlock()
		j := s.jog
		if interlockSet {
			unresolved := result.Attempted && (!result.StartAck || !result.RA || !result.DEC ||
				(sidereal && (result.TimeoutReason == "START_timeout" || !stationaryVerified(j.state))))
			if !unresolved {
				unresolved = j.setInterlock(false) != nil
			}
			j.state.PowerCycleRequired = unresolved
		}
		j.state.Result = result
		j.state.FirmwareIssue = issue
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
		case sidereal && j.state.ZeroAttempted[mount.RA] && !j.state.ZeroAck[mount.DEC]:
			j.state.Phase = "fault"
			j.state.Reason = "tracking_zero_unconfirmed"
		case result.Attempted && (!result.StartAck || !result.RA || !result.DEC):
			j.state.Phase = "fault"
			j.state.Reason = "unconfirmed"
		case sidereal && result.Attempted && !stationaryVerified(j.state) && !result.SampleFault && result.TimeoutReason != "START_timeout":
			j.state.Phase = "fault"
			j.state.Reason = "recheck_failed"
		case sidereal && result.TimeoutReason == "START_timeout":
			j.state.Phase = "fault"
			j.state.Reason = "start_timeout"
		case result.SampleFault:
			j.state.Phase = "fault"
			j.state.Reason = "sample_failed"
		case j.state.PowerCycleRequired:
			j.state.Phase = "fault"
			j.state.Reason = "unconfirmed"
		case result.Attempted:
			j.state.Phase = "done"
		default:
			j.state.Phase = "locked"
		}
		j.report("finish")
		j.run = nil
		close(run.done)
	}()
	dev, err := s.jog.open(ctx)
	if err != nil {
		return
	}
	closeMotion := func() {
		if frames == nil {
			dev.Close()
			frames = append([]mount.JogFrame{}, dev.Frames()...)
		}
	}
	defer closeMotion()
	for _, axis := range []mount.Axis{mount.RA, mount.DEC} {
		if ctx.Err() != nil {
			return
		}
		start := s.now()
		v, err := dev.Version(ctx, axis)
		if err != nil {
			issue = firmwareIssue(axis, s.now().Sub(start), err)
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
	if sidereal {
		if reason = s.sendTrackingZeros(ctx, dev); reason != "" {
			return
		}
		s.mu.Lock()
		if ctx.Err() != nil || s.jog.state.Phase != "zeroing" {
			s.mu.Unlock()
			return
		}
		s.jog.state.Phase = "checking"
		s.mu.Unlock()
	} else {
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
	s.jog.report("ready")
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
	if s.jog.setInterlock != nil {
		if err := s.jog.setInterlock(true); err != nil {
			reason = "interlock_failed"
			return
		}
		interlockSet = true
	}
	s.mu.Lock()
	s.expireJogLocked(s.now())
	allowed = s.jog.state.Phase == "starting"
	s.mu.Unlock()
	if !allowed {
		return
	}
	reason = "link"
	started := func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.jog.state.Phase == "starting" {
			s.jog.state.Phase = "held"
			if sidereal {
				s.jog.state.Phase = "tracking"
			}
			s.jog.report("started")
		}
	}
	if sidereal {
		st := s.JogStatus()
		trial := mount.SiderealTrial{Seconds: seconds, Profile: st.RateProfile, Generation: st.TransactionGeneration}
		trial.Progress = func(snapshot mount.JogResult) {
			s.mu.Lock()
			defer s.mu.Unlock()
			if snapshot.ZeroMS != 0 && s.jog.state.Phase != "stopping" {
				reason := "limit"
				if snapshot.SampleFault {
					reason = "sample_failed"
				} else if snapshot.TimeoutReason == "START_timeout" {
					reason = "start_timeout"
				} else if snapshot.CommandIntervalMS < mount.SiderealLimit(seconds).Milliseconds() {
					reason = "interrupt"
				}
				s.haltJogLocked(reason)
			}
			if s.jog.state.Phase == "tracking" || s.jog.state.Phase == "stopping" {
				s.jog.state.Result = snapshot
				s.jog.report("tracking_telemetry")
			}
		}
		result = dev.SiderealNorth(trial, run.stop, started)
		// The driver can initiate shutdown before the supervisor sees a fault.
		if result.ZeroMS > 0 {
			s.mu.Lock()
			st := &s.jog.state
			if st.StopRequestedAt == 0 || st.StopRequestedAt > result.ZeroMS {
				st.StopRequestedAt = result.ZeroMS
			}
			s.mu.Unlock()
		}
	} else {
		result = dev.Jog(axis, dir == "ra+" || dir == "dec+", rate, run.stop, started)
	}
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
	// The independent socket deadline can win the race with the watchdog.
	limit := mount.JogLimit
	if sidereal {
		limit = mount.SiderealLimit(seconds)
	}
	if result.CommandIntervalMS >= limit.Milliseconds() {
		reason = "limit"
	}
	s.haltJogLocked(reason)
	post, cancelPost := context.WithCancel(context.Background())
	defer cancelPost()
	run.cancel = cancelPost
	s.jog.state.Phase = "measuring"
	s.jog.state.Result = result
	s.mu.Unlock()
	if sidereal {
		if result.PositionStreamUncertain || result.TimeoutReason == "START_timeout" {
			s.finishVerification("unavailable", s.now())
			return
		}
		s.verifySiderealStop(post, run, dev, closeMotion)
	} else {
		read, cancel := context.WithTimeout(post, 6*time.Second)
		defer cancel()
		s.readPositions(read, dev, afterZero, axis)
	}
}

// A missing or changed post-stop count locks out another motion test.
// A stable pair is only an encoder observation. Physical state stays UNKNOWN.
func stableRecheck(st JogState) bool {
	for i, after := range st.After {
		if after == nil || st.FollowUp[i] == nil || after.Count != st.FollowUp[i].Count {
			return false
		}
	}
	return true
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
	if reason := s.sendTrackingZeros(ctx, dev); reason != "" {
		return reason
	}
	return s.sampleTrackingStop(ctx, run, dev)
}

func (s *Supervisor) sendTrackingZeros(ctx context.Context, dev mount.JogDevice) string {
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
	return ""
}

func (s *Supervisor) sampleTrackingStop(ctx context.Context, run *jogRun, dev mount.JogDevice) string {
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
	case <-run.recheck:
	}
	if !s.readPositions(ctx, dev, followUp, mount.RA) {
		return "position_failed"
	}
	s.mu.Lock()
	s.jog.state.StopVerificationCompletedAt = s.now().UnixMilli()
	s.mu.Unlock()
	return "sampled"
}
