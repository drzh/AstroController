package celestron

import (
	"bufio"
	"bytes"
	"testing"
	"time"

	"astrocontroller/core/protocol"
)

// The v0.7.8 checklist supplied timings and outcomes, rather than the raw files.
// These are synthetic frames for the reported order and millisecond offsets.
func stopScenario(t *testing.T, startRTT int, duration int) (*Book, func(int, bool, byte, []byte)) {
	t.Helper()
	stop := time.UnixMilli(1798750000000)
	book := &Book{generation: 7, deadline: stop.Add(StopTimeout)}
	frame := func(ms int, tx bool, axis byte, payload []byte) {
		cmd := book.zeroCommand(int(axis - protocol.RA))
		f := protocol.Frame{From: protocol.App, To: axis, Command: cmd, Data: payload}
		if len(payload) == 1 {
			f.From, f.To = f.To, f.From
		}
		at := stop.Add(time.Duration(ms) * time.Millisecond)
		raw, err := f.Encode()
		if err != nil {
			t.Fatal(err)
		}
		if tx {
			book.send(raw, at, 0).written = true
		} else {
			f, err := protocol.ReadStrict(bufio.NewReader(bytes.NewReader(raw)))
			if err != nil {
				t.Fatal(err)
			}
			book.receive(7, f, at)
		}
	}
	word := []byte{0, 0x3b, 0xb7}
	frame(-duration, true, protocol.RA, word)
	frame(-duration+startRTT, false, protocol.RA, word)
	frame(-duration+startRTT, false, protocol.RA, []byte{1})
	return book, frame
}

func TestReportedStopCaseA(t *testing.T) {
	book, frame := stopScenario(t, 182, 16287)
	z, ack := []byte{0, 0, 0}, []byte{1}
	frame(0, true, protocol.RA, z)
	frame(501, true, protocol.DEC, z)
	// Millisecond wall times are truncated independently of measured RTT.
	book.Attempts[1].sent = book.Attempts[1].sent.Add(time.Microsecond)
	frame(2501, true, protocol.RA, z)
	frame(2840, false, protocol.RA, z)
	frame(2840, false, protocol.RA, ack)
	frame(2840, false, protocol.DEC, z)
	frame(2840, false, protocol.DEC, ack)
	if book.confirmed(0) || book.Ambiguous != 1 || !book.equivalent[0].IsZero() ||
		book.Attempts[1].Status != "late" || book.Attempts[1].RTT != 2338 {
		t.Fatal(book)
	}
}

func TestReportedStopCaseB(t *testing.T) {
	book, frame := stopScenario(t, 45, 29843)
	z, ack := []byte{0, 0, 0}, []byte{1}
	frame(0, true, protocol.RA, z)
	frame(43, false, protocol.RA, z)
	frame(43, false, protocol.RA, ack)
	frame(43, true, protocol.DEC, z)
	frame(68, false, protocol.DEC, z)
	frame(68, false, protocol.DEC, ack)
	if !book.confirmed(0) || !book.confirmed(1) || len(book.Attempts) != 2 || book.Ambiguous != 0 ||
		book.Attempts[0].RTT != 43 || book.Attempts[1].RTT != 25 || book.Attempts[1].Ack-book.RATx != 68 {
		t.Fatal(book)
	}
}

func TestEquivalentStopAckEvidence(t *testing.T) {
	for _, mode := range []string{"single", "duplicate", "old_generation", "after_deadline", "older_exchange"} {
		t.Run(mode, func(t *testing.T) {
			b, frame := stopScenario(t, 45, 29843)
			z, ack := []byte{0, 0, 0}, []byte{1}
			frame(0, true, protocol.RA, z)
			if mode == "older_exchange" {
				frame(2, false, protocol.RA, ack) // Unpaired ACK before the current echo.
			}
			frame(3, false, protocol.RA, z)
			frame(700, true, protocol.RA, z)
			if mode == "old_generation" {
				b.receive(6, protocol.Frame{From: protocol.RA, To: protocol.App, Command: 6, Data: ack}, b.deadline.Add(-time.Second))
			} else if mode == "after_deadline" {
				frame(3001, false, protocol.RA, ack)
			} else {
				frame(701, false, protocol.RA, ack)
				if mode == "duplicate" {
					frame(702, false, protocol.RA, z)
					frame(703, false, protocol.RA, ack)
				}
			}
			want := mode == "single" || mode == "duplicate"
			if b.confirmed(0) != want || b.Attempts[0].Ack != 0 || b.Attempts[1].Ack != 0 {
				t.Fatal(b)
			}
			if want && (b.Attempts[0].Status != "equivalent_zero_ack" || b.Attempts[1].Status != "equivalent_zero_ack") {
				t.Fatal(b.Attempts)
			}
		})
	}
}
