package safety

import (
	"astrocontroller/core/mount"
	"context"
	"time"
)

type DiagnosticOptions struct {
	Rounds    int    `json:"rounds"`
	Interval  int    `json:"intervalMs"`
	Axes      string `json:"axes"`
	TimeoutMS int    `json:"timeoutMs,omitempty"`
}
type Diagnostics struct {
	DiagnosticOptions
	Schema       int              `json:"schemaVersion"`
	DurationMS   int64            `json:"durationMs"`
	CompleteRate float64          `json:"completeRate"`
	Complete     int              `json:"completeReplies"`
	NoReply      int              `json:"noReplyCount"`
	High         int              `json:"highLatencyCount"`
	Partial      int              `json:"partialCount"`
	LastRTT      int64            `json:"lastRttMs"`
	LastStatus   string           `json:"lastStatus"`
	LastError    string           `json:"lastError,omitempty"`
	RTT          DiagnosticRTT    `json:"rtt"`
	Total        int              `json:"total"`
	Queries      int              `json:"queries"`
	OK           int              `json:"ok"`
	Late         int              `json:"late"`
	Timeouts     int              `json:"timeouts"`
	SuccessRate  float64          `json:"successRate"`
	TimeoutRate  float64          `json:"timeoutRate"`
	LateRate     float64          `json:"lateRate"`
	Rows         []mount.ProbeRow `json:"rows,omitempty"`
}

func (o DiagnosticOptions) valid() bool {
	return (o.TimeoutMS == 0 || mount.ValidDiagnosticTimeout(o.TimeoutMS)) && (o.Rounds == 100 || o.Rounds == 300 || o.Rounds == 1000) && (o.Interval == 500 || o.Interval == 1000 || o.Interval == 2000) && (o.Axes == "RA" || o.Axes == "DEC" || o.Axes == "both")
}

func (s *Supervisor) beginDiagnostics(in JogInput, now time.Time) error {
	j := s.jog
	if j.run != nil || j.state.Phase == "fault" || j.state.PowerCycleRequired || !in.DiagnosticOptions.valid() ||
		!in.Stationary || !in.TrackingOff || !in.Exclusive || in.Rate != 0 || in.Direction != "" || in.Seconds != 0 || in.RateProfile != "" || in.AcceptMotion || in.AcceptSidereal || in.AcceptTrackingZero {
		return ErrJog
	}
	d := Diagnostics{Schema: 2, DiagnosticOptions: in.DiagnosticOptions, Total: in.Rounds}
	if d.TimeoutMS == 0 {
		d.TimeoutMS = mount.DiagnosticDefaultMS
	}
	if in.Axes == "both" {
		d.Total *= 2
	}
	budget := max(time.Duration(d.Rounds*d.Interval), time.Duration(d.Total*d.TimeoutMS))*time.Millisecond + 5*time.Second
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	run := &jogRun{cancel: cancel, stop: make(chan struct{}), done: make(chan struct{})}
	j.run = run
	initial := d
	j.state = JogState{Generation: j.state.Generation + 1, Phase: "diagnosing", Motion: "UNKNOWN", ArmedAt: now.UnixMilli(), Diagnostics: &initial}
	go s.diagnosticWorker(ctx, run, d)
	return nil
}

func (s *Supervisor) diagnosticWorker(ctx context.Context, run *jogRun, d Diagnostics) {
	reason := "connect_failed"
	defer func() {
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
		j.run = nil
		close(run.done)
	}()
	dial, cancel := context.WithTimeout(ctx, 3*time.Second)
	dev, err := s.jog.open(dial)
	cancel()
	if err != nil {
		return
	}
	defer dev.Close()
	probe, ok := dev.(mount.PositionProbe)
	if !ok {
		return
	}
	reason = runDiagnostics(ctx, probe, &d, func(progress Diagnostics) {
		progress.Rows = nil
		s.mu.Lock()
		s.jog.state.Diagnostics = &progress
		s.mu.Unlock()
	})
}

func runDiagnostics(ctx context.Context, probe mount.PositionProbe, d *Diagnostics, progress func(Diagnostics)) string {
	var baseline [2]*uint32
	var lastTX time.Time
	var samples []int64
	began := time.Now()
	defer func() { d.DurationMS = time.Since(began).Milliseconds() }()
	for n := 0; n < d.Rounds; n++ {
		start := time.Now()
		for axis, name := range []string{"RA", "DEC"} {
			if d.Axes != "both" && d.Axes != name {
				continue
			}
			if ctx.Err() != nil {
				return "cancelled"
			}
			row := probe.ProbePosition(ctx, mount.Axis(axis), time.Duration(d.TimeoutMS)*time.Millisecond)
			if !row.Sent.IsZero() {
				if !lastTX.IsZero() {
					row.IntervalMS = row.Sent.Sub(lastTX).Milliseconds()
				}
				lastTX = row.Sent
			}
			if row.Remainder != "" || (row.Echo != "" && row.RX == "") {
				d.Partial++
			}
			d.LastRTT, d.LastStatus = row.RTT, row.Status
			if row.Status != "ok" {
				d.LastError = row.Status
			}
			if row.Status == "timeout" {
				d.NoReply++
			}
			if row.Count != nil {
				samples = append(samples, row.RTT)
				d.Complete++
				if row.RTT > 100 {
					d.High++
				}
				d.RTT = diagnosticStats(samples)
			}
			d.DurationMS = time.Since(began).Milliseconds()
			if row.Count != nil {
				if baseline[axis] == nil {
					baseline[axis] = row.Count
				}
				row.Delta = (int(*row.Count)-int(*baseline[axis])+(1<<23))&0xffffff - (1 << 23)
			}
			d.Rows = append(d.Rows, row)
			d.Queries++
			d.CompleteRate = float64(d.Complete) / float64(d.Queries)
			if row.Timeout {
				d.Timeouts++
			}
			if row.Status == "late" {
				d.Late++
			}
			if row.Status == "ok" {
				d.OK++
			}
			d.SuccessRate = float64(d.OK) / float64(d.Queries)
			d.TimeoutRate = float64(d.Timeouts) / float64(d.Queries)
			d.LateRate = float64(d.Late) / float64(d.Queries)
			if row.Delta != 0 {
				return "encoder_motion"
			}
			if row.Status != "ok" && row.Status != "late" {
				return row.Status
			}
			progress(*d)
		}
		if n+1 < d.Rounds {
			timer := time.NewTimer(max(0, time.Duration(d.Interval)*time.Millisecond-time.Since(start)))
			select {
			case <-ctx.Done():
				timer.Stop()
				return "cancelled"
			case <-timer.C:
			}
		}
	}
	return "completed"
}
