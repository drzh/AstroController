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

type Controller interface {
	Rates() Rates
	Position(time.Time) Position
	SetRates(at time.Time, ra, dec float64)
	Versions() [2]string
}
