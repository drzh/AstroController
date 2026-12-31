package drivers

import (
	"context"
	"encoding/hex"
	"net"
	"sync"
	"time"

	"astrocontroller/core/mount"
	"astrocontroller/core/protocol"
	"astrocontroller/drivers/celestron"
)

type JogLink struct {
	ZeroProbe
	stream *jogStream
}

func NewJogLink(conn net.Conn) *JogLink {
	stream := &jogStream{Conn: conn}
	return &JogLink{ZeroProbe: ZeroProbe{Conn: stream}, stream: stream}
}

// ObserveFrames installs an in-memory sink before the first device exchange.
func (link *JogLink) ObserveFrames(fn func(mount.JogFrame)) { link.stream.observe = fn }

func (link *JogLink) TrackingZero(ctx context.Context, axis mount.Axis) error {
	return celestron.TrackingZero(ctx, link.Conn, protocol.RA+byte(axis))
}

func (link *JogLink) Position(ctx context.Context, axis mount.Axis) (uint32, error) {
	return celestron.JogPosition(ctx, link.Conn, protocol.RA+byte(axis))
}

func (link *JogLink) SiderealNorth(trial mount.SiderealTrial, stop <-chan struct{}, started func()) mount.JogResult {
	// Only count complete writes after preflight. A failed write may leave
	// no TX evidence even when the driver attempted a stop.
	first := len(link.stream.frames)
	result := celestron.RunSidereal(link.Conn, trial, stop, started)
	for _, frame := range link.stream.frames[first:] {
		if frame.Direction != "tx" {
			continue
		}
		switch frame.Hex {
		case "3b06201006000000c4", "3b06201107000000c2":
			result.FirstStopTxAt = frame.At
			return result
		}
	}
	return result
}

func (link *JogLink) Jog(axis mount.Axis, positive bool, rate int, release <-chan struct{}, started func()) mount.JogResult {
	return celestron.JogOnce(link.Conn, axis, positive, rate, release, started)
}

func (link *JogLink) Close() { link.Conn.Close() }

// Record bytes at the socket boundary, including bad replies. A release can
// write zero while the start ACK is being read. Never lock across network I/O.
type jogStream struct {
	net.Conn
	mu      sync.Mutex
	frames  []mount.JogFrame
	pending []byte
	lastRX  time.Time
	observe func(mount.JogFrame)
}

func (s *jogStream) add(at time.Time, direction string, b []byte) {
	frame := mount.JogFrame{At: at.UnixMilli(), Recorded: at, Direction: direction, Hex: hex.EncodeToString(b)}
	s.frames = append(s.frames, frame)
	if s.observe != nil && direction != "tx" {
		s.observe(frame)
	}
}

func (s *jogStream) Write(b []byte) (int, error) {
	s.mu.Lock()
	index := len(s.frames)
	sent := time.Now()
	s.add(sent, "tx", b)
	s.mu.Unlock()
	n, err := s.Conn.Write(b)
	if n > 0 && s.observe != nil {
		frame := mount.JogFrame{At: sent.UnixMilli(), Recorded: sent, Direction: "tx", Hex: hex.EncodeToString(b[:n])}
		s.observe(frame)
	}
	if n < len(b) {
		s.mu.Lock()
		if n == 0 {
			s.frames = append(s.frames[:index], s.frames[index+1:]...)
		} else {
			s.frames[index].Hex = hex.EncodeToString(b[:n])
		}
		s.mu.Unlock()
	}
	return n, err
}

func (s *jogStream) Read(b []byte) (int, error) {
	n, err := s.Conn.Read(b)
	if n == 0 {
		return n, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastRX = time.Now()
	s.pending = append(s.pending, b[:n]...)
	// Preserve split and coalesced frames. This is only a log, the strict
	// protocol reader separately validates checksum, ordering and identity.
	for len(s.pending) >= 2 {
		size := int(s.pending[1]) + 3
		if s.pending[0] != 0x3b || size < 6 || size > 35 {
			s.add(s.lastRX, "rx", s.pending)
			s.pending = nil
			break
		}
		if len(s.pending) < size {
			break
		}
		direction := "rx"
		if s.pending[2] == protocol.App {
			direction = "echo"
		}
		s.add(s.lastRX, direction, s.pending[:size])
		s.pending = s.pending[size:]
	}
	return n, err
}

// Called after the last exchange, when the reader and writer have returned.
func (link *JogLink) Frames() []mount.JogFrame {
	s := link.stream
	if len(s.pending) > 0 {
		s.add(s.lastRX, "rx", s.pending)
		s.pending = nil
	}
	return s.frames
}

// DiagnosticLink owns one socket and exposes only the position command.
type DiagnosticLink struct{ conn net.Conn }

func NewDiagnosticLink(conn net.Conn) *DiagnosticLink { return &DiagnosticLink{conn: conn} }
func (link *DiagnosticLink) Close()                   { _ = link.conn.Close() }

func (link *DiagnosticLink) ProbePosition(ctx context.Context, axis mount.Axis, limit time.Duration) mount.ProbeRow {
	// Diagnostics exports the raw query rows directly. Avoid recording a
	// second copy of every frame in the motion trace.
	return celestron.ProbePosition(ctx, link.conn, axis, limit)
}
