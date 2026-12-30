package mount

import (
	"context"
	"time"
)

const JogLimit = 10 * time.Second

type JogFrame struct {
	At        int64  `json:"at"`
	Direction string `json:"direction"`
	Hex       string `json:"hex"`
}

type JogPosition struct {
	At       int64     `json:"at"`
	Count    uint32    `json:"count"`
	Received time.Time `json:"-"`
}

// A rate is fixed for one armed round. The driver owns the stream and
// must attempt manual zero even if the nonzero request has no valid reply.
type JogDevice interface {
	Version(context.Context, Axis) (string, error)
	ManualZero(context.Context, Axis) error
	TrackingZero(context.Context, Axis) error
	Position(context.Context, Axis) (uint32, error)
	Frames() []JogFrame
	Jog(axis Axis, positive bool, rate int, release <-chan struct{}, onStart func()) JogResult
	Close()
}

type JogResult struct {
	CommandIntervalMS int64 `json:"commandIntervalMs"`
	Attempted         bool  `json:"attempted"`
	StartAck          bool  `json:"startAck"`
	RA                bool  `json:"raZeroAck"`
	DEC               bool  `json:"decZeroAck"`
	StartMS           int64 `json:"startAt,omitempty"`
	ZeroMS            int64 `json:"zeroAt,omitempty"`
	EndMS             int64 `json:"endAt,omitempty"`
}
