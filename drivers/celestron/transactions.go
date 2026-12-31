package celestron

import (
	"astrocontroller/core/mount"
	"astrocontroller/core/protocol"
	"bytes"
	"encoding/hex"
	"time"
)

const (
	StartTimeout    = 300 * time.Millisecond
	PositionTimeout = 3 * time.Second
	RAStopTimeout   = 500 * time.Millisecond
	DECStopTimeout  = 2 * time.Second
	StopTimeout     = 3 * time.Second
	WriteTimeout    = 120 * time.Millisecond
	ReadOnlyTimeout = 3 * time.Second
)

type Transaction struct {
	ID            int    `json:"transactionId"`
	Generation    uint64 `json:"transactionGeneration"`
	Kind          string `json:"transactionType"`
	Axis          string `json:"axis"`
	Payload       string `json:"requestPayload"`
	Command       byte   `json:"command"`
	Tx            int64  `json:"txAt"`
	Echo          int64  `json:"echoAt,omitempty"`
	Ack           int64  `json:"ackAt,omitempty"`
	Status        string `json:"transactionStatus"`
	RTT           int64  `json:"rttMs,omitempty"`
	sent          time.Time
	raw           []byte
	blocked       int
	limit         time.Duration
	written       bool
	retryWithEcho bool
	ackTime       time.Time
}

// One book per connection. Local sequence numbers do not travel on AUX.
type Book struct {
	Transactions []*Transaction `json:"transactions"`
	Attempts     []*Transaction `json:"stopAttempts"`
	Late         int            `json:"lateAckCount"`
	Ambiguous    int            `json:"ambiguousAckCount"`
	Unmatched    int            `json:"unmatchedFrameCount"`
	Timeout      string         `json:"timeoutReason,omitempty"`
	StartTx      int64          `json:"startTxAt,omitempty"`
	StartEcho    int64          `json:"startEchoAt,omitempty"`
	RATx         int64          `json:"raZeroTxAt,omitempty"`
	RAEcho       int64          `json:"raZeroEchoAt,omitempty"`
	DECTx        int64          `json:"decZeroTxAt,omitempty"`
	DECEcho      int64          `json:"decZeroEchoAt,omitempty"`
	generation   uint64
	start        *Transaction
	conflict     [2]bool
	equivalent   [2]time.Time
	deadline     time.Time
}

func (b *Book) send(raw []byte, now time.Time, blocked int) *Transaction {
	t := &Transaction{ID: len(b.Transactions) + 1, Generation: b.generation, Axis: "RA", Command: raw[4], Payload: hex.EncodeToString(raw[5 : len(raw)-1]), Tx: now.UnixMilli(), Status: "pending", sent: now, raw: raw, blocked: blocked}
	if raw[3] == protocol.DEC {
		t.Axis = "DEC"
	}
	switch t.Command {
	case protocol.Version:
		t.Kind = "VERSION"
		t.limit = ReadOnlyTimeout
	case protocol.Position:
		t.Kind = "POSITION"
		t.limit = ReadOnlyTimeout
		if b.start != nil && len(b.Attempts) == 0 {
			t.limit = PositionTimeout
		}
	default:
		if t.Payload == "000000" {
			t.Kind = "ZERO"
			t.limit = DECStopTimeout
			if b.start != nil {
				for _, previous := range b.Attempts {
					if previous.raw[3] == raw[3] && previous.written && previous.Echo != 0 && previous.Ack == 0 && bytes.Equal(previous.raw, raw) {
						t.retryWithEcho = true
					}
				}
				b.Attempts = append(b.Attempts, t)
				if t.Axis == "RA" {
					t.limit = RAStopTimeout
					if b.RATx == 0 {
						b.RATx = t.Tx
					}
				} else if b.DECTx == 0 {
					b.DECTx = t.Tx
				}
			}
		} else {
			t.Kind = "START"
			t.limit = StartTimeout
			if b.start != nil {
				// A book must never attribute replies across multiple starts.
				b.conflict = [2]bool{true, true}
			}
			b.start = t
			b.StartTx = t.Tx
		}
	}
	b.Transactions = append(b.Transactions, t)
	return t
}

