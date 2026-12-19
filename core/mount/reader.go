package mount

import "context"

// Axis identifies a mechanical axis independently of its wire address.
type Axis uint8

const (
	RA Axis = iota
	DEC
)

// Reader has no initialization, motion, or raw-command API.
// Implementations are used serially. Position is a mechanical angle in degrees.
type Reader interface {
	Version(context.Context, Axis) (string, error)
	PositionDegrees(context.Context, Axis) (float64, error)
}
