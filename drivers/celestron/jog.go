package celestron

import (
	"bufio"
	"bytes"
	"net"
	"time"

	"astrocontroller/core/mount"
	"astrocontroller/core/protocol"
)

// Stopping always uses MC_MOVE_POS with a single zero, even for negative motion.
func jogFrame(axis byte, positive bool, rate byte) []byte {
	cmd := byte(0x24)
	if !positive && rate != 0 {
		cmd = 0x25
	}
	b, _ := (protocol.Frame{From: protocol.App, To: axis, Command: cmd, Data: []byte{rate}}).Encode()
	return b
}

func writeJog(conn net.Conn, frame []byte) bool {
	if conn.SetWriteDeadline(time.Now().Add(120*time.Millisecond)) != nil {
		return false
	}
	n, err := conn.Write(frame)
	return err == nil && n == len(frame)
}

// A positive start and a stop can share an ACK. The exact echo of the
// corresponding payload must precede each distinct response in wire order.
func readJog(r *bufio.Reader, request []byte) bool {
	f, err := protocol.ReadStrict(r)
	if err != nil {
		return false
	}
	raw, err := f.Encode()
	if err != nil || !bytes.Equal(raw, request) {
		return false
	}
	ack, err := protocol.ReadStrict(r)
	return err == nil && ack.From == request[3] && ack.To == protocol.App &&
		ack.Command == request[4] && bytes.Equal(ack.Data, []byte{1})
}

// JogOnce has one writer. An early release can interrupt waiting for a
// start reply without cancelling the socket needed for both zero writes.
func JogOnce(conn net.Conn, axis mount.Axis, positive bool, rate int, release <-chan struct{}, started func()) (out mount.JogResult) {
	if (axis != mount.RA && axis != mount.DEC) || rate < 1 || rate > 9 {
		return out
	}
	first, other := byte(protocol.RA), byte(protocol.DEC)
	if axis == mount.DEC {
		first, other = other, first
	}
	return runMotion(conn, motionFrames{
		start:  jogFrame(first, positive, byte(rate)),
		stop:   jogFrame(first, true, 0),
		second: jogFrame(other, true, 0),
		limit:  mount.JogLimit, zeroTimeout: 650 * time.Millisecond,
	}, release, started)
}

// SiderealNorth uses the exact RA request from SkyPortal stream 5 packet 369.
// No caller-supplied rate, direction or motor address enters this path.
func SiderealNorth(conn net.Conn, stop <-chan struct{}, started func()) mount.JogResult {
	return SiderealTrial(conn, 30, stop, started)
}

func SiderealTrial(conn net.Conn, seconds int, stop <-chan struct{}, started func()) mount.JogResult {
	return RunSidereal(conn, mount.SiderealTrial{Seconds: seconds, Profile: "Original"}, stop, started)
}

func RunSidereal(conn net.Conn, trial mount.SiderealTrial, stop <-chan struct{}, started func()) mount.JogResult {
	word := mount.SiderealWord(trial.Profile)
	if word == 0 {
		return mount.JogResult{}
	}
	limit := mount.SiderealLimit(trial.Seconds)
	if limit == 0 {
		return mount.JogResult{}
	}
	start, _ := (protocol.Frame{From: protocol.App, To: protocol.RA, Command: 0x06, Data: []byte{byte(word >> 16), byte(word >> 8), byte(word)}}).Encode()
	ra, _ := trackingZeroFrame(protocol.RA)
	dec, _ := trackingZeroFrame(protocol.DEC)
	first, _ := ra.Encode()
	second, _ := dec.Encode()
	return runMotion(conn, motionFrames{
		start: start, stop: first, second: second,
		limit: limit, progress: trial.Progress, sample: true, tracking: true, zeroTimeout: 2 * time.Second,
	}, stop, started)
}

type motionFrames struct {
	progress            func(mount.JogResult)
	sample, tracking    bool
	start, stop, second []byte
	limit, zeroTimeout  time.Duration
}

// Keep the stream open for priority zero writes even when the supervisor
// cancels preflight or the foreground lease expires during the start ACK.
func runMotion(conn net.Conn, frames motionFrames, release <-chan struct{}, started func()) (out mount.JogResult) {
	start, stop, second := frames.start, frames.stop, frames.second
	r := bufio.NewReaderSize(conn, 64)
	if conn.SetReadDeadline(time.Now().Add(300*time.Millisecond)) != nil {
		return out
	}
	select {
	case <-release:
		return out
	default:
	}
	out.Attempted = true
	startTime := time.Now()
	out.StartMS = startTime.UnixMilli()
	var samplePending <-chan sampleReply
	var pending chan time.Time
	var dirty bool
	if writeJog(conn, start) {
		pending = make(chan time.Time, 1)
		go func(done chan<- time.Time) {
			var ack time.Time
			if readJog(r, start) {
				ack = time.Now()
			}
			done <- ack
		}(pending)
		select {
		case <-release:
		case ack := <-pending:
			pending = nil
			out.StartAck = !ack.IsZero()
			if out.StartAck {
				out.StartAckMS = ack.UnixMilli()
			}
			dirty = r.Buffered() != 0
			if out.StartAck && !dirty {
				started()
				// Watch for EOF or unsolicited bytes during the hold. Never
				// consume a stop response while this monitor is active.
				if frames.sample {
					samplePending = sampleHold(conn, r, startTime, frames.limit, release, &out, frames.progress)
				} else if conn.SetReadDeadline(startTime.Add(frames.limit)) == nil {
					lost := make(chan struct{})
					go func() { _, _ = r.Peek(1); close(lost) }()
					select {
					case <-release:
						_ = conn.SetReadDeadline(time.Now())
						<-lost
					case <-lost:
					}
				}
			}
		}
	}
	// Always try the moving axis first, including after lost start ACK or
	// partial write. Do not wait for the start reply before writing zero.
	zeroTime := time.Now()
	out.ZeroMS = zeroTime.UnixMilli()
	out.CommandIntervalMS = zeroTime.Sub(startTime).Milliseconds()
	// Never credit bytes already buffered before we requested a stop.
	// Only the pending reader may access r during an early stop.
	if frames.tracking {
		// Join the only active reader before writing zeros. Expiring its
		// deadline leaves partial frames in the same buffer for shutdown.
		if samplePending != nil {
			_ = conn.SetReadDeadline(time.Now())
			reply := <-samplePending
			if reply.ok {
				*out.Samples = append(*out.Samples, reply.sample)
			}
		}
		stopTracking(conn, r, frames, &out, dirty, pending)
		return out
	}
	clean := pending != nil || r.Buffered() == 0
	sent := writeJog(conn, stop)
	if pending != nil {
		ack := <-pending
		out.StartAck = !ack.IsZero()
	}
	matched := clean && out.StartAck && sent && conn.SetReadDeadline(time.Now().Add(frames.zeroTimeout)) == nil && readJog(r, stop) && r.Buffered() == 0
	sent = writeJog(conn, second)
	secondAck := matched && sent && conn.SetReadDeadline(time.Now().Add(frames.zeroTimeout)) == nil && readJog(r, second) && r.Buffered() == 0
	if start[3] == protocol.RA {
		out.RA, out.DEC = matched, secondAck
	} else {
		out.DEC, out.RA = matched, secondAck
	}
	out.EndMS = time.Now().UnixMilli()
	return out
}
