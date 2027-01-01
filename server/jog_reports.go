package server

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"astrocontroller/core/mount"
	"astrocontroller/core/safety"
)

const reportLimit = 64 << 20

var reportID = regexp.MustCompile(`^(?:[A-Z2-7]{26}|import-[a-f0-9]{64})$`)

type reportMeta struct {
	ID       string `json:"id"`
	Schema   int    `json:"schemaVersion"`
	At       int64  `json:"armedAt"`
	Scenario string `json:"scenario"`
	Version  string `json:"appVersion"`
	Source   string `json:"source"`
	Evidence string `json:"evidence"`
	Status   string `json:"status"`
	Profile  string `json:"rateProfile,omitempty"`
	Reason   string `json:"reason,omitempty"`
}

type journalEvent struct {
	Kind string      `json:"kind"`
	Data any         `json:"data,omitempty"`
	Meta *reportMeta `json:"meta,omitempty"`
}
type journalTask struct {
	meta  reportMeta
	event journalEvent
}
type reportProgress struct {
	ID     string `json:"id,omitempty"`
	Status string `json:"status,omitempty"`
}
type reportStore struct {
	dir        string
	mu         sync.Mutex
	pending    []journalTask
	worker     chan struct{}
	active     reportMeta
	progress   reportProgress
	imports    sync.Mutex
	simulation bool
	writeTask  func(journalTask) error
}

func newReportStore(dir string) *reportStore { return &reportStore{dir: dir} }

func jogScenario(st safety.JogState) string {
	switch {
	case st.Diagnostics != nil:
		return "communication_diagnostics"
	case st.Sidereal:
		return "sidereal_north"
	case st.TrackingZero:
		return "tracking_zero"
	default:
		return "jog_once"
	}
}

// This lock covers only enqueuing and progress. Disk operations belong to
// the writer goroutine, including when it cannot make forward progress.
func (s *reportStore) enqueue(event journalEvent, st *safety.JogState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if event.Kind == "begin" {
		source := "skyportal"
		evidence := "device_report"
		if s.simulation {
			source, evidence = "simulation", "simulation"
		}
		s.active = reportMeta{ID: rand.Text(), Schema: 1, At: st.ArmedAt, Scenario: jogScenario(*st), Version: Version,
			Source: source, Evidence: evidence, Status: "incomplete", Profile: st.RateProfile}
		s.progress = reportProgress{s.active.ID, "recording"}
	}
	if s.active.ID == "" {
		return
	}
	// Reserve space for begin and finish, including the complete trace.
	if len(s.pending) >= 16384 && event.Kind != "begin" && event.Kind != "finish" {
		s.progress.Status = "save_failed"
		return
	}
	s.pending = append(s.pending, journalTask{s.active, event})
	if event.Kind == "finish" {
		s.active = reportMeta{}
	}
	if s.worker == nil {
		s.worker = make(chan struct{})
		go s.write()
	}
}

func (s *reportStore) state(st safety.JogState, kind string) {
	s.enqueue(journalEvent{Kind: kind, Data: st}, &st)
}
func (s *reportStore) frame(frame mount.JogFrame) {
	s.enqueue(journalEvent{Kind: "aux", Data: frame}, nil)
}
func (s *reportStore) row(row safety.DiagnosticRead) {
	s.enqueue(journalEvent{Kind: "diagnostic_query", Data: row}, nil)
}
func (s *reportStore) status() reportProgress {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.progress
}
func (s *reportStore) flush() {
	s.mu.Lock()
	done := s.worker
	s.mu.Unlock()
	if done != nil {
		select {
		case <-done:
		case <-time.After(time.Second):
		}
	}
}

func (s *reportStore) write() {
	persist := s.persist
	if s.writeTask != nil {
		persist = s.writeTask
	}
	for {
		s.mu.Lock()
		if len(s.pending) == 0 {
			close(s.worker)
			s.worker = nil
			s.mu.Unlock()
			return
		}
		tasks := s.pending
		s.pending = nil
		s.mu.Unlock()
		for _, task := range tasks {
			err := persist(task)
			s.mu.Lock()
			if s.progress.ID == task.meta.ID {
				if err != nil {
					s.progress.Status = "save_failed"
				} else if task.event.Kind == "finish" && s.progress.Status != "save_failed" {
					s.progress.Status = "saved"
				}
			}
			s.mu.Unlock()
		}
	}
}

