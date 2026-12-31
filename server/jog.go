package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"astrocontroller/core/mount"
	"astrocontroller/core/safety"
	"astrocontroller/core/tracking"
	"astrocontroller/core/transport"
	"astrocontroller/drivers"
	"astrocontroller/drivers/celestron"
	"astrocontroller/web"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

// NewJog is a separate Android launch target. It reuses the authenticated
// local session and preferences only. No HTTP path can issue a motor command.
func NewJog(port, path string, open transport.Open) (*Server, error) {
	return NewJogWithDiagnostics(port, path, open, open)
}

// Separate connectors keep diagnosis dial and recovery policy out of motion.
func NewJogWithDiagnostics(port, path string, open, openDiagnostics transport.Open) (*Server, error) {
	return NewJogWithReports(port, path, filepath.Join(filepath.Dir(path), "reports"), open, openDiagnostics)
}

func NewJogWithReports(port, path, reports string, open, openDiagnostics transport.Open) (*Server, error) {
	if open == nil || openDiagnostics == nil {
		return nil, errors.New("missing jog connector")
	}
	app, err := NewReadOnly(port, path)
	if err != nil {
		return nil, err
	}
	files, err := fs.Sub(web.Jog, "jog")
	if err != nil {
		return nil, err
	}
	app.files, err = web.Handler(files, Version)
	if err != nil {
		return nil, err
	}
	store := newReportStore(reports)
	app.inspect.reports = store
	app.inspect.jog = safety.NewJog(time.Now, func(ctx context.Context) (mount.JogDevice, error) {
		c, err := open(ctx)
		if err != nil {
			return nil, err
		}
		device := drivers.NewJogLink(c)
		device.ObserveFrames(store.frame)
		return device, nil
	})
	app.inspect.jog.ConfigureDiagnostics(func(ctx context.Context) (mount.DiagnosticProbe, error) {
		c, err := openDiagnostics(ctx)
		if err != nil {
			return nil, err
		}
		return drivers.NewDiagnosticLink(c), nil
	})
	app.inspect.jog.ConfigureJogReports(store.state, store.row)
	guard := path + ".motion"
	active := false
	stored, err := os.ReadFile(guard)
	if err == nil {
		// Invalid persisted contents fail closed.
		if json.Unmarshal(stored, &active) != nil || string(bytes.TrimSpace(stored)) == "null" {
			active = true
		}
	} else if !os.IsNotExist(err) {
		active = true
	}
	app.inspect.jog.ConfigureJogInterlock(active, func(active bool) error { return save(guard, active) })
	return app, nil
}

// NewSimulatedJog labels reports from the in-memory test harness.
func NewSimulatedJog(port, path string, open transport.Open) (*Server, error) {
	app, err := NewJog(port, path, open)
	if err == nil {
		app.inspect.jogSimulation = true
		app.inspect.reports.simulation = true
	}
	return app, err
}

// EnableDesktopJog selects browser gamepad input and file downloads.
func (s *Server) EnableDesktopJog() { s.inspect.desktopJog = true }

func (s *Server) InterruptJog() {
	if s.inspect != nil && s.inspect.jog != nil {
		s.inspect.jog.HaltJog("interrupt")
	}
}

type jogReport struct {
	StopStatus string `json:"stopStatus,omitempty"`
	*celestron.Book
	FaultReason        string                       `json:"faultReason,omitempty"`
	Source             string                       `json:"source"`
	RateWordHex        string                       `json:"rateWordHex,omitempty"`
	RateWordDecimal    uint32                       `json:"rateWordDecimal,omitempty"`
	Stats              *trackingStats               `json:"trackingStats,omitempty"`
	TargetArcsecPerSec float64                      `json:"targetArcsecPerSec,omitempty"`
	EstimatedRA        *float64                     `json:"estimatedRaArcsecPerSec,omitempty"`
	PostChanges        [2]*celestron.PositionChange `json:"postChanges"`
	safety.JogState
	Communication    string                       `json:"communication"`
	Acknowledgements string                       `json:"acknowledgements"`
	Encoder          string                       `json:"encoder"`
	Changes          [2]*celestron.PositionChange `json:"changes"`
}

