package mount

import "context"

// JogDevice has a single fixed low speed. The driver owns the stream and
// must attempt manual zero even if the nonzero request has no valid reply.
type JogDevice interface {
	Version(context.Context, Axis) (string, error)
	ManualZero(context.Context, Axis) error
	Jog(axis Axis, positive bool, release <-chan struct{}, onStart func()) JogResult
	Close()
}

type JogResult struct {
	Attempted bool  `json:"attempted"`
	StartAck  bool  `json:"startAck"`
	RA        bool  `json:"raZeroAck"`
	DEC       bool  `json:"decZeroAck"`
	StartMS   int64 `json:"startAt,omitempty"`
	ZeroMS    int64 `json:"zeroAt,omitempty"`
	EndMS     int64 `json:"endAt,omitempty"`
}