func (s *reportStore) persist(task journalTask) error {
	dir := filepath.Join(s.dir, task.meta.ID)
	if task.event.Kind == "begin" {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
		if err := reportJSON(filepath.Join(dir, "meta.json"), task.meta); err != nil {
			return err
		}
	}
	if task.event.Kind == "finish" {
		meta := task.meta
		st := task.event.Data.(safety.JogState)
		meta.Status, meta.Reason = st.Phase, st.Reason
		if st.Diagnostics != nil && st.Reason != "completed" {
			meta.Status = "fault"
		}
		if st.Reason == "cancelled" || ((st.Phase == "locked" || st.Reason == "closed") && !st.Result.Attempted) {
			meta.Status = "cancelled"
		}
		name := filepath.Join(dir, "report.json")
		if st.Diagnostics != nil {
			d := diagnosticReport{Diagnostics: st.Diagnostics, Scenario: meta.Scenario, Version: meta.Version,
				Source: meta.Source, ArmedAt: meta.At, Reason: st.Reason}
			if err := reportJSON(name, d); err != nil {
				return err
			}
		} else {
			report := describeJog(st)
			report.Source = meta.Source
			data := struct {
				jogReport
				Scenario string `json:"scenario"`
				Version  string `json:"appVersion"`
			}{report, meta.Scenario, meta.Version}
			if err := reportJSON(name, data); err != nil {
				return err
			}
		}
		return reportJSON(filepath.Join(dir, "meta.json"), meta)
	}
	log, err := os.OpenFile(filepath.Join(dir, "events.ndjson"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	if task.event.Kind == "begin" {
		task.event.Meta = &task.meta
	}
	err = json.NewEncoder(log).Encode(task.event)
	if err == nil {
		err = log.Sync()
	}
	return errors.Join(err, log.Close())
}

func reportJSON(name string, report any) error {
	return atomicReport(name, func(w io.Writer) error { return json.NewEncoder(w).Encode(report) })
}
func atomicReport(name string, write func(io.Writer) error) error {
	file, err := os.CreateTemp(filepath.Dir(name), ".report-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = write(file)
	if err == nil {
		err = file.Sync()
	}
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), name)
}

func (s *reportStore) metadata(id string) (reportMeta, error) {
	var meta reportMeta
	if !reportID.MatchString(id) {
		return meta, errors.New("invalid id")
	}
	dir := filepath.Join(s.dir, id)
	raw, err := os.ReadFile(filepath.Join(dir, "meta.json"))
	if err == nil && json.Unmarshal(raw, &meta) == nil && meta.ID == id && meta.Schema == 1 {
		return meta, nil
	}
	// An interrupted metadata update need not hide the durable journal.
	if f, err := os.Open(filepath.Join(dir, "events.ndjson")); err == nil {
		defer f.Close()
		scanner := bufio.NewScanner(f)
		if scanner.Scan() {
			var first struct {
				Meta *reportMeta `json:"meta"`
			}
			if json.Unmarshal(scanner.Bytes(), &first) == nil && first.Meta != nil && first.Meta.ID == id && first.Meta.Schema == 1 {
				first.Meta.Status = "incomplete"
				return *first.Meta, nil
			}
		}
	}
	return reportMeta{}, errors.New("invalid metadata")
}

func (s *reportStore) list() ([]reportMeta, int64, int, error) {
	entries, err := os.ReadDir(s.dir)
	out := []reportMeta{}
	if os.IsNotExist(err) {
		return out, 0, 0, nil
	}
	if err != nil {
		return nil, 0, 0, err
	}
	var size int64
	var damaged int
	for _, e := range entries {
		id := e.Name()
		if !e.IsDir() || !reportID.MatchString(id) {
			continue
		}
		for _, name := range []string{"meta.json", "events.ndjson", "report.json", "observation.json"} {
			if info, err := os.Stat(filepath.Join(s.dir, id, name)); err == nil {
				size += info.Size()
			}
		}
		meta, err := s.metadata(id)
		if err != nil {
			damaged++
			continue
		}
		if meta.Status != "incomplete" {
			if _, err := os.Stat(filepath.Join(s.dir, id, "report.json")); err != nil {
				meta.Status = "incomplete"
			}
		}
		out = append(out, meta)
	}
	slices.SortFunc(out, func(a, b reportMeta) int {
		if a.At > b.At {
			return -1
		}
		if a.At < b.At {
			return 1
		}
		return strings.Compare(a.ID, b.ID)
	})
	return out, size, damaged, nil
}

func classifyReport(raw []byte) (reportMeta, error) {
	var fields struct {
		Scenario string            `json:"scenario"`
		Version  string            `json:"appVersion"`
		Source   string            `json:"source"`
		Evidence string            `json:"evidence"`
		Status   string            `json:"status"`
		Phase    string            `json:"phase"`
		Reason   string            `json:"reason"`
		Profile  string            `json:"rateProfile"`
		At       int64             `json:"armedAt"`
		Result   json.RawMessage   `json:"result"`
		Trace    []json.RawMessage `json:"trace"`
		Rows     []json.RawMessage `json:"rows"`
	}
	if err := json.Unmarshal(raw, &fields); err != nil {
		return reportMeta{}, err
	}
	switch fields.Version {
	case "0.7.3", "0.7.4", "0.7.5", "0.7.6", "0.7.7", "0.7.8", "0.7.9", "0.8.0":
	default:
		return reportMeta{}, errors.New("unsupported version")
	}
	switch fields.Scenario {
	case "sidereal_north", "tracking_zero", "jog_once", "communication_diagnostics", "tracking_lab":
	default:
		return reportMeta{}, errors.New("unknown scenario")
	}
	if fields.At <= 0 {
		return reportMeta{}, errors.New("missing time")
	}
	evidence := "unknown"
	switch {
	case fields.Source == "simulation" || fields.Scenario == "tracking_lab":
		evidence = "simulation"
	case fields.Source == "synthetic" || fields.Evidence == "synthetic":
		evidence = "synthetic"
	case fields.Status == "USER_CONFIRMED_LOG_MISSING" || fields.Evidence == "user_confirmation":
		evidence = "user_confirmation"
	case fields.Evidence == "summary" || fields.Source == "summary":
		evidence = "summary"
	case fields.Source == "skyportal" && (len(fields.Trace) > 0 || len(fields.Rows) > 0):
		evidence = "imported_device_report"
	}
	if fields.Scenario == "sidereal_north" && len(fields.Result) == 0 && len(fields.Trace) == 0 &&
		evidence != "summary" && evidence != "user_confirmation" && evidence != "synthetic" {
		return reportMeta{}, errors.New("missing trial result")
	}
	status := fields.Status
	if status == "" {
		status = fields.Phase
	}
	if status == "" {
		status = "unknown"
	}
	if evidence == "unknown" && status == "done" {
		status = "unknown"
	}
	sum := sha256.Sum256(raw)
	return reportMeta{"import-" + hex.EncodeToString(sum[:]), 1, fields.At, fields.Scenario, fields.Version, fields.Source, evidence, status, fields.Profile, fields.Reason}, nil
}

func (s *reportStore) importReport(raw []byte) (reportMeta, error) {
	meta, err := classifyReport(raw)
	if err != nil {
		return meta, err
	}
	s.imports.Lock()
	defer s.imports.Unlock()
	if _, err := s.metadata(meta.ID); err == nil {
		return meta, nil
	}
	dir := filepath.Join(s.dir, meta.ID)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return meta, err
	}
	if err := atomicReport(filepath.Join(dir, "report.json"), func(w io.Writer) error {
		_, err := w.Write(raw)
		return err
	}); err != nil {
		return meta, err
	}
	return meta, reportJSON(filepath.Join(dir, "meta.json"), meta)
}