func (b *Book) receive(generation uint64, f protocol.Frame, now time.Time) {
	if generation != b.generation {
		b.Unmatched++
		return
	}
	raw, _ := f.Encode()
	axis := f.From
	echo := f.From == protocol.App
	if echo {
		axis = f.To
	}
	if axis != protocol.RA && axis != protocol.DEC {
		b.Unmatched++
		return
	}
	i := int(axis - protocol.RA)
	var candidate *Transaction
	var pending int
	for _, t := range b.Transactions {
		if t.blocked > 0 {
			t.blocked -= len(raw)
			continue
		}
		if t.raw[3] != axis || t.Command != f.Command || t.Ack != 0 || t.Status == "write_failed" {
			continue
		}
		pending++
		if echo {
			if t.Echo == 0 && bytes.Equal(raw, t.raw) {
				if candidate != nil {
					// Neither copy has an echo yet. A response cannot identify
					// which send succeeded.
					b.conflict[i] = true
				} else {
					candidate = t
				}
			}
		} else if t.Echo != 0 {
			candidate = t
		}
	}
	if echo {
		if !b.equivalent[i].IsZero() && f.Command == b.zeroCommand(i) {
			b.Unmatched++
			return
		}
		if candidate == nil {
			b.Unmatched++
			// Another nonzero echo during shutdown makes the following RA ACK unsafe.
			if i == 0 && f.Command == 6 && len(b.Attempts) > 0 && !bytes.Equal(f.Data, []byte{0, 0, 0}) {
				b.conflict[i] = true
			}
			return
		}
		candidate.Echo = now.UnixMilli()
		if candidate == b.start {
			b.StartEcho = candidate.Echo
		}
		if candidate.Kind == "ZERO" && b.start != nil {
			if i == 0 && candidate.Tx == b.RATx && b.RAEcho == 0 {
				b.RAEcho = candidate.Echo
			}
			if i == 1 && candidate.Tx == b.DECTx && b.DECEcho == 0 {
				b.DECEcho = candidate.Echo
			}
		}
		return
	}
	if f.To == protocol.App && candidate == nil && pending > 1 && bytes.Equal(f.Data, []byte{1}) {
		b.Ambiguous++
		b.conflict[i] = true
		return
	}
	if f.To == protocol.App && !b.equivalent[i].IsZero() && f.Command == b.zeroCommand(i) && bytes.Equal(f.Data, []byte{1}) {
		b.Unmatched++ // A second ACK cannot confirm an independent transaction.
		return
	}
	if f.To != protocol.App || candidate == nil {
		if len(b.Attempts) > 0 && f.To == protocol.App && f.Command == b.zeroCommand(i) && bytes.Equal(f.Data, []byte{1}) {
			b.conflict[i] = true // An unpaired ACK may belong to an older exchange.
			b.Ambiguous++
		}
		b.Unmatched++
		return
	}
	switch candidate.Kind {
	case "POSITION":
		if len(f.Data) != 3 {
			b.Unmatched++
			return
		}
	case "VERSION":
		if len(f.Data) != 2 {
			b.Unmatched++
			return
		}
	default:
		if !bytes.Equal(f.Data, []byte{1}) {
			b.Unmatched++
			return
		}
		// A complete ordered START pair may arrive after ZERO TX. Once a
		// second echo precedes the first ACK there is no wire-level identity.
		if pending > 1 {
			if b.equivalentZero(i, f.Command, now) {
				return
			}
			for _, t := range b.Transactions {
				if t != candidate && t.Ack == 0 && t.Command == f.Command && t.raw[3] == axis && t.Status != "write_failed" && (t.Echo != 0 || (t.Kind == "START" && candidate.Kind == "ZERO")) {
					b.conflict[i] = true
				}
			}
		}
		if b.conflict[i] {
			b.Ambiguous++
			candidate.Status = "ambiguous"
			return
		}
	}
	candidate.Ack = now.UnixMilli()
	candidate.ackTime = now
	elapsed := now.Sub(candidate.sent)
	candidate.RTT = elapsed.Milliseconds()
	candidate.Status = "ack"
	cancelledPosition := candidate.Kind == "POSITION" && len(b.Attempts) > 0 && candidate.ID < b.Attempts[0].ID
	if elapsed >= candidate.limit || cancelledPosition {
		candidate.Status = "late"
		b.Late++
	}
}

func (b *Book) zeroCommand(i int) byte {
	return 0x06 + byte(i)
}

// An echo seen before a retry anchors the set on this stream. Two unseen
// requests, an uncertain START or any unsolicited traffic leave a plausible
// alternative source. Keep the ACK at axis level, without assigning it to
// either write, even when another identical ACK follows.
func (b *Book) equivalentZero(i int, command byte, now time.Time) bool {
	if b.start == nil || b.start.Status != "ack" || b.conflict[i] || b.Unmatched != 0 ||
		command != b.zeroCommand(i) {
		return false
	}
	var candidates []*Transaction
	for _, t := range b.Transactions {
		if t.raw[3] != protocol.RA+byte(i) || t.Command != command || t.Ack != 0 {
			continue
		}
		if t.Kind != "ZERO" || t.Payload != "000000" || !t.written ||
			t.ID <= b.start.ID || t.blocked > 0 || t.Status != "pending" {
			return false
		}
		candidates = append(candidates, t)
	}
	if len(candidates) != 2 || !candidates[1].retryWithEcho {
		return false
	}
	b.equivalent[i] = now
	status := "equivalent_zero_ack"
	if !b.deadline.IsZero() && !now.Before(b.deadline) {
		status = "equivalent_zero_ack_late"
		b.Late++
	}
	for _, t := range candidates {
		t.Status = status
	}
	return true
}

func (b *Book) confirmed(i int) bool {
	if b.conflict[i] {
		return false
	}
	if !b.equivalent[i].IsZero() {
		return b.deadline.IsZero() || b.equivalent[i].Before(b.deadline)
	}
	for _, t := range b.Attempts {
		if t.raw[3] == protocol.RA+byte(i) && t.Ack != 0 && (b.deadline.IsZero() || t.ackTime.Before(b.deadline)) {
			return true
		}
	}
	return false
}

// Rebuild the audit log from the socket trace including preflight and
// recheck. This never grants permission to move or overwrites live ACKs.
func Audit(generation uint64, trace []mount.JogFrame) *Book {
	b := &Book{generation: generation}
	for _, v := range trace {
		raw, err := hex.DecodeString(v.Hex)
		var sum byte
		if len(raw) > 0 {
			for _, n := range raw[1:] {
				sum += n
			}
		}
		if err != nil || len(raw) < 6 || raw[0] != 0x3b || int(raw[1])+3 != len(raw) || sum != 0 {
			b.Unmatched++
			continue
		}
		now := v.Recorded
		if now.IsZero() {
			now = time.UnixMilli(v.At)
		}
		if v.Direction == "tx" {
			b.send(raw, now, 0).written = true
		} else {
			b.receive(generation, protocol.Frame{From: raw[2], To: raw[3], Command: raw[4], Data: raw[5 : len(raw)-1]}, now)
		}
	}
	for _, t := range b.Transactions {
		if t.Status == "pending" {
			t.Status = "missing"
		}
		if b.Timeout == "" && t.Status == "late" {
			b.Timeout = t.Axis + "_" + t.Kind
		}
	}
	return b
}
