package celestron

import (
	"astrocontroller/core/mount"
	"astrocontroller/core/protocol"
	"bufio"
	"errors"
	"io"
	"net"
	"time"
)

// Only this reader consumes the startup pair. On cancellation Peek keeps
// partial frames in r. Hand both the buffer and the pending transaction to stop.
func runTracking(c net.Conn, frames motionFrames, stop <-chan struct{}, started func()) (out mount.JogResult) {
	r := bufio.NewReaderSize(c, 64)
	if c.SetReadDeadline(time.Now().Add(StartTimeout)) != nil {
		return
	}
	select {
	case <-stop:
		return
	default:
	}
	begin := time.Now()
	out.Attempted = true
	out.StartMS = begin.UnixMilli()
	b := Book{generation: frames.generation}
	start := b.send(frames.start, begin, 0)
	if writeJog(c, frames.start) {
		start.written = true
		done := make(chan error, 1)
		go func() {
			for n := 0; n < 2; n++ {
				f, err := protocol.ReadStrict(r)
				if err != nil {
					done <- err
					return
				}
				b.receive(b.generation, f, time.Now())
				if start.Echo == 0 || b.Unmatched > 0 {
					break
				}
			}
			done <- nil
		}()
		var err error
		select {
		case <-stop:
			c.SetReadDeadline(time.Now())
			<-done
		case err = <-done:
			if err != nil {
				out.TimeoutReason = readFailure(err, "START")
			}
			if start.Ack != 0 && time.Since(begin) >= StartTimeout {
				out.TimeoutReason = "START_timeout"
			}
			if start.Ack != 0 && r.Buffered() == 0 && b.Unmatched == 0 && time.Since(begin) < StartTimeout {
				out.StartAck = true
				out.StartAckMS = start.Ack
				started()
				pending := sampleHold(c, r, begin, frames.limit, stop, &out, frames.progress, &b)
				if pending != nil {
					c.SetReadDeadline(time.Now())
					<-pending // The cancelled read remains in the trace, outside the fit.
				}
			} else if start.Ack != 0 && r.Buffered() != 0 {
				b.conflict[0] = true
			}
		}
	} else {
		start.Status = "write_failed"
		out.TimeoutReason = "start_write_failed"
		b.conflict[0] = true
	}
	zero := time.Now()
	out.ZeroMS = zero.UnixMilli()
	out.CommandIntervalMS = zero.Sub(begin).Milliseconds()
	b.deadline = zero.Add(StopTimeout)
	out.StopDeadlineAt = b.deadline.UnixMilli()
	reportStopProgress(&out, frames.progress)
	stopTracking(c, r, frames, &out, &b)
	out.StopLatencyMS = time.Since(zero).Milliseconds()
	return
}

func readFailure(err error, kind string) string {
	if e, ok := err.(net.Error); ok && e.Timeout() {
		return kind + "_timeout"
	}
	if errors.Is(err, io.ErrClosedPipe) || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, net.ErrClosed) {
		return "tcp_disconnected"
	}
	if err != nil {
		return "frame_or_transport_error"
	}
	return ""
}

