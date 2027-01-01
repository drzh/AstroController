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
	return TrackingDurationLimit(seconds, false)
}

// Long durations are reserved for isolated simulation. The live command
// path always asks for the live policy.
func TrackingDurationLimit(seconds int, simulation bool) time.Duration {
	switch seconds {
	case 0, 30:
		return SiderealStopAfter
	case 600, 900, 1800, 3600:
		if simulation {
			return time.Duration(seconds) * time.Second
		}
	case 60, 120, 300:
		return time.Duration(seconds)*time.Second - 100*time.Millisecond
	}
	return 0
}

type TrackingSample struct {
	SampleID        int     `json:"sampleId,omitempty"`
	Generation      int     `json:"connectionGeneration,omitempty"`
	Status          string  `json:"sampleStatus,omitempty"`
	ResponseAt      int64   `json:"responseAt,omitempty"`
	RawEncoderCount *uint32 `json:"rawEncoderCount,omitempty"`
	Axis            string  `json:"axis"`
	RTTMS           int64   `json:"rttMs"`
	RequestMS       int64   `json:"requestAt"`
	At              int64   `json:"sampleAt"`
	ElapsedMS       int64   `json:"elapsedMs"`
	Count           uint32  `json:"count"`
}

type JogFrame struct {
	Recorded  time.Time `json:"-"`
	At        int64     `json:"at"`
	Direction string    `json:"direction"`
	Hex       string    `json:"hex"`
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
	SiderealNorth(trial SiderealTrial, stop <-chan struct{}, started func()) JogResult
	Jog(axis Axis, positive bool, rate int, release <-chan struct{}, onStart func()) JogResult
	Close()
}

// AxisStop records socket writes separately from the attribution of replies.
type AxisStop struct {
	WrittenAt int64  `json:"writtenAt,omitempty"`
	EchoAt    int64  `json:"echoAt,omitempty"`
	AckAt     int64  `json:"ackAt,omitempty"`
	AckStatus string `json:"ackStatus,omitempty"`
}

type SampleIssue struct {
	SampleID        int    `json:"sampleId"`
	Generation      int    `json:"connectionGeneration"`
	Axis            string `json:"axis"`
	Status          string `json:"sampleStatus"`
	Reason          string `json:"missingReason"`
	RequestAt       int64  `json:"requestAt,omitempty"`
	At              int64  `json:"at"`
	RecoveryEventID int    `json:"recoveryEventId,omitempty"`
}

type JogResult struct {
	SampleIssues            *[]SampleIssue    `json:"sampleIssues,omitempty"`
	Policy                  string            `json:"samplingPolicy,omitempty"`
	StopAxes                [2]AxisStop       `json:"stopAxes"`
	StopDeadlineAt          int64             `json:"stopDeadlineAt,omitempty"`
	ZeroConfirmedAt         int64             `json:"zeroConfirmedAt,omitempty"`
	StopConfirmationMS      int64             `json:"stopConfirmationMs,omitempty"`
	PositionStreamUncertain bool              `json:"positionStreamUncertain,omitempty"`
	StopLatencyMS           int64             `json:"stopLatencyMs,omitempty"`
	TimeoutReason           string            `json:"timeoutReason,omitempty"`
	FirstStopTxAt           int64             `json:"firstStopTxAt,omitempty"`
	ZeroAttempts            [2]int            `json:"zeroAttempts"`
	Samples                 *[]TrackingSample `json:"trackingSamples,omitempty"`
	SampleFault             bool              `json:"sampleFault,omitempty"`
	StartAckMS              int64             `json:"startAckAt,omitempty"`
	RAZeroAckMS             int64             `json:"raZeroAckAt,omitempty"`
	DECZeroMS               int64             `json:"decZeroAt,omitempty"`
	DECZeroAckMS            int64             `json:"decZeroAckAt,omitempty"`
	CommandIntervalMS       int64             `json:"commandIntervalMs"`
	Attempted               bool              `json:"attempted"`
	StartAck                bool              `json:"startAck"`
	RA                      bool              `json:"raZeroAck"`
	DEC                     bool              `json:"decZeroAck"`
	StartMS                 int64             `json:"startAt,omitempty"`
	ZeroMS                  int64             `json:"zeroAt,omitempty"`
	EndMS                   int64             `json:"endAt,omitempty"`
}

// Profile names are the only selectable input. No raw register writes.
type SiderealTrial struct {
	Generation uint64
	Seconds    int
	Profile    string
	Progress   func(JogResult)
}

func SiderealWord(profile string) uint32 {
	switch profile {
	case "Original":
		return 0x003bb7
	case "Calibration A":
		return 0x003c28
	case "Calibration B":
		return 0x003c29
	case "Calibration C":
		return 0x003c2a
	}
	return 0
}