func (s *reportStore) remove(id string) error {
	s.imports.Lock()
	defer s.imports.Unlock()
	if _, err := s.metadata(id); err != nil {
		return err
	}
	s.mu.Lock()
	active := s.active.ID == id || (s.progress.ID == id && s.worker != nil)
	s.mu.Unlock()
	if active {
		return errors.New("report is still being written")
	}
	// Distinct ids prevent concurrent active rounds from being removed.
	from := filepath.Join(s.dir, id)
	dest := filepath.Join(s.dir, ".deleted-"+id)
	if err := os.Rename(from, dest); err != nil {
		return err
	}
	return os.RemoveAll(dest)
}

func readJournal(file string) []json.RawMessage {
	f, err := os.Open(file)
	if err != nil {
		return nil
	}
	defer f.Close()
	scanner := bufio.NewScanner(io.LimitReader(f, reportLimit))
	scanner.Buffer(make([]byte, 4096), 1<<20)
	var events []json.RawMessage
	for scanner.Scan() {
		if json.Valid(scanner.Bytes()) {
			events = append(events, json.RawMessage(bytes.Clone(scanner.Bytes())))
		}
	}
	return events
}

func (s *reportStore) serve(w http.ResponseWriter, r *http.Request, route string, active bool) {
	if route == "reports" && r.Method == "GET" {
		rows, size, damaged, err := s.list()
		if err != nil {
			fail(w, 500, "report_storage")
			return
		}
		reply(w, 200, map[string]any{"reports": rows, "bytes": size, "damaged": damaged, "write": s.status()})
		return
	}
	if route == "reports/import" && r.Method == "POST" && !active {
		raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, reportLimit))
		if err != nil {
			fail(w, 400, "invalid_report")
			return
		}
		meta, err := s.importReport(raw)
		if err != nil {
			fail(w, 400, "import_failed")
			return
		}
		reply(w, 200, meta)
		return
	}
	id := r.URL.Query().Get("id")
	meta, err := s.metadata(id)
	if err != nil {
		fail(w, 404, "no_report")
		return
	}
	if route == "reports/observation" && r.Method == "POST" && !active && !strings.HasPrefix(id, "import-") {
		var observation reportObservation
		r.Body = http.MaxBytesReader(w, r.Body, 1024)
		if !decode(r, &observation) || !observation.valid(meta.Scenario) {
			fail(w, 400, "invalid_observation")
			return
		}
		if err := reportJSON(filepath.Join(s.dir, id, "observation.json"), observation); err != nil {
			fail(w, 500, "report_storage")
			return
		}
		reply(w, 200, true)
		return
	}
	if route == "reports/delete" && r.Method == "POST" && !active && r.URL.Query().Get("confirmed") == "yes" {
		if err := s.remove(id); err != nil {
			fail(w, 500, "report_storage")
			return
		}
		reply(w, 200, true)
		return
	}
	if route != "reports/file" || r.Method != "GET" {
		fail(w, 405, "method")
		return
	}
	format := r.URL.Query().Get("format")
	if format != "json" && format != "csv" {
		fail(w, 400, "invalid_report")
		return
	}
	name := fmt.Sprintf("AstroController_%s_%s.%s", strings.Replace(time.UnixMilli(meta.At).UTC().Format("20060102_150405.000"), ".", "_", 1), meta.Scenario, format)
	// Imported metadata and local files never control the response filename beyond fixed fields.
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name))
	if format == "csv" {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	} else {
		w.Header().Set("Content-Type", "application/json")
	}
	root := filepath.Join(s.dir, id)
	raw, err := os.ReadFile(filepath.Join(root, "report.json"))
	if err != nil || !json.Valid(raw) || meta.Status == "incomplete" {
		meta.Status = "incomplete"
		events := readJournal(filepath.Join(root, "events.ndjson"))
		if format == "json" {
			recovered := map[string]any{"meta": meta, "events": events}
			if json.Valid(raw) {
				recovered["draft"] = json.RawMessage(raw)
			}
			reply(w, 200, recovered)
		} else {
			writeHistoryCSV(w, meta, nil, events)
		}
		return
	}
	if format == "json" {
		if notes, err := os.ReadFile(filepath.Join(root, "observation.json")); err == nil && json.Valid(notes) {
			var report map[string]json.RawMessage
			if json.Unmarshal(raw, &report) == nil && report != nil {
				report["observation"] = json.RawMessage(notes)
				_ = json.NewEncoder(w).Encode(report)
				return
			}
		}
		_, _ = w.Write(raw)
		return
	}
	if meta.Scenario == "communication_diagnostics" {
		var d struct {
			safety.Diagnostics
			ArmedAt int64 `json:"armedAt"`
		}
		if err := json.Unmarshal(raw, &d); err == nil {
			_ = writeDiagnosticCSV(w, diagnosticReport{Diagnostics: &d.Diagnostics, Scenario: meta.Scenario,
				Version: meta.Version, Source: meta.Source, ArmedAt: meta.At, Reason: meta.Reason})
			return
		}
	}
	writeHistoryCSV(w, meta, raw, nil)
}

