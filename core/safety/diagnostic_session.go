package safety

import (
	"context"
	"errors"
	"time"

	"astrocontroller/core/mount"
)

type diagnosticSession struct {
	report          *Diagnostics
	open            OpenDiagnostics
	wait            func(context.Context, time.Duration) bool
	publish         func(Diagnostics)
	onRead          func(DiagnosticRead)
	link            mount.DiagnosticProbe
	first           [2]*uint32
	samples         []int64
	lastTX          time.Time
	started         time.Time
	recoveryStarted time.Time
}

func diagnosticWait(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return ctx.Err() == nil
	}
}

func (s *diagnosticSession) disconnect() {
	if s.link != nil {
		s.link.Close()
		s.link = nil
	}
}

func dialDiagnostic(ctx context.Context, open OpenDiagnostics) (mount.DiagnosticProbe, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	dial, cancel := context.WithTimeout(ctx, diagnosticsDialTimeout)
	defer cancel()
	link, err := open(dial)
	if err == nil {
		err = dial.Err()
	}
	if err != nil {
		if link != nil {
			link.Close()
		}
		return nil, err
	}
	if link == nil {
		return nil, errors.New("missing diagnostic connection")
	}
	return link, nil
}

func (s *diagnosticSession) connect(ctx context.Context) error {
	link, err := dialDiagnostic(ctx, s.open)
	if err != nil {
		return err
	}
	s.link = link
	s.report.ConnectionGeneration++
	return nil
}

func (s *diagnosticSession) update() {
	s.report.DurationMS = time.Since(s.started).Milliseconds()
	if !s.recoveryStarted.IsZero() {
		s.report.RecoveryDurationMS = time.Since(s.recoveryStarted).Milliseconds()
	}
	s.publish(*s.report)
}

func (s *diagnosticSession) run(ctx context.Context) string {
	s.started = time.Now()
	defer func() { s.report.DurationMS = time.Since(s.started).Milliseconds() }()
	defer s.disconnect()
	if err := s.connect(ctx); err != nil {
		if ctx.Err() != nil {
			return "cancelled"
		}
		s.report.LastError = err.Error()
		return "connect_failed"
	}
	d := s.report
	for round := 1; round <= d.Rounds; round++ {
		start := time.Now()
		for axis, name := range []string{"RA", "DEC"} {
			if d.Axes != "both" && d.Axes != name {
				continue
			}
			if ctx.Err() != nil {
				return "cancelled"
			}
			d.Queries++
			row := s.read(ctx, mount.Axis(axis), round, "query", 0, 0)
			if row.Status == "timeout" {
				d.OriginalHardTimeouts++
			}
			switch {
			case row.Delta != 0:
				s.account(row)
				return "encoder_motion"
			case ctx.Err() != nil || row.Status == "cancelled":
				s.account(row)
				return "cancelled"
			case row.Count == nil:
				s.update()
				var outcome string
				row, outcome = s.recover(ctx, mount.Axis(axis), round, row)
				s.account(row)
				if outcome != "recovered" {
					return outcome
				}
			default:
				s.account(row)
			}
			s.update()
		}
		if round < d.Rounds && !s.wait(ctx, max(0, time.Duration(d.Interval)*time.Millisecond-time.Since(start))) {
			return "cancelled"
		}
	}
	return "completed"
}

func (s *diagnosticSession) read(ctx context.Context, axis mount.Axis, round int, kind string, event, attempt int) mount.ProbeRow {
	d := s.report
	row := s.link.ProbePosition(ctx, axis, time.Duration(d.TimeoutMS)*time.Millisecond)
	if row.Axis == "" {
		row.Axis = [2]string{"RA", "DEC"}[axis]
	}
	if !row.Sent.IsZero() {
		if !s.lastTX.IsZero() {
			row.IntervalMS = row.Sent.Sub(s.lastTX).Milliseconds()
		}
		s.lastTX = row.Sent
	}
	if row.Count != nil {
		if s.first[axis] == nil {
			baseline := *row.Count
			s.first[axis] = &baseline
		}
		row.Delta = (int(*row.Count)-int(*s.first[axis])+(1<<23))&0xffffff - (1 << 23)
	}
	record := DiagnosticRead{ProbeRow: row, ConnectionGeneration: d.ConnectionGeneration, LogicalQuery: d.Queries,
		Round: round, Kind: kind, Event: event, Attempt: attempt}
	d.Rows = append(d.Rows, record)
	if s.onRead != nil {
		s.onRead(record)
	}
	return row
}

