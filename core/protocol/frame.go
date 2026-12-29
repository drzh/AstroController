// Package protocol implements bounded AUX framing and the read-only query allowlist.
package protocol

import (
	"bufio"
	"errors"
)

const (
	App       = 0x20
	RA        = 0x10
	DEC       = 0x11
	Version   = 0xfe
	Position  = 1
	maxLength = 32
)

type Frame struct {
	From, To, Command byte
	Data              []byte
}

func (f Frame) Query() bool {
	return f.From == App && (f.To == RA || f.To == DEC) && (f.Command == Version || f.Command == Position) && len(f.Data) == 0
}

func (f Frame) Encode() ([]byte, error) {
	if len(f.Data) > maxLength-3 {
		return nil, errors.New("oversize")
	}
	p := append([]byte{0x3b, byte(len(f.Data) + 3), f.From, f.To, f.Command}, f.Data...)
	var sum byte
	for _, b := range p[1:] {
		sum += b
	}
	return append(p, -sum), nil
}

// Read discards one byte at a time on malformed input. Connection deadlines
// bound waits for incomplete frames. Returned payloads own their storage.
func Read(r *bufio.Reader) (Frame, error) {
	return read(r, true)
}

// ReadStrict aborts at the first malformed byte. A diagnostic write must
// never proceed after resynchronizing a corrupt response stream.
func ReadStrict(r *bufio.Reader) (Frame, error) {
	return read(r, false)
}

func read(r *bufio.Reader, resync bool) (Frame, error) {
	for {
		b, err := r.Peek(2)
		if err != nil {
			return Frame{}, err
		}
		n := int(b[1])
		if b[0] != 0x3b || n < 3 || n > maxLength {
			if !resync {
				return Frame{}, errors.New("invalid AUX header")
			}
			r.Discard(1)
			continue
		}
		b, err = r.Peek(n + 3)
		if err != nil {
			return Frame{}, err
		}
		var sum byte
		for _, v := range b[1:] {
			sum += v
		}
		if sum != 0 {
			if !resync {
				return Frame{}, errors.New("invalid AUX checksum")
			}
			r.Discard(1)
			continue
		}
		f := Frame{b[2], b[3], b[4], append([]byte(nil), b[5:n+2]...)}
		r.Discard(n + 3)
		return f, nil
	}
}
