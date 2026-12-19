package protocol

import (
	"bufio"
	"bytes"
	"testing"
	"testing/iotest"
)

func TestStream(t *testing.T) {
	gold := []byte{0x3b, 3, 0x20, 0x10, 0xfe, 0xcf}
	f := Frame{App, RA, Version, nil}
	if b, err := f.Encode(); err != nil || !bytes.Equal(b, gold) {
		t.Fatal(b)
	}
	bad := []byte{0x01, 0x3b, 0xff, 0x3b, 2, 0x3b, 3, 0x20, 0x10, 0xfe, 0}
	stream := append(append(bad, gold...), gold...)
	r := bufio.NewReader(iotest.OneByteReader(bytes.NewReader(stream)))
	for range 2 {
		got, err := Read(r)
		if err != nil || !got.Query() || got.To != RA || got.Command != Version {
			t.Fatal(got, err)
		}
	}
	if _, err := Read(r); err == nil {
		t.Fatal("expected EOF")
	}
	if _, err := (Frame{Data: make([]byte, 30)}).Encode(); err == nil {
		t.Fatal("oversize")
	}
}
