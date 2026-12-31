package safety

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"astrocontroller/core/mount"
)

type scriptProbe struct {
	t      *testing.T
	script []string
	calls  []mount.Axis
	closed int
}

func (p *scriptProbe) ProbePosition(_ context.Context, axis mount.Axis, limit time.Duration) mount.ProbeRow {
	p.t.Helper()
	if p.closed != 0 || limit != 5*time.Second {
		p.t.Fatalf("closed=%d timeout=%s", p.closed, limit)
	}
	p.calls = append(p.calls, axis)
	state := "ok"
	if len(p.calls) <= len(p.script) {
		state = p.script[len(p.calls)-1]
	}
	row := mount.ProbeRow{Status: state, Sent: time.Now(), RTT: 30}
	if state == "timeout" {
		row.Timeout = true
		row.RTT = 5000
		row.Remainder = "3b0610"
	}
	if state == "ok" || state == "moved" {
		count := uint32(axis)
		if state == "moved" {
			count++
			row.Status = "ok"
		}
		row.Count = &count
	}
	return row
}

func (p *scriptProbe) Close() { p.closed++ }

func TestDiagnosticRecoveryAttempts(t *testing.T) {
	for _, tc := range []struct {
		name        string
		steps       [][]string
		attempts    int
		outcome     string
		validations int
	}{
		{"first", [][]string{{"timeout"}, {}}, 1, "completed", 2},
		{"fifth", [][]string{{"timeout"}, nil, nil, nil, nil, {}}, 5, "completed", 2},
		{"exhausted", [][]string{{"timeout"}, nil, nil, nil, nil, nil}, 5, "recovery_exhausted", 0},
		{"tcp_without_aux", [][]string{{"tcp_disconnected"}, {"ok", "invalid"}, {}}, 2, "completed", 4},
		{"failed_retest", [][]string{{"timeout"}, {"ok", "ok", "timeout"}, {}}, 2, "completed", 4},
		{"flapping", [][]string{{"timeout"}, {"ok", "ok", "timeout"}, {"ok", "ok", "timeout"}, {"ok", "ok", "timeout"}, {"ok", "ok", "timeout"}, {"ok", "ok", "timeout"}}, 5, "recovery_exhausted", 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := Diagnostics{DiagnosticOptions: DiagnosticOptions{Rounds: 2, Axes: "RA", TimeoutMS: 5000}, Total: 2}
			var waits []time.Duration
			var links []*scriptProbe
			opened := 0
			s := diagnosticSession{report: &d, publish: func(Diagnostics) {}, wait: func(_ context.Context, wait time.Duration) bool {
				if wait > 0 {
					waits = append(waits, wait)
				}
				return true
			}, open: func(ctx context.Context) (mount.DiagnosticProbe, error) {
				until, ok := ctx.Deadline()
				if !ok || time.Until(until) > 3*time.Second || time.Until(until) < 2*time.Second {
					t.Fatal(until)
				}
				for _, p := range links {
					if p.closed != 1 {
						t.Fatal("old socket left open")
					}
				}
				if opened >= len(tc.steps) {
					t.Fatal("unexpected dial")
				}
				step := tc.steps[opened]
				opened++
				if step == nil {
					return nil, errors.New("dial failed")
				}
				p := &scriptProbe{script: step, t: t}
				links = append(links, p)
				return p, nil
			}}
			if reason := s.run(t.Context()); reason != tc.outcome {
				t.Fatalf("got %s: %+v", reason, d)
			}
			if d.ReconnectAttempts != tc.attempts || !slices.Equal(waits, reconnectBackoff[:tc.attempts]) ||
				len(d.RecoveryEvents) != 1 || len(d.RecoveryEvents[0].Attempts) != tc.attempts ||
				opened != tc.attempts+1 || d.ConnectionGeneration != len(links) {
				t.Fatalf("%+v waits=%v", d, waits)
			}
			checks := 0
			for _, row := range d.Rows {
				if row.Kind == "validation" {
					checks++
				}
				if row.Kind == "retest" && (row.LogicalQuery != 1 || row.Round != 1 || row.ConnectionGeneration <= 1) {
					t.Fatal(row)
				}
			}
			if checks != tc.validations || (d.OriginalHardTimeouts != 1 && tc.name != "tcp_without_aux") {
				t.Fatal(d)
			}
			if tc.outcome == "completed" && (d.Queries != 2 || d.Complete != 2 || d.Recovered != 1 || d.RetestReplies != 1 ||
				!slices.Equal(links[len(links)-1].calls, []mount.Axis{mount.RA, mount.DEC, mount.RA, mount.RA})) {
				t.Fatal(d)
			}
			if tc.outcome != "completed" && (d.Queries != 1 || d.Complete != 0 || d.Recovered != 0) {
				t.Fatal(d)
			}
			for _, p := range links {
				if p.closed != 1 {
					t.Fatal("leaked or double-closed")
				}
			}
		})
	}
}

func TestDiagnosticCancelledInRecovery(t *testing.T) {
	for _, at := range []string{"backoff", "connecting", "validating", "retesting"} {
		t.Run(at, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			p := &scriptProbe{t: t, script: []string{"timeout"}}
			q := &scriptProbe{t: t}
			opened := 0
			d := Diagnostics{DiagnosticOptions: DiagnosticOptions{Rounds: 2, Axes: "RA", TimeoutMS: 5000}}
			s := diagnosticSession{report: &d, wait: diagnosticWait, publish: func(current Diagnostics) {
				if current.RecoveryStatus == at {
					cancel()
				}
			},
				open: func(ctx context.Context) (mount.DiagnosticProbe, error) {
					opened++
					if opened == 1 {
						return p, nil
					}
					if ctx.Err() != nil {
						return nil, ctx.Err()
					}
					return q, nil
				}}
			if reason := s.run(ctx); reason != "cancelled" || p.closed != 1 || !slices.Equal([]string{d.RecoveryEvents[0].Outcome, d.RecoveryEvents[0].Attempts[0].Outcome}, []string{"cancelled", "cancelled"}) {
				t.Fatal(reason, d)
			}
			expected := map[string]int{"backoff": 0, "connecting": 0, "validating": 0, "retesting": 2}[at]
			if len(q.calls) != expected || q.closed != opened-1 {
				t.Fatal(q, opened)
			}
		})
	}
}

func TestDiagnosticValidationDetectsMotion(t *testing.T) {
	p := &scriptProbe{t: t, script: []string{"ok", "timeout"}}
	q := &scriptProbe{t: t, script: []string{"moved"}}
	d := Diagnostics{DiagnosticOptions: DiagnosticOptions{Rounds: 2, Axes: "both", TimeoutMS: 5000}}
	opened := 0
	s := diagnosticSession{report: &d, wait: func(context.Context, time.Duration) bool { return true }, publish: func(Diagnostics) {},
		open: func(context.Context) (mount.DiagnosticProbe, error) {
			opened++
			if opened == 1 {
				return p, nil
			}
			return q, nil
		}}
	if got := s.run(t.Context()); got != "encoder_motion" || p.closed != 1 || q.closed != 1 || d.Retests != 0 || d.Rows[2].Delta != 1 || d.Complete != 1 {
		t.Fatal(got, d)
	}
}