func describeJog(st safety.JogState) jogReport {
	report := jogReport{JogState: st, Communication: "unconfirmed", Acknowledgements: "not_sent", Encoder: "unknown"}
	if st.Versions[0] != "" && st.Versions[1] != "" {
		report.Communication = "both_replied"
	}
	if st.Result.Attempted {
		report.Acknowledgements = "unconfirmed"
		if st.Result.StartAck && st.Result.RA && st.Result.DEC {
			report.Acknowledgements = "confirmed"
		}
	}
	for axis, before := range st.Before {
		report.Changes[axis] = jogDelta(before, st.After[axis])
	}
	if st.Sidereal || st.TrackingZero {
		for axis, after := range st.After {
			report.PostChanges[axis] = jogDelta(after, st.FollowUp[axis])
		}
	}
	if st.Sidereal {
		report.StopStatus = siderealStopStatus(st)
		if st.Trace != nil {
			report.Book = celestron.Audit(st.TransactionGeneration, *st.Trace)
			if st.Result.TimeoutReason != "" {
				report.Book.Timeout = st.Result.TimeoutReason
			}
			if st.Phase == "fault" {
				report.FaultReason = st.Reason
				if report.StopStatus == "zero_ack_ambiguous" {
					report.FaultReason = "ambiguous_ack"
				}
			}
		}
		report.TargetArcsecPerSec = tracking.Sidereal
		if st.Result.Attempted && (st.Trace == nil || transmitted(*st.Trace, mount.SiderealWord(st.RateProfile))) {
			report.RateWordDecimal = mount.SiderealWord(st.RateProfile)
			report.RateWordHex = fmt.Sprintf("0x%06X", report.RateWordDecimal)
		}
		report.Stats = measureTracking(st.Result, st.Before)
		// The baseline precedes the user's start. Use the commanded interval
		// for this estimate and retain the full sample interval in changes.
		if d := report.Changes[mount.RA]; d != nil && st.Result.CommandIntervalMS > 0 && report.Acknowledgements == "confirmed" {
			estimate := d.DeltaArcsec * 1000 / float64(st.Result.CommandIntervalMS)
			report.EstimatedRA = &estimate
		}
	}
	if st.TrackingZero {
		if st.ZeroAttempted[mount.RA] {
			report.Acknowledgements = "unconfirmed"
			if st.ZeroAck[mount.RA] && st.ZeroAck[mount.DEC] {
				report.Acknowledgements = "confirmed"
			}
		}
		ra, dec := report.PostChanges[mount.RA], report.PostChanges[mount.DEC]
		if ra != nil && dec != nil {
			report.Encoder = "unchanged"
			if ra.DeltaCounts != 0 || dec.DeltaCounts != 0 {
				report.Encoder = "changed"
			}
		}
		return report
	}
	axis := mount.RA
	if st.Direction == "dec-" || st.Direction == "dec+" {
		axis = mount.DEC
	}
	if d := report.Changes[axis]; d != nil {
		report.Encoder = "unchanged"
		if d.DeltaCounts != 0 {
			report.Encoder = "changed"
		}
	}
	return report
}

func siderealStopStatus(st safety.JogState) string {
	axes := st.Result.StopAxes
	for _, axis := range axes {
		if axis.AckStatus == "zero_ack_ambiguous" {
			return "zero_ack_ambiguous"
		}
	}
	if st.Result.StartAck && st.Result.RA && st.Result.DEC {
		for _, axis := range axes {
			if axis.AckStatus == "equivalent_zero_ack" {
				return "equivalent_zero_ack"
			}
		}
		return "zero_ack_confirmed"
	}
	if st.Phase == "fault" && st.Result.Attempted {
		return "stop_unconfirmed"
	}
	if axes[0].WrittenAt != 0 && axes[1].WrittenAt != 0 {
		return "zero_commands_written"
	}
	if st.StopRequestedAt != 0 && st.Result.Attempted {
		return "stop_requested"
	}
	return ""
}

func jogDelta(first, last *mount.JogPosition) *celestron.PositionChange {
	if first == nil || last == nil {
		return nil
	}
	change, ok := celestron.ComparePositions(first.Count, last.Count, last.Received.Sub(first.Received))
	if !ok {
		return nil
	}
	return &change
}

func (x *inspection) jogSocket(parent context.Context, ws *websocket.Conn) {
	ctx, cancel := context.WithCancel(parent)
	readDone := make(chan struct{})
	defer func() {
		cancel()
		<-readDone
		x.jog.DisconnectJog()
	}()
	// One authenticated socket owns this instance for its entire lifetime.
	// Stop processing on transport loss or input outside the fixed schema.
	go func() {
		defer close(readDone)
		defer cancel()
		defer x.jog.HaltJog("closed")
		for {
			typ, data, err := ws.Read(ctx)
			if err != nil || typ != websocket.MessageText {
				return
			}
			var cmd safety.JogInput
			dec := json.NewDecoder(bytes.NewReader(data))
			dec.DisallowUnknownFields()
			if dec.Decode(&cmd) != nil || dec.Decode(new(any)) != io.EOF {
				return
			}
			// Rejected input is handled by the supervisor, including disarm.
			_ = x.jog.JogInput(cmd)
		}
	}()
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	var old safety.JogState
	var oldWrite reportProgress
	for {
		st := x.jog.JogStatus()
		write := x.reports.status()
		if st != old || write != oldWrite {
			writeCtx, stop := context.WithTimeout(ctx, 400*time.Millisecond)
			report := describeJog(st)
			if report.Diagnostics != nil {
				summary := *report.Diagnostics
				summary.Rows, summary.RecoveryEvents = nil, nil
				report.Diagnostics = &summary
			}
			report.Source = "skyportal"
			if x.jogSimulation {
				report.Source = "simulation"
			}
			err := wsjson.Write(writeCtx, ws, map[string]any{"jog": report, "appVersion": Version, "desktopJog": x.desktopJog, "reportWrite": write})
			stop()
			if err != nil {
				return
			}
			old, oldWrite = st, write
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// Distinguish an attempted start from an actual complete frame in the log.
func transmitted(trace []mount.JogFrame, word uint32) bool {
	if word == 0 {
		return false
	}
	prefix := fmt.Sprintf("3b06201006%06x", word)
	for _, f := range trace {
		if f.Direction == "tx" && len(f.Hex) == 18 && f.Hex[:16] == prefix {
			return true
		}
	}
	return false
}
