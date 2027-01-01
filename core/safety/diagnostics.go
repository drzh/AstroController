package safety

import (
	"context"
	"time"

	"astrocontroller/core/mount"
)

type OpenDiagnostics func(context.Context) (mount.DiagnosticProbe, error)

const diagnosticsDialTimeout = 3 * time.Second

var reconnectBackoff = [...]time.Duration{
	500 * time.Millisecond, time.Second, 2 * time.Second, 4 * time.Second, 5 * time.Second,
}

type DiagnosticOptions struct {
	Rounds    int    `json:"rounds"`
	Interval  int    `json:"intervalMs"`
	Axes      string `json:"axes"`
	TimeoutMS int    `json:"timeoutMs,omitempty"`
}

type Diagnostics struct {
	DiagnosticOptions
	Schema               int                  `json:"schemaVersion"`
	DurationMS           int64                `json:"durationMs"`
	CompleteRate         float64              `json:"completeRate"`
	Complete             int                  `json:"completeReplies"`
	NoReply              int                  `json:"noReplyCount"`
	High                 int                  `json:"highLatencyCount"`
	Partial              int                  `json:"partialCount"`
	LastRTT              int64                `json:"lastRttMs"`
	LastStatus           string               `json:"lastStatus"`
	LastError            string               `json:"lastError,omitempty"`
	RTT                  DiagnosticRTT        `json:"rtt"`
	Total                int                  `json:"total"`
	Queries              int                  `json:"queries"`
	OK                   int                  `json:"ok"`
	Late                 int                  `json:"late"`
	Timeouts             int                  `json:"timeouts"`
	SuccessRate          float64              `json:"successRate"`
	TimeoutRate          float64              `json:"timeoutRate"`
	LateRate             float64              `json:"lateRate"`
	ConnectionGeneration int                  `json:"connectionGeneration"`
	RecoveryStatus       string               `json:"recoveryStatus,omitempty"`
	RecoveryAttempt      int                  `json:"recoveryAttempt"`
	RecoveryDurationMS   int64                `json:"recoveryDurationMs"`
	Recovered            int                  `json:"recoveredEvents"`
	ReconnectAttempts    int                  `json:"reconnectAttempts"`
	OriginalHardTimeouts int                  `json:"originalHardTimeouts"`
	Retests              int                  `json:"retests"`
	RetestReplies        int                  `json:"retestReplies"`
	Rows                 []DiagnosticRead     `json:"rows,omitempty"`
	RecoveryEvents       []DiagnosticRecovery `json:"recoveryEvents,omitempty"`
}

type DiagnosticRead struct {
	mount.ProbeRow
	ConnectionGeneration int    `json:"connectionGeneration"`
	LogicalQuery         int    `json:"logicalQuery"`
	Round                int    `json:"round"`
	Kind                 string `json:"kind"`
	Event                int    `json:"recoveryEvent,omitempty"`
	Attempt              int    `json:"recoveryAttempt,omitempty"`
}

type DiagnosticRecovery struct {
	ID           int                 `json:"id"`
	LogicalQuery int                 `json:"logicalQuery"`
	Trigger      string              `json:"trigger"`
	StartedAt    int64               `json:"startedAt"`
	DurationMS   int64               `json:"durationMs"`
	Outcome      string              `json:"outcome"`
	Attempts     []DiagnosticAttempt `json:"attempts"`
}

type DiagnosticAttempt struct {
	Number               int    `json:"number"`
	BackoffMS            int64  `json:"backoffMs"`
	StartedAt            int64  `json:"startedAt"`
	DurationMS           int64  `json:"durationMs"`
	ConnectionGeneration int    `json:"connectionGeneration,omitempty"`
	Outcome              string `json:"outcome"`
	Error                string `json:"error,omitempty"`
}

func (o DiagnosticOptions) valid() bool {
	return (o.TimeoutMS == 0 || mount.ValidDiagnosticTimeout(o.TimeoutMS)) &&
		(o.Rounds == 100 || o.Rounds == 300 || o.Rounds == 1000 || o.Rounds == 3000) &&
		(o.Interval == 500 || o.Interval == 1000 || o.Interval == 2000) &&
		(o.Axes == "RA" || o.Axes == "DEC" || o.Axes == "both")
}

