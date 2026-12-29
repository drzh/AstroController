package celestron

import (
	"bufio"
	"bytes"
	"net"
	"time"

	"astrocontroller/core/mount"
	"astrocontroller/core/protocol"
)

// Only the Jog build can supply a hardware connection here. No input
// selects a rate, constructs a payload or chooses an AUX destination.
func jogFrame(axis byte, positive, move bool) []byte {
	cmd := byte(0x24)
	rate := byte(0)
	if move {
		rate = 1
		if !positive {
			cmd = 0x25
		}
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
func JogOnce(conn net.Conn, axis mount.Axis, positive bool, release <-chan struct{}, started func()) (out mount.JogResult) {
	if axis != mount.RA && axis != mount.DEC {
		return out
	}
	first, other := byte(protocol.RA), byte(protocol.DEC)
	if axis == mount.DEC {
		first, other = other, first
	}
	start := jogFrame(first, positive, true)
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
	out.StartMS = time.Now().UnixMilli()
	var pending chan bool
	if writeJog(conn, start) {
		pending = make(chan bool, 1)
		go func(done chan<- bool) { done <- readJog(r, start) }(pending)
		select {
		case <-release:
		case out.StartAck = <-pending:
			pending = nil
			if out.StartAck {
				started()
				// Watch for EOF or unsolicited bytes during the hold. Never
				// consume a stop response while this monitor is active.
				if r.Buffered() == 0 && conn.SetReadDeadline(time.Now().Add(2100*time.Millisecond)) == nil {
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
	out.ZeroMS = time.Now().UnixMilli()
	stop := jogFrame(first, true, false)
	sent := writeJog(conn, stop)
	if pending != nil {
		out.StartAck = <-pending
	}
	matched := out.StartAck && sent && conn.SetReadDeadline(time.Now().Add(650*time.Millisecond)) == nil && readJog(r, stop)
	second := jogFrame(other, true, false)
	sent = writeJog(conn, second)
	secondAck := matched && sent && conn.SetReadDeadline(time.Now().Add(650*time.Millisecond)) == nil && readJog(r, second) && r.Buffered() == 0
	if axis == mount.RA {
		out.RA, out.DEC = matched, secondAck
	} else {
		out.DEC, out.RA = matched, secondAck
	}
	out.EndMS = time.Now().UnixMilli()
	return out
}
