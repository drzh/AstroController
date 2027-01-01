package celestron

import (
	"astrocontroller/core/mount"
	"astrocontroller/core/protocol"
	"bufio"
	"bytes"
	"net"
	"time"
)

type sampleReply struct {
	sample mount.TrackingSample
	ok     bool
	cause  string
}

func readSample(r *bufio.Reader, req []byte, start, sent time.Time, book *Book) sampleReply {
	echo, err := protocol.ReadStrict(r)
	if err != nil {
		return sampleReply{cause: readFailure(err, "POSITION")}
	}
	raw, err := echo.Encode()
	if err != nil || !bytes.Equal(raw, req) {
		return sampleReply{cause: "unexpected_position_echo"}
	}
	book.receive(book.generation, echo, time.Now())
	f, err := protocol.ReadStrict(r)
	now := time.Now()
	if err != nil {
		return sampleReply{cause: readFailure(err, "POSITION")}
	}
	if f.From != req[3] || f.To != protocol.App || f.Command != protocol.Position || len(f.Data) != 3 {
		return sampleReply{cause: "unexpected_position_reply"}
	}
	book.receive(book.generation, f, now)
	axis := "RA"
	if f.From == protocol.DEC {
		axis = "DEC"
	}
	count := uint32(f.Data[0])<<16 | uint32(f.Data[1])<<8 | uint32(f.Data[2])
	return sampleReply{mount.TrackingSample{Axis: axis, RTTMS: now.Sub(sent).Milliseconds(), RequestMS: sent.UnixMilli(), At: now.UnixMilli(), ElapsedMS: now.Sub(start).Milliseconds(), Count: count}, true, ""}
}

// Watch the idle socket for unsolicited bytes and EOF between sample pairs.
// The single writer can issue RA zero while a position read is still pending.
func sampleHold(c net.Conn, r *bufio.Reader, start time.Time, limit time.Duration, stop <-chan struct{}, out *mount.JogResult, progress func(mount.JogResult), book *Book) <-chan sampleReply {
	out.Policy = "strict_safety"
	issues := make([]mount.SampleIssue, 0)
	out.SampleIssues = &issues
	sampleID := 0
	samples := make([]mount.TrackingSample, 0, 2*int((limit+time.Second)/(5*time.Second)))
	out.Samples = &samples
	end := start.Add(limit)
	var previous [2]*mount.TrackingSample
	for next := start.Add(500 * time.Millisecond); ; next = next.Add(5 * time.Second) {
		wake := next
		if !wake.Before(end) {
			wake = end
		}
		if c.SetReadDeadline(wake) != nil {
			out.SampleFault = true
			return nil
		}
		idle := make(chan error, 1)
		go func() { _, err := r.Peek(1); idle <- err }()
		select {
		case <-stop:
			c.SetReadDeadline(time.Now())
			<-idle
			return nil
		case err := <-idle:
			if e, ok := err.(net.Error); !ok || !e.Timeout() {
				out.TimeoutReason = readFailure(err, "POSITION")
				out.SampleFault = true
				return nil
			}
		}
		if !next.Before(end) || !time.Now().Before(end) {
			return nil
		}
		for _, axis := range []byte{protocol.RA, protocol.DEC} {
			req, _ := (protocol.Frame{From: protocol.App, To: axis, Command: protocol.Position}).Encode()
			sent := time.Now()
			sampleID++
			axisName := [2]string{"RA", "DEC"}[axis-protocol.RA]
			if !sent.Before(end) {
				break
			}
			deadline := sent.Add(PositionTimeout)
			if end.Before(deadline) {
				deadline = end
			}
			if c.SetReadDeadline(deadline) != nil {
				out.SampleFault = true
				return nil
			}
			select {
			case <-stop:
				return nil
			default:
			}
			position := book.send(req, sent, r.Buffered())
			if !writeJogBefore(c, req, end) {
				out.TimeoutReason = "position_write_failed"
				out.SampleFault = true
				return nil
			}
			position.written = true
			done := make(chan sampleReply, 1)
			go func() { done <- readSample(r, req, start, sent, book) }()
			select {
			case <-stop:
				issues = append(issues, mount.SampleIssue{SampleID: sampleID, Generation: 1, Axis: axisName,
					Status: "missing", Reason: "stop_requested", RequestAt: sent.UnixMilli(), At: time.Now().UnixMilli()})
				return done
			case reply := <-done:
				if !reply.ok {
					status := "excluded"
					if reply.cause == "POSITION_timeout" {
						status = "timeout"
					}
					issues = append(issues, mount.SampleIssue{SampleID: sampleID, Generation: 1, Axis: axisName,
						Status: status, Reason: reply.cause, RequestAt: sent.UnixMilli(), At: time.Now().UnixMilli()})
					if reply.cause == "POSITION_timeout" && deadline.Equal(end) && !time.Now().Before(end) {
						return nil
					}
					out.TimeoutReason = reply.cause
					out.SampleFault = true
					return nil
				}
				point := reply.sample
				point.SampleID, point.Generation, point.Status, point.ResponseAt = sampleID, 1, "ok", reply.sample.At
				count := point.Count
				point.RawEncoderCount = &count
				if point.RTTMS > mount.DiagnosticLateMS {
					point.Status = "late"
				}
				i := int(axis - protocol.RA)
				if prev := previous[i]; prev != nil {
					interval := time.Duration(point.ElapsedMS-prev.ElapsedMS) * time.Millisecond
					delta, valid := ComparePositions(prev.Count, point.Count, interval)
					if !valid || (axis == protocol.DEC && delta.DeltaCounts != 0) {
						// Preserve the triggering count for the report.
						samples = append(samples, point)
						out.TimeoutReason = "unexpected_position_change"
						out.SampleFault = true
						return nil
					}
				}
				previous[i] = &point
				samples = append(samples, point)
				if progress != nil {
					snapshot := *out
					immutable := append([]mount.TrackingSample(nil), samples...)
					snapshot.Samples = &immutable
					immutableIssues := append([]mount.SampleIssue(nil), issues...)
					snapshot.SampleIssues = &immutableIssues
					progress(snapshot)
				}
			}
		}
		// Drop missed ticks rather than issuing catch-up reads.
		for !next.Add(5 * time.Second).After(time.Now()) {
			next = next.Add(5 * time.Second)
			for _, axis := range []string{"RA", "DEC"} {
				sampleID++
				issues = append(issues, mount.SampleIssue{SampleID: sampleID, Generation: 1, Axis: axis, Status: "missing",
					Reason: "expired_slot", At: next.UnixMilli()})
			}
		}
	}
}
