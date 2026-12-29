package server

import (
	"context"
	"errors"
	"net/http"
	"time"

	"astrocontroller/core/safety"
	"astrocontroller/core/transport"
	"astrocontroller/drivers"
)

type zeroReport struct {
	safety.ZeroResult
	Timing   drivers.ZeroTimings `json:"timing"`
	Source   string              `json:"source"`
	Scenario string              `json:"scenario"`
	Version  string              `json:"appVersion"`
	At       int64               `json:"at"`
	Trace    drivers.Trace       `json:"trace,omitempty"`
}

// Only the dedicated Android build supplies a live connector. Tests supply
// an in-memory peer. There is no runtime switch from Inspect or Demo.
func NewZeroCheck(port, path string, open transport.Open) (*Server, error) {
	if open == nil {
		return nil, errors.New("missing zero check connector")
	}
	return newInspection(port, path, open, safety.NewZeroCheck(time.Now))
}

// The caller holds x.mu. Invalidate this generation before opening a socket.
func (x *inspection) verifyZero(w http.ResponseWriter, r *http.Request, id string, c *inspectionClient) {
	var input struct {
		safety.ZeroConsent
		Generation uint64 `json:"generation"`
		Trace      bool   `json:"trace"`
	}
	if !decode(r, &input) {
		fail(w, 400, "invalid_body")
		return
	}
	if x.scanning || c.Busy || input.Generation != c.Generation {
		fail(w, 409, "stale")
		return
	}
	c.clear()
	gen := c.Generation
	ctx, cancel := context.WithTimeout(r.Context(), 7*time.Second)
	c.cancel, c.Busy, x.scanning = cancel, true, true
	x.mu.Unlock()
	out := &zeroReport{Source: "skyportal", Scenario: "manual_zero_ack", Version: Version, At: time.Now().UnixMilli()}
	var trace *drivers.Trace
	if input.Trace {
		trace = &out.Trace
	}
	result, err := x.check.VerifyManualZero(ctx, input.ZeroConsent, func(ctx context.Context) (safety.ZeroDevice, func(), error) {
		conn, err := x.open(ctx)
		if err != nil {
			return nil, nil, err
		}
		return drivers.ZeroProbe{Conn: conn, Trace: trace, Timings: &out.Timing}, func() { conn.Close() }, nil
	})
	cancel()
	x.mu.Lock()
	x.scanning = false
	if c.Generation != gen || x.clients[id] != c {
		fail(w, 409, "stale")
		return
	}
	c.Busy, c.cancel = false, nil
	switch {
	case errors.Is(err, safety.ErrConsent):
		fail(w, 403, "consent_required")
	case errors.Is(err, ErrWiFi):
		fail(w, 409, "wifi_required")
	case err != nil:
		fail(w, 502, "incomplete")
	default:
		out.ZeroResult = result
		c.Zero = out
		reply(w, 200, x.status(c))
	}
}
