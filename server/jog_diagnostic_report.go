package server

import (
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"astrocontroller/core/safety"
)

type diagnosticReport struct {
	*safety.Diagnostics
	Scenario string `json:"scenario"`
	Version  string `json:"appVersion"`
	Source   string `json:"source"`
	ArmedAt  int64  `json:"armedAt"`
	Reason   string `json:"reason"`
}

// Only a completed round has immutable rows. The caller has already
// authenticated the active Jog WebSocket session.
func (x *inspection) diagnosticExport(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		fail(w, 405, "method")
		return
	}
	at, err := strconv.ParseInt(r.URL.Query().Get("armedAt"), 10, 64)
	format := r.URL.Query().Get("format")
	if err != nil || (format != "json" && format != "csv") {
		fail(w, 400, "invalid_report")
		return
	}
	st := x.jog.JogStatus()
	if st.Diagnostics == nil || st.ArmedAt != at || (st.Phase != "done" && st.Phase != "fault") {
		fail(w, 404, "no_diagnostic_report")
		return
	}
	report := diagnosticReport{Diagnostics: st.Diagnostics, Scenario: "communication_diagnostics", Version: Version,
		Source: "skyportal", ArmedAt: at, Reason: st.Reason}
	if x.jogSimulation {
		report.Source = "simulation"
	}
	if format == "csv" {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		_ = writeDiagnosticCSV(w, report)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(report)
}

func writeDiagnosticCSV(w io.Writer, d diagnosticReport) error {
	out := csv.NewWriter(w)
	columns := []string{"recordType", "schemaVersion", "source", "armedAt", "round", "logicalQuery", "connectionGeneration", "recoveryEvent", "recoveryAttempt", "axis", "status", "txAt", "echoAt", "rxAt", "tx", "echo", "rx", "rttMs", "echoDelayMs", "actualIntervalMs", "timeout", "count", "deltaCounts", "remainingHex", "readError", "durationMs", "backoffMs", "originalHardTimeouts", "retests", "retestReplies", "reconnectAttempts", "trigger", "completedReplies", "queries", "appVersion", "timeoutMs"}
	if err := out.Write(columns); err != nil {
		return err
	}
	record := func(kind string, fields map[string]string) error {
		row := make([]string, len(columns))
		row[0], row[1], row[2], row[3] = safeCSVText(kind), strconv.Itoa(d.Schema), safeCSVText(d.Source), strconv.FormatInt(d.ArmedAt, 10)
		for i, key := range columns[4:] {
			row[i+4] = safeCSVText(fields[key])
		}
		return out.Write(row)
	}
	num := strconv.Itoa
	ms := func(v int64) string { return strconv.FormatInt(v, 10) }
	if err := record("summary", map[string]string{
		"status": d.Reason, "durationMs": ms(d.DurationMS), "originalHardTimeouts": num(d.OriginalHardTimeouts), "retests": num(d.Retests),
		"retestReplies": num(d.RetestReplies), "reconnectAttempts": num(d.ReconnectAttempts), "queries": num(d.Queries),
		"completedReplies": num(d.Complete), "appVersion": d.Version, "timeoutMs": num(d.TimeoutMS),
	}); err != nil {
		return err
	}
	for _, q := range d.Rows {
		count := ""
		if q.Count != nil {
			count = strconv.FormatUint(uint64(*q.Count), 10)
		}
		if err := record(q.Kind, map[string]string{
			"round": num(q.Round), "logicalQuery": num(q.LogicalQuery), "connectionGeneration": num(q.ConnectionGeneration),
			"recoveryEvent": num(q.Event), "recoveryAttempt": num(q.Attempt), "axis": q.Axis, "status": q.Status,
			"txAt": ms(q.TxAt), "echoAt": ms(q.EchoAt), "rxAt": ms(q.RXAt), "tx": q.Tx, "echo": q.Echo, "rx": q.RX, "rttMs": ms(q.RTT),
			"echoDelayMs": ms(q.EchoMS), "actualIntervalMs": ms(q.IntervalMS), "timeout": strconv.FormatBool(q.Timeout), "count": count,
			"deltaCounts": num(q.Delta), "remainingHex": q.Remainder, "readError": q.Error,
		}); err != nil {
			return err
		}
	}
	for _, event := range d.RecoveryEvents {
		if err := record("recovery", map[string]string{"recoveryEvent": num(event.ID), "logicalQuery": num(event.LogicalQuery),
			"txAt": ms(event.StartedAt), "status": event.Outcome, "durationMs": ms(event.DurationMS), "trigger": event.Trigger,
		}); err != nil {
			return err
		}
		for _, attempt := range event.Attempts {
			if err := record("reconnect", map[string]string{"recoveryEvent": num(event.ID), "logicalQuery": num(event.LogicalQuery),
				"recoveryAttempt": num(attempt.Number), "connectionGeneration": num(attempt.ConnectionGeneration),
				"txAt": ms(attempt.StartedAt), "status": attempt.Outcome, "durationMs": ms(attempt.DurationMS),
				"backoffMs": ms(attempt.BackoffMS), "readError": attempt.Error,
			}); err != nil {
				return err
			}
		}
	}
	out.Flush()
	return out.Error()
}

// Imported text stays inert when a CSV is opened by a spreadsheet.
func safeCSVText(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" || !strings.ContainsRune("=+-@", rune(trimmed[0])) {
		return value
	}
	if _, err := strconv.ParseFloat(trimmed, 64); err == nil {
		return value
	}
	return "'" + value
}