func writeHistoryCSV(w io.Writer, meta reportMeta, raw []byte, events []json.RawMessage) {
	out := csv.NewWriter(w)
	_ = out.Write([]string{"type", "axis", "requestAt", "receivedAt", "rttMs", "count", "status", "json"})
	encoded, _ := json.Marshal(meta)
	_ = out.Write([]string{"report", "", "", "", "", "", safeCSVText(meta.Status), string(encoded)})
	var st struct {
		Health           *safety.CommunicationHealth `json:"communicationHealth"`
		Stats            *trackingStats              `json:"trackingStats"`
		Result           mount.JogResult             `json:"result"`
		StopVerification *safety.StopVerification    `json:"stopVerification"`
		Trace            []mount.JogFrame            `json:"trace"`
	}
	if json.Unmarshal(raw, &st) == nil {
		if st.Health != nil {
			data, _ := json.Marshal(st.Health)
			_ = out.Write([]string{"communication_health", "", "", "", "", "", st.Health.State, string(data)})
		}
		if st.Result.SampleIssues != nil {
			for _, miss := range *st.Result.SampleIssues {
				data, _ := json.Marshal(miss)
				_ = out.Write([]string{"sample_issue", miss.Axis, strconv.FormatInt(miss.RequestAt, 10), "", "", "", miss.Status, string(data)})
			}
		}
		if st.Stats != nil {
			for _, fit := range st.Stats.Fits {
				data, _ := json.Marshal(fit)
				_ = out.Write([]string{"rate_estimate", "", "", "", "", "", fit.Method, string(data)})
			}
		}
		if st.StopVerification != nil && st.StopVerification.Recovery != nil {
			data, _ := json.Marshal(st.StopVerification.Recovery)
			_ = out.Write([]string{"stop_recovery", "", "", "", "", "", st.StopVerification.Recovery.Outcome, string(data)})
		}
		if st.Result.Samples != nil {
			for _, p := range *st.Result.Samples {
				data, _ := json.Marshal(p)
				_ = out.Write([]string{"position", p.Axis, strconv.FormatInt(p.RequestMS, 10), strconv.FormatInt(p.At, 10),
					strconv.FormatInt(p.RTTMS, 10), strconv.FormatUint(uint64(p.Count), 10), p.Status, string(data)})
			}
		}
		if st.StopVerification != nil {
			for _, check := range st.StopVerification.Checks {
				for i, p := range check.Axes {
					if p == nil {
						continue
					}
					data, _ := json.Marshal(p)
					_ = out.Write([]string{"stop_check", []string{"RA", "DEC"}[i], "", "", "", "", p.Result, string(data)})
				}
			}
		}
		for _, f := range st.Trace {
			_ = out.Write([]string{"aux", "", "", strconv.FormatInt(f.At, 10), "", "", f.Direction, f.Hex})
		}
	}
	for _, event := range events {
		_ = out.Write([]string{"event", "", "", "", "", "", "", string(event)})
	}
	out.Flush()
}

// ImportJogReport handles Android's system file picker outside the WebView.
func ImportJogReport(reportDir string, raw []byte) error {
	if len(raw) > reportLimit {
		return errors.New("report too large")
	}
	_, err := newReportStore(reportDir).importReport(raw)
	return err
}

type reportObservation struct {
	Movement  string `json:"movement,omitempty"`
	Stop      string `json:"stop,omitempty"`
	Stillness string `json:"stillness,omitempty"`
}

func (o reportObservation) valid(scenario string) bool {
	if scenario == "tracking_zero" {
		return o.Movement == "" && o.Stop == "" && slices.Contains([]string{"unknown", "stationarySeen", "continued"}, o.Stillness)
	}
	return (scenario == "jog_once" || scenario == "sidereal_north") && o.Stillness == "" &&
		slices.Contains([]string{"unknown", "observed", "unexpected"}, o.Movement) &&
		slices.Contains([]string{"unknown", "observed_stop", "continued"}, o.Stop)
}
