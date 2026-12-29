package simulator

import (
	"astrocontroller/core/mount"
	"math"
	"time"
)

// Motor is accessed exclusively under the supervisor lock.
type Motor struct {
	Firmware [2]string
	Initial  mount.Position
	at       time.Time
	ra, dec  float64
}

func (m *Motor) Rates() mount.Rates  { return mount.Rates{RA: m.ra, DEC: m.dec} }
func (m *Motor) Versions() [2]string { return m.Firmware }
func wrap(deg float64) float64       { return deg - 360*math.Floor(deg/360) }
func (m *Motor) Position(now time.Time) mount.Position {
	seconds := now.Sub(m.at).Seconds()
	return mount.Position{RA: wrap(m.Initial.RA + m.ra*seconds/3600), DEC: wrap(m.Initial.DEC + m.dec*seconds/3600)}
}
func (m *Motor) SetRates(now time.Time, ra, dec float64) mount.Confirmation {
	m.Initial = m.Position(now)
	m.at = now
	m.ra, m.dec = ra, dec
	return mount.Confirmation{RA: true, DEC: true}
}
