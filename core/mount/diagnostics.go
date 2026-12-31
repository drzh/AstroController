package mount

import (
	"context"
	"time"
)

const DiagnosticDefaultMS = 3000
const DiagnosticLateMS = 400

func ValidDiagnosticTimeout(ms int) bool {
	switch ms {
	case 800, 1500, 3000, 5000:
		return true
	}
	return false
}

// No motion method is exposed to the diagnostic loop.
type PositionProbe interface {
	ProbePosition(context.Context, Axis, time.Duration) ProbeRow
}

type DiagnosticProbe interface {
	PositionProbe
	Close()
}

type ProbeRow struct {
	Axis       string    `json:"axis"`
	Tx         string    `json:"tx"`
	Echo       string    `json:"echo"`
	RX         string    `json:"rx"`
	TxAt       int64     `json:"txAt"`
	EchoAt     int64     `json:"echoAt"`
	RXAt       int64     `json:"rxAt"`
	RTT        int64     `json:"rttMs"`
	EchoMS     int64     `json:"echoDelayMs"`
	IntervalMS int64     `json:"actualIntervalMs"`
	Status     string    `json:"status"`
	Timeout    bool      `json:"timeout"`
	Count      *uint32   `json:"count"`
	Delta      int       `json:"deltaCounts"`
	Remainder  string    `json:"remainingHex,omitempty"`
	Error      string    `json:"readError,omitempty"`
	Sent       time.Time `json:"-"`
}
