package celestron

import (
	"astrocontroller/core/mount"
	"astrocontroller/core/protocol"
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"net"
	"time"
)

// The extra observation window is exclusive to passive diagnostics. Only
// one position query is outstanding. On missing replies discard the stream.
func ProbePosition(ctx context.Context, c net.Conn, axis mount.Axis, limit time.Duration) (row mount.ProbeRow) {
	row.Status = "invalid"
	if ctx.Err() != nil || (axis != mount.RA && axis != mount.DEC) {
		return
	}
	addr := protocol.RA + byte(axis)
	row.Axis = "RA"
	if axis == mount.DEC {
		row.Axis = "DEC"
	}
	req, _ := (protocol.Frame{From: protocol.App, To: addr, Command: protocol.Position}).Encode()
	cancel := context.AfterFunc(ctx, func() { c.Close() })
	defer cancel()
	start := time.Now()
	row.Sent = start
	row.TxAt = start.UnixMilli()
	defer func() {
		if row.RXAt == 0 {
			row.RTT = time.Since(start).Milliseconds()
		}
		if ctx.Err() != nil && row.RXAt == 0 {
			row.Status = "cancelled"
		}
	}()
	if !writeJog(c, req) {
		row.Status = "write_failed"
		return
	}
	row.Tx = hex.EncodeToString(req)
	if c.SetReadDeadline(start.Add(limit)) != nil {
		row.Status = "tcp_disconnected"
		return
	}
	r := bufio.NewReaderSize(c, 64)
	defer func() {
		if r.Buffered() > 0 {
			data, _ := r.Peek(r.Buffered())
			row.Remainder = hex.EncodeToString(data)
		}
	}()
	for n := 0; n < 2; n++ {
		f, err := protocol.ReadStrict(r)
		now := time.Now()
		row.Timeout = now.Sub(start) >= mount.DiagnosticLateMS*time.Millisecond
		if err != nil {
			row.Status = readFailure(err, "POSITION")
			row.Error = err.Error()
			if e, ok := err.(net.Error); ok && e.Timeout() {
				row.Status = "timeout"
				row.Timeout = true
			}
			return
		}
		raw, _ := f.Encode()
		if n == 0 {
			row.Echo = hex.EncodeToString(raw)
			row.EchoAt = now.UnixMilli()
			row.EchoMS = now.Sub(start).Milliseconds()
			if !bytes.Equal(raw, req) {
				return
			}
			continue
		}
		row.RX = hex.EncodeToString(raw)
		row.RXAt = now.UnixMilli()
		row.RTT = now.Sub(start).Milliseconds()
		if f.From != addr || f.To != protocol.App || f.Command != protocol.Position || len(f.Data) != 3 || r.Buffered() != 0 {
			return
		}
		count := Count(f.Data)
		row.Count = &count
		row.Status = "ok"
		if row.Timeout {
			row.Status = "late"
		}
	}
	return
}
