package mount

import "context"

// No motion method is exposed to the diagnostic loop.
type PositionProbe interface {
	ProbePosition(context.Context, Axis) ProbeRow
}

type ProbeRow struct {
	Axis    string  `json:"axis"`
	Tx      string  `json:"tx"`
	Echo    string  `json:"echo"`
	RX      string  `json:"rx"`
	TxAt    int64   `json:"txAt"`
	EchoAt  int64   `json:"echoAt"`
	RXAt    int64   `json:"rxAt"`
	RTT     int64   `json:"rttMs"`
	Status  string  `json:"status"`
	Timeout bool    `json:"timeout"`
	Count   *uint32 `json:"count"`
	Delta   int     `json:"deltaCounts"`
}
