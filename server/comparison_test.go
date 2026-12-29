package server

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"astrocontroller/drivers"
)

func TestAdjacentReadsOnly(t *testing.T) {
	start := time.Unix(1798508654, 0)
	data := func(offset time.Duration) *scanReport {
		observed := func(d time.Duration) drivers.AxisResult {
			now := start.Add(offset + d)
			return drivers.AxisResult{Version: "5.07", Degrees: new(float64), Position: &drivers.PositionReceipt{Received: now, ReceivedAt: now.UnixMilli()}}
		}
		return &scanReport{Source: "skyportal", Scenario: "read_once", Model: "cg5", Adapter: "skyportal", RA: observed(0), DEC: observed(35 * time.Millisecond)}
	}
	for _, fault := range []string{"none", "missing", "sample", "other", "firmware", "partial", "old", "backwards", "ambiguous", "late_dec"} {
		prev, next := data(0), data(5*time.Second)
		prev.RA.Position.Count = 0xfffffe
		prev.RA.Position.ElapsedMS = 1100
		next.RA.Position.Count = 1
		switch fault {
		case "missing":
			prev = nil
		case "sample":
			prev.Source = "capture"
		case "other":
			next.Model = "heq5"
		case "firmware":
			prev.DEC.Version = "5.08"
		case "partial":
			next.DEC.VersionError = "timeout"
		case "old":
			next = data(30 * time.Second)
		case "backwards":
			next = data(-time.Second)
		case "ambiguous":
			next.DEC.Position.Count = 0x800000
		case "late_dec":
			next.DEC.Position.Received = start.Add(time.Minute)
		}
		next.compare(prev)
		if fault == "none" {
			if next.Comparison == nil || next.Comparison.RA.DeltaCounts != 3 || next.Comparison.DEC.DeltaCounts != 0 || next.Comparison.RA.IntervalMS != 5000 || !next.Comparison.RA.SlowReply || next.Comparison.DEC.SlowReply || next.ComparisonIssue != "" {
				t.Fatal(next)
			}
		} else if next.Comparison != nil || next.ComparisonIssue == "" {
			t.Fatal(fault, next)
		}
	}
}

func TestInspectPairNoAdditionalQueries(t *testing.T) {
	var opens atomic.Int32
	sent := make(chan string, 12)
	app, err := NewInspector("8765", filepath.Join(t.TempDir(), "config.json"), func(context.Context) (net.Conn, error) {
		n := opens.Add(1)
		c, other := net.Pipe()
		go func() {
			defer other.Close()
			other.SetDeadline(time.Now().Add(3 * time.Second))
			ra := "3b06102001fffffecd"
			if n == 2 {
				ra = "3b06102001000000c9"
			}
			for _, rx := range []string{"3b051020fe0507c1", ra, "3b06112001000000c8", "3b051120fe0507c0"} {
				q := make([]byte, 6)
				if _, err := io.ReadFull(other, q); err != nil {
					return
				}
				sent <- hex.EncodeToString(q)
				reply, _ := hex.DecodeString(rx)
				if _, err := other.Write(append(q, reply...)); err != nil {
					return
				}
			}
		}()
		return c, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Shutdown()
	app.sessions["local"] = time.Time{}
	app.inspect.clients["local"] = &inspectionClient{Generation: 1}
	const sample = `{"generation":1,"model":"cg5","adapter":"skyportal","scenario":"position_pair","trace":true}`
	if w := postLocal(app, "connect", strings.Replace(sample, "{", `{"confirm":true,`, 1)); w.Code != 403 {
		t.Fatal(w.Code)
	}
	var state struct {
		Report *scanReport
		Motion string
	}
	w := postLocal(app, "sample", sample)
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &state) != nil || state.Report == nil || state.Report.Source != "capture" || state.Report.Comparison == nil ||
		math.Abs(state.Report.Comparison.RA.MeanArcsecPerSec-14.888066) > 1e-5 || state.Report.Trace != nil || opens.Load() != 0 {
		t.Fatal(w.Body.String())
	}
	for i := 2; i <= 3; i++ {
		req := fmt.Sprintf(`{"generation":%d,"model":"cg5","adapter":"skyportal","comparePrevious":true,"confirm":true}`, i)
		w = postLocal(app, "connect", req)
		state.Report = nil
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &state) != nil || state.Report == nil || state.Motion != "UNKNOWN" || state.Report.Motion != "UNKNOWN" || state.Report.Trace != nil {
			t.Fatal(w.Body.String())
		}
		pair := state.Report.Comparison
		if i == 2 && pair != nil || i == 3 && (pair == nil || pair.RA.DeltaCounts != 2 || pair.DEC.DeltaCounts != 0 || pair.RA.IntervalMS <= 0) {
			t.Fatal(w.Body.String())
		}
	}
	if opens.Load() != 2 || len(sent) != 8 {
		t.Fatal("extra requests", opens.Load(), len(sent))
	}
	for range 2 {
		for _, want := range []string{"3b032010fecf", "3b03201001cc", "3b03201101cb", "3b032011fece"} {
			if got := <-sent; got != want {
				t.Fatal(got, want)
			}
		}
	}
}
