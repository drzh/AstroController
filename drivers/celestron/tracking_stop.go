package celestron

import (
	"bufio"
	"bytes"
	"net"
	"time"

	"astrocontroller/core/mount"
	"astrocontroller/core/protocol"
)

type trackingZeroReply struct {
	request                 []byte
	sent, echoed, confirmed bool
	ackAt                   int64
	bufferedBeforeSend      int
}

// Continue matching either axis while waiting for one. Position replies and
// repeated echoes do not clear or supply the evidence for a tracking zero.
func waitTrackingZero(r *bufio.Reader, replies *[2]trackingZeroReply, axis int) {
	for !replies[axis].confirmed {
		frame, err := protocol.ReadStrict(r)
		if err != nil {
			return
		}
		for i := range replies {
			match := &replies[i]
			req := match.request
			if match.bufferedBeforeSend > 0 {
				match.bufferedBeforeSend -= len(frame.Data) + 6
				continue
			}
			if !match.sent || match.confirmed || frame.Command != req[4] {
				continue
			}
			if frame.From == protocol.App && frame.To == req[3] {
				match.echoed = bytes.Equal(frame.Data, req[5:len(req)-1])
			}
			if match.echoed && frame.From == req[3] && frame.To == protocol.App &&
				bytes.Equal(frame.Data, []byte{1}) {
				match.confirmed = true
				match.ackAt = time.Now().UnixMilli()
			}
		}
	}
}

func stopTracking(conn net.Conn, r *bufio.Reader, frames motionFrames, out *mount.JogResult, dirty bool, startPending <-chan time.Time) {
	replies := [2]trackingZeroReply{{request: frames.stop}, {request: frames.second}}
	for attempt := 0; attempt < 2; attempt++ {
		for i := range replies {
			reply := &replies[i]
			if reply.confirmed {
				continue
			}
			if i == 1 && attempt == 0 {
				out.DECZeroMS = time.Now().UnixMilli()
			}
			if !reply.sent && startPending == nil {
				reply.bufferedBeforeSend = r.Buffered()
			}
			out.ZeroAttempts[i]++
			sent := writeJog(conn, reply.request)
			if startPending != nil {
				ack := <-startPending
				startPending = nil
				out.StartAck = !ack.IsZero()
				if out.StartAck {
					out.StartAckMS = ack.UnixMilli()
				}
			}
			// The start and RA zero share an ACK. After a missing startup
			// response, RA remains ambiguous. DEC has independent identifiers.
			if i == 0 && (dirty || !out.StartAck) {
				continue
			}
			reply.sent = reply.sent || sent
			if !reply.sent {
				continue
			}
			timeout := frames.zeroTimeout
			if i == 0 {
				timeout = 500 * time.Millisecond
			}
			if conn.SetReadDeadline(time.Now().Add(timeout)) == nil {
				waitTrackingZero(r, &replies, i)
			}
		}
	}
	out.RA, out.DEC = replies[0].confirmed, replies[1].confirmed
	out.RAZeroAckMS, out.DECZeroAckMS = replies[0].ackAt, replies[1].ackAt
	out.EndMS = time.Now().UnixMilli()
}