// Outcomes count each logical read once. The raw rows are independent of
// these totals and preserve failures even when a retest succeeds.
func (s *diagnosticSession) account(row mount.ProbeRow) {
	d := s.report
	d.LastRTT, d.LastStatus = row.RTT, row.Status
	if row.Status != "ok" {
		d.LastError = row.Status
	}
	if row.Remainder != "" || (row.Echo != "" && row.RX == "") {
		d.Partial++
	}
	if row.Status == "timeout" {
		d.NoReply++
	}
	if row.Timeout {
		d.Timeouts++
	}
	if row.Status == "late" {
		d.Late++
	}
	if row.Status == "ok" {
		d.OK++
	}
	if row.Count != nil {
		s.samples = append(s.samples, row.RTT)
		d.Complete++
		if row.RTT > 100 {
			d.High++
		}
		d.RTT = diagnosticStats(s.samples)
	}
	n := float64(d.Queries)
	d.CompleteRate = float64(d.Complete) / n
	d.SuccessRate = float64(d.OK) / n
	d.TimeoutRate = float64(d.Timeouts) / n
	d.LateRate = float64(d.Late) / n
}

func (s *diagnosticSession) recover(ctx context.Context, axis mount.Axis, round int, original mount.ProbeRow) (row mount.ProbeRow, outcome string) {
	d := s.report
	d.LastError = original.Status
	row = original
	start := time.Now()
	s.recoveryStarted = start
	event := DiagnosticRecovery{ID: len(d.RecoveryEvents) + 1, LogicalQuery: d.Queries, Trigger: original.Status, StartedAt: start.UnixMilli()}
	defer func() {
		s.recoveryStarted = time.Time{}
		event.Outcome = outcome
		event.DurationMS = time.Since(start).Milliseconds()
		d.RecoveryEvents = append(d.RecoveryEvents, event)
		d.RecoveryDurationMS = event.DurationMS
		d.RecoveryStatus = outcome
		if outcome == "recovered" {
			d.Recovered++
		}
	}()
	for i, delay := range reconnectBackoff {
		s.disconnect()
		attempt := DiagnosticAttempt{Number: i + 1, BackoffMS: delay.Milliseconds(), StartedAt: time.Now().UnixMilli()}
		d.RecoveryAttempt = i + 1
		outcome, row = s.reconnect(ctx, axis, round, event.ID, &attempt, delay)
		event.Attempts = append(event.Attempts, attempt)
		if outcome != "retry" {
			return rowIfObserved(row, original), outcome
		}
	}
	return rowIfObserved(row, original), "recovery_exhausted"
}

func rowIfObserved(row, original mount.ProbeRow) mount.ProbeRow {
	if row.Status != "" {
		return row
	}
	return original
}

func (s *diagnosticSession) reconnect(ctx context.Context, axis mount.Axis, round, event int, attempt *DiagnosticAttempt, delay time.Duration) (outcome string, row mount.ProbeRow) {
	d := s.report
	begin := time.Now()
	defer func() { attempt.DurationMS = time.Since(begin).Milliseconds() }()
	d.RecoveryStatus = "backoff"
	s.update()
	if !s.wait(ctx, delay) {
		attempt.Outcome = "cancelled"
		return "cancelled", row
	}
	d.RecoveryStatus = "connecting"
	s.update()
	if ctx.Err() != nil {
		attempt.Outcome = "cancelled"
		return "cancelled", row
	}
	d.ReconnectAttempts++
	if err := s.connect(ctx); err != nil {
		attempt.Outcome = "dial_failed"
		attempt.Error = err.Error()
		if ctx.Err() != nil {
			attempt.Outcome = "cancelled"
			return "cancelled", row
		}
		return "retry", row
	}
	attempt.ConnectionGeneration = d.ConnectionGeneration
	d.RecoveryStatus = "validating"
	s.update()
	for _, controller := range []mount.Axis{mount.RA, mount.DEC} {
		if ctx.Err() != nil {
			attempt.Outcome = "cancelled"
			return "cancelled", row
		}
		check := s.read(ctx, controller, round, "validation", event, attempt.Number)
		if check.Delta != 0 {
			attempt.Outcome = "encoder_motion"
			return "encoder_motion", row
		}
		if ctx.Err() != nil || check.Status == "cancelled" {
			attempt.Outcome = "cancelled"
			return "cancelled", row
		}
		if check.Count == nil {
			attempt.Outcome = "validation_failed"
			attempt.Error = check.Status
			return "retry", row
		}
	}
	if ctx.Err() != nil {
		attempt.Outcome = "cancelled"
		return "cancelled", row
	}
	d.RecoveryStatus = "retesting"
	s.update()
	if ctx.Err() != nil {
		attempt.Outcome = "cancelled"
		return "cancelled", row
	}
	d.Retests++
	row = s.read(ctx, axis, round, "retest", event, attempt.Number)
	switch {
	case row.Delta != 0:
		attempt.Outcome = "encoder_motion"
		return "encoder_motion", row
	case ctx.Err() != nil || row.Status == "cancelled":
		attempt.Outcome = "cancelled"
		return "cancelled", row
	case row.Count == nil:
		attempt.Outcome = "retest_failed"
		attempt.Error = row.Status
		return "retry", row
	default:
		attempt.Outcome = "recovered"
		d.RetestReplies++
		return "recovered", row
	}
}