// Configure before the server serves a session. A diagnostic connector has
// no access to version writes, jog, tracking or stop commands.
func (s *Supervisor) ConfigureDiagnostics(open OpenDiagnostics) {
	s.jog.openDiagnostics = open
}

func (s *Supervisor) beginDiagnostics(in JogInput, now time.Time) error {
	j := s.jog
	if j.openDiagnostics == nil || j.run != nil || j.state.Phase == "fault" || j.state.PowerCycleRequired || !in.DiagnosticOptions.valid() ||
		!in.Stationary || !in.TrackingOff || !in.Exclusive || in.Rate != 0 || in.Direction != "" || in.Seconds != 0 || in.RateProfile != "" || in.AcceptMotion || in.AcceptSidereal || in.AcceptTrackingZero {
		return ErrJog
	}
	d := Diagnostics{Schema: 3, DiagnosticOptions: in.DiagnosticOptions, Total: in.Rounds}
	if d.TimeoutMS == 0 {
		d.TimeoutMS = mount.DiagnosticDefaultMS
	}
	if in.Axes == "both" {
		d.Total *= 2
	}
	// Budget each logical read for at most one five-attempt recovery event.
	// Per-operation deadlines apply independently of this outer limit.
	readLimit := time.Duration(d.TimeoutMS) * time.Millisecond
	perRead := readLimit + time.Duration(len(reconnectBackoff))*(diagnosticsDialTimeout+3*readLimit)
	for _, delay := range reconnectBackoff {
		perRead += delay
	}
	budget := time.Duration(d.Total)*perRead + time.Duration(d.Rounds*d.Interval)*time.Millisecond + diagnosticsDialTimeout
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	run := &jogRun{cancel: cancel, stop: make(chan struct{}), done: make(chan struct{})}
	j.run = run
	initial := d
	j.state = JogState{Generation: j.state.Generation + 1, Phase: "diagnosing", Motion: "UNKNOWN", ArmedAt: now.UnixMilli(), Diagnostics: &initial}
	j.monitor = communicationMonitor{}
	j.report("begin")
	go s.diagnosticWorker(ctx, run, d)
	return nil
}

func (s *Supervisor) diagnosticWorker(ctx context.Context, run *jogRun, d Diagnostics) {
	diagnostic := diagnosticSession{
		report: &d, open: s.jog.openDiagnostics, wait: diagnosticWait, onRead: func(row DiagnosticRead) {
			s.mu.Lock()
			s.jog.monitor.queried(row.RXAt, row.RTT, row.Status)
			s.mu.Unlock()
			if s.jog.reportDiagnostic != nil {
				s.jog.reportDiagnostic(row)
			}
		},
		publish: func(progress Diagnostics) {
			progress.Rows, progress.RecoveryEvents = nil, nil
			s.mu.Lock()
			previous := s.jog.state.Diagnostics
			s.jog.state.Diagnostics = &progress
			if previous.RecoveryStatus != progress.RecoveryStatus || previous.RecoveryAttempt != progress.RecoveryAttempt {
				s.jog.report("recovery_progress")
			} else {
				h := s.jog.monitor.snapshot(s.jog.state, s.now())
				s.jog.state.Health = &h
			}
			s.mu.Unlock()
		},
	}
	reason := diagnostic.run(ctx)
	run.cancel()
	s.mu.Lock()
	defer s.mu.Unlock()
	j := s.jog
	j.state.Diagnostics = &d
	j.state.Phase = "done"
	if reason == "encoder_motion" {
		j.state.Phase = "fault"
		j.state.PowerCycleRequired = true
		if j.setInterlock != nil {
			_ = j.setInterlock(true)
		}
	}
	j.state.Reason = reason
	j.state.Generation++
	j.report("finish")
	j.run = nil
	close(run.done)
}
