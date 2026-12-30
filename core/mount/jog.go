package mount

import (
	"context"
	"time"
)

const JogLimit = 10 * time.Second

// Request zero early so the watchdog tick and scheduler have headroom
// within the 30 s trial. This is a host deadline, not a motor watchdog.
const SiderealStopAfter = 30*time.Second - 100*time.Millisecond

// The authorized stages share a 100 ms scheduling margin.
func SiderealLimit(seconds int) time.Duration {
	switch seconds {
	case 0, 30:
		return SiderealStopAfter
	case 60, 120, 300:
		return time.Duration(seconds)*time.Second - 100*time.Millisecond
	}
	return 0
}

type TrackingSample struct {
	Axis      string `json:"axis"`
	RequestMS int64  `json:"requestAt"`
	At        int64  `json:"sampleAt"`
	ElapsedMS int64  `json:"elapsedMs"`
	Count     uint32 `json:"count"`
}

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
// must attempt the matching zeros even if the nonzero request has no valid reply.
type JogDevice interface {
	Version(context.Context, Axis) (string, error)
	ManualZero(context.Context, Axis) error
	TrackingZero(context.Context, Axis) error
	Position(context.Context, Axis) (uint32, error)
	Frames() []JogFrame
	SiderealNorth(seconds int, stop <-chan struct{}, started func()) JogResult
	Jog(axis Axis, positive bool, rate int, release <-chan struct{}, onStart func()) JogResult
	Close()
}

type JogResult struct {
	ZeroAttempts      [2]int            `json:"zeroAttempts"`
	Samples           *[]TrackingSample `json:"trackingSamples,omitempty"`
	SampleFault       bool              `json:"sampleFault,omitempty"`
	StartAckMS        int64             `json:"startAckAt,omitempty"`
	RAZeroAckMS       int64             `json:"raZeroAckAt,omitempty"`
	DECZeroMS         int64             `json:"decZeroAt,omitempty"`
	DECZeroAckMS      int64             `json:"decZeroAckAt,omitempty"`
	CommandIntervalMS int64             `json:"commandIntervalMs"`
	Attempted         bool              `json:"attempted"`
	StartAck          bool              `json:"startAck"`
	RA                bool              `json:"raZeroAck"`
	DEC               bool              `json:"decZeroAck"`
	StartMS           int64             `json:"startAt,omitempty"`
	ZeroMS            int64             `json:"zeroAt,omitempty"`
	EndMS             int64             `json:"endAt,omitempty"`
}