func stopTracking(c net.Conn, r *bufio.Reader, frames motionFrames, out *mount.JogResult, b *Book) {
	for attempt := 0; attempt < 2; attempt++ {
		for i, req := range [][]byte{frames.stop, frames.second} {
			if !time.Now().Before(b.deadline) {
				break
			}
			// An ACK for the other axis may follow the awaited ACK in this read.
			// Drain complete buffered frames only. Never wait here for a partial frame.
			if attempt == 1 && i == 0 && out.TimeoutReason == "START_timeout" && !b.confirmed(0) {
				// DEC can reply first. Use the remaining original RA budget before
				// retrying, even if only part of the next frame has arrived.
				deadline := minTime(b.deadline, b.Attempts[0].sent.Add(RAStopTimeout))
				if time.Now().Before(deadline) && c.SetReadDeadline(deadline) == nil {
					for !b.confirmed(0) && time.Now().Before(deadline) {
						f, err := protocol.ReadStrict(r)
						if err != nil {
							break
						}
						b.receive(b.generation, f, time.Now())
					}
				}
			}
			if attempt > 0 {
				for r.Buffered() >= 2 {
					header, _ := r.Peek(2)
					if r.Buffered() < int(header[1])+3 {
						break
					}
					f, err := protocol.ReadStrict(r)
					if err != nil {
						break
					}
					b.receive(b.generation, f, time.Now())
				}
			}
			if b.confirmed(i) {
				continue
			}
			t := b.send(req, time.Now(), r.Buffered())
			if i == 1 && attempt == 0 {
				out.DECZeroMS = t.Tx
			}
			out.ZeroAttempts[i]++
			if !writeJogBefore(c, req, b.deadline) {
				t.Status = "write_failed"
				continue
			}
			t.written = true
			if out.StopAxes[i].WrittenAt == 0 {
				out.StopAxes[i].WrittenAt = t.Tx
			}
			if out.FirstStopTxAt == 0 {
				out.FirstStopTxAt = t.Tx
			}
			reportStopProgress(out, frames.progress)
			// After a missing start response send both zeros immediately. Continue
			// reading all transactions, even while awaiting the other motor.
			if i == 0 && attempt == 0 && b.start.Ack == 0 && out.TimeoutReason == "START_timeout" {
				continue
			}
			deadline := minTime(b.deadline, t.sent.Add(t.limit))
			if attempt == 1 && i == 0 && !b.confirmed(1) {
				// Leave the second axis one bounded write opportunity even
				// when the first axis spends its entire retry read budget.
				deadline = minTime(deadline, b.deadline.Add(-WriteTimeout))
			}
			if c.SetReadDeadline(deadline) != nil {
				continue
			}
			for !b.confirmed(i) && time.Now().Before(deadline) {
				f, err := protocol.ReadStrict(r)
				if err != nil {
					if out.TimeoutReason == "" {
						out.TimeoutReason = readFailure(err, t.Axis+"_ZERO")
					}
					break
				}
				b.receive(b.generation, f, time.Now())
			}
		}
	}
	out.StartAckMS = b.start.Ack
	out.StartAck = b.start.Ack != 0
	if b.start.Status == "late" {
		out.TimeoutReason = "START_timeout"
	}
	out.RA = out.StartAck && b.confirmed(0)
	out.DEC = b.confirmed(1)
	for _, t := range b.Attempts {
		if t.Axis == "RA" && out.RA && t.Ack != 0 {
			out.RAZeroAckMS = t.Ack
		}
		if t.Axis == "DEC" && out.DEC && t.Ack != 0 {
			out.DECZeroAckMS = t.Ack
		}
	}
	var lastAck time.Time
	for i := range out.StopAxes {
		axis := &out.StopAxes[i]
		for _, t := range b.Attempts {
			if t.raw[3] != protocol.RA+byte(i) {
				continue
			}
			if axis.EchoAt == 0 {
				axis.EchoAt = t.Echo
			}
			if t.Ack != 0 {
				axis.AckAt, axis.AckStatus = t.Ack, t.Status
				if t.ackTime.After(lastAck) {
					lastAck = t.ackTime
				}
			}
		}
		switch {
		case b.conflict[i]:
			axis.AckStatus = "zero_ack_ambiguous"
		case !b.equivalent[i].IsZero():
			axis.AckAt = b.equivalent[i].UnixMilli()
			axis.AckStatus = "equivalent_zero_ack"
			if b.equivalent[i].After(lastAck) {
				lastAck = b.equivalent[i]
			}
		case axis.AckStatus == "":
			axis.AckStatus = "stop_unconfirmed"
		}
	}
	if out.RA && out.DEC {
		out.ZeroConfirmedAt = max(out.StopAxes[0].AckAt, out.StopAxes[1].AckAt)
		out.StopConfirmationMS = lastAck.Sub(b.deadline.Add(-StopTimeout)).Milliseconds()
	}
	// A partial frame or outstanding position reply on this connection can
	// contaminate a later position query. A fresh echo alone has no wire ID.
	out.PositionStreamUncertain = r.Buffered() != 0
	for _, t := range b.Transactions {
		if t.Kind == "POSITION" && t.Ack == 0 {
			out.PositionStreamUncertain = true
		}
	}
	out.EndMS = time.Now().UnixMilli()
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

func reportStopProgress(out *mount.JogResult, progress func(mount.JogResult)) {
	if progress == nil {
		return
	}
	snapshot := *out
	if out.SampleIssues != nil {
		issues := append([]mount.SampleIssue(nil), (*out.SampleIssues)...)
		snapshot.SampleIssues = &issues
	}
	if out.Samples != nil {
		samples := append([]mount.TrackingSample(nil), (*out.Samples)...)
		snapshot.Samples = &samples
	}
	progress(snapshot)
}
