package server

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"astrocontroller/core/mount"
	"astrocontroller/core/safety"
)

func TestReportPersistenceRecoveryAndExports(t *testing.T) {
	dir := t.TempDir()
	store := newReportStore(dir)
	stopped := safety.JogState{ArmedAt: 1700000000123, Phase: "checking", Sidereal: true, RateProfile: "Original"}
	frame := mount.JogFrame{Direction: "tx", Hex: "3b03201001cc", At: stopped.ArmedAt}
	store.state(stopped, "begin")
	store.frame(frame)
	store.flush()
	id := store.status().ID
	if err := os.WriteFile(filepath.Join(dir, id, "meta.json"), []byte("broken metadata"), 0600); err != nil {
		t.Fatal(err)
	}
	first, _, _, err := newReportStore(dir).list()
	if err != nil || len(first) != 1 || first[0].Status != "incomplete" {
		t.Fatal(first, err)
	}
	f, err := os.OpenFile(filepath.Join(dir, id, "events.ndjson"), os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString("{\"kind\":")
	_ = f.Close()
	w := httptest.NewRecorder()
	newReportStore(dir).serve(w, httptest.NewRequest("GET", "/?id="+id+"&format=json", nil), "reports/file", false)
	if w.Code != 200 || !json.Valid(w.Body.Bytes()) || !strings.Contains(w.Body.String(), frame.Hex) {
		t.Fatal(w.Body)
	}
	stopped.Phase, stopped.Reason, stopped.PowerCycleRequired = "fault", "unconfirmed", true
	trace := []mount.JogFrame{frame}
	stopped.Trace = &trace
	store.state(stopped, "finish")
	store.flush()

	history := newReportStore(dir)
	rows, size, _, err := history.list()
	if err != nil || len(rows) != 1 || size <= 0 || rows[0].Status != "fault" || store.status().Status != "saved" {
		t.Fatal(rows, size, err)
	}
	var group sync.WaitGroup
	for _, format := range []string{"json", "csv", "json", "csv"} {
		group.Go(func() {
			w := httptest.NewRecorder()
			history.serve(w, httptest.NewRequest("GET", "/?id="+id+"&format="+format, nil), "reports/file", false)
			if w.Code != 200 || !strings.Contains(w.Body.String(), frame.Hex) || !strings.Contains(w.Header().Get("Content-Disposition"), "_123_") {
				t.Error(w.Code, w.Header(), w.Body)
			}
		})
	}
	group.Wait()
}

func TestReportImportPreservesOriginalAndDeduplicates(t *testing.T) {
	store := newReportStore(t.TempDir())
	raw, err := os.ReadFile("../docs/acceptance/AstroController_20261230_163536_951_sidereal_north.txt")
	if err != nil {
		t.Fatal(err)
	}
	one, err := store.importReport(raw)
	if err != nil || one.Version != "0.7.4" || one.Evidence != "imported_device_report" {
		t.Fatal(one, err)
	}
	two, err := store.importReport(raw)
	if err != nil || one != two {
		t.Fatal(one, two, err)
	}
	saved, err := os.ReadFile(filepath.Join(store.dir, one.ID, "report.json"))
	if err != nil || !bytes.Equal(saved, raw) || bytes.Contains(saved, []byte("encoder_stationary_verified")) {
		t.Fatal(err)
	}
	if _, err := store.importReport([]byte("{broken")); err == nil {
		t.Fatal("malformed JSON imported")
	}
	rows, _, _, err := store.list()
	if err != nil || len(rows) != 1 {
		t.Fatal(rows, err)
	}
}

func TestReportStorageFailureDoesNotBlockStopEvidence(t *testing.T) {
	store := newReportStore(t.TempDir())
	blocked := make(chan struct{})
	released := make(chan struct{})
	store.writeTask = func(task journalTask) error {
		if task.event.Kind == "begin" {
			close(blocked)
			<-released
		}
		return &os.PathError{Op: "write", Path: "report", Err: syscall.ENOSPC}
	}
	st := safety.JogState{ArmedAt: 1700000000000, Phase: "checking"}
	store.state(st, "begin")
	<-blocked
	stopped := make(chan struct{})
	go func() {
		st.Phase, st.Reason = "fault", "unconfirmed"
		store.state(st, "stop_requested")
		store.state(st, "finish")
		close(stopped)
	}()
	select {
	case <-stopped:
	case <-time.After(time.Second):
		close(released)
		t.Fatal("disk blocked safety callback")
	}
	close(released)
	store.flush()
	if store.status().Status != "save_failed" {
		t.Fatal(store.status())
	}
}
