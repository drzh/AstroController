package simulator

import (
	"astrocontroller/core/mount"
	"testing"
	"time"
)

func TestWrapAndStop(t *testing.T) {
	at := time.Unix(0, 0)
	m := Motor{Initial: mount.Position{RA: 359}}
	m.SetRates(at, 3600, -3600)
	m.SetRates(at.Add(2*time.Second), 0, 0)
	if p := m.Position(at.Add(time.Hour)); p.RA != 1 || p.DEC != 358 {
		t.Fatal(p)
	}
}
