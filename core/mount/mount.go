package mount

import "time"

type Position struct {
	RA  float64 `json:"ra"`
	DEC float64 `json:"dec"`
}

// Rates holds the signed speeds actually used to integrate simulated axis
// positions, in arcseconds per second. These are not physical measurements.
type Rates struct {
	RA  float64 `json:"ra"`
	DEC float64 `json:"dec"`
}

// Confirmation describes which simulated axes acknowledged the last target.
type Confirmation struct {
	RA  bool `json:"ra"`
	DEC bool `json:"dec"`
}

func (c Confirmation) Both() bool { return c.RA && c.DEC }

type Controller interface {
	Rates() Rates
	Position(time.Time) Position
	SetRates(at time.Time, ra, dec float64) Confirmation
	Versions() [2]string
}
