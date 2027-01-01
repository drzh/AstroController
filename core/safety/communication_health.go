package safety

import (
	"slices"
	"time"

	"astrocontroller/core/mount"
)

type CommunicationHealth struct {
	State               string  `json:"state"`
	Policy              string  `json:"policy"`
	LatestQueryAt       int64   `json:"latestQueryAt,omitempty"`
	LatestAckAt         int64   `json:"latestAckAt,omitempty"`
	RTTMS               int64   `json:"rttMs"`
	MedianMS            float64 `json:"medianRttMs"`
	P95MS               int64   `json:"p95RttMs"`
	P99MS               int64   `json:"p99RttMs"`
	WindowSamples       int     `json:"windowSamples"`
	Successes           int     `json:"successfulSamples"`
	Missing             int     `json:"missingSamples"`
	Late                int     `json:"lateReplies"`
	HardTimeouts        int     `json:"hardTimeouts"`
	ConsecutiveTimeouts int     `json:"consecutiveTimeouts"`
	Generation          int     `json:"connectionGeneration"`
	Reconnects          int     `json:"reconnects"`
	Remaining           int     `json:"remainingAttempts"`
	RecoveryStage       string  `json:"recoveryStage,omitempty"`
	OutageMS            int64   `json:"observedOutageMs"`
	StopRequestedAt     int64   `json:"stopRequestedAt,omitempty"`
	StopConfirmedAt     int64   `json:"stopConfirmedAt,omitempty"`
	StopVerification    string  `json:"stopVerification,omitempty"`
}

type linkSample struct{ at, rtt int64 }

type communicationMonitor struct {
	health                      CommunicationHealth
	recent                      []linkSample
	motionSamples, motionIssues int
	stopSeen                    map[*StopObservation]struct{}
	diagnosticOutageMS          int64
	diagnosticRecoveryEvents    int
}

func (m *communicationMonitor) queried(at, rtt int64, status string) {
	switch status {
	case "ok", "late", "recovered":
		m.health.Successes++
		m.health.LatestQueryAt = at
		m.health.RTTMS = rtt
		m.health.ConsecutiveTimeouts = 0
		if status == "late" {
			m.health.Late++
		}
		m.recent = append(m.recent, linkSample{at, rtt})
	case "timeout":
		m.health.HardTimeouts++
		m.health.ConsecutiveTimeouts++
		m.health.Missing++
	case "cancelled":
		return
	default:
		m.health.Missing++
	}
}

func (m *communicationMonitor) motion(result mount.JogResult) {
	if result.Samples != nil {
		all := *result.Samples
		for _, p := range all[m.motionSamples:] {
			status := p.Status
			if status == "" {
				status = "ok"
			}
			m.queried(p.At, p.RTTMS, status)
		}
		m.motionSamples = len(all)
	}
	if result.SampleIssues != nil {
		all := *result.SampleIssues
		for _, p := range all[m.motionIssues:] {
			m.queried(p.At, 0, p.Status)
		}
		m.motionIssues = len(all)
	}
}

func (m *communicationMonitor) snapshot(st JogState, now time.Time) CommunicationHealth {
	m.motion(st.Result)
	v := st.StopVerification
	r := st.Result
	h := &m.health
	h.Policy = "strict_safety"
	if h.Generation == 0 && st.Diagnostics == nil && st.ArmedAt != 0 {
		h.Generation = 1
	}
	h.LatestAckAt = max(h.LatestAckAt, r.StartAckMS, r.ZeroConfirmedAt)
	h.StopRequestedAt, h.StopConfirmedAt = st.StopRequestedAt, r.ZeroConfirmedAt
	if v != nil {
		h.StopVerification = v.Status
		for _, check := range v.Checks {
			for _, ob := range check.Axes {
				if ob == nil {
					continue
				}
				if m.stopSeen == nil {
					m.stopSeen = make(map[*StopObservation]struct{})
				}
				if _, seen := m.stopSeen[ob]; seen {
					continue
				}
				m.stopSeen[ob] = struct{}{}
				status := ob.Result
				if ob.Count != nil {
					status = "ok"
					if ob.RTTMS > mount.DiagnosticLateMS {
						status = "late"
					}
				}
				m.queried(ob.ReplyAt, ob.RTTMS, status)
			}
		}
		if v.Recovery != nil {
			rec := v.Recovery
			h.Generation, h.Remaining, h.RecoveryStage = rec.Generation, rec.Remaining, rec.Stage
			h.Reconnects = len(rec.Attempts)
			if rec.Stage == "verifying" || rec.Stage == "connecting" {
				h.Reconnects++
			}
			end := rec.GapTo
			if end == 0 {
				end = now.UnixMilli()
			}
			h.OutageMS = max(0, end-rec.GapFrom)
			if rec.Outcome != "" && rec.GapTo == 0 {
				h.OutageMS = max(0, rec.StartedAt+rec.DurationMS-rec.GapFrom)
			}
		}
	}
	if d := st.Diagnostics; d != nil {
		h.Policy = "stationary_diagnostics"
		h.Generation, h.Reconnects, h.RecoveryStage = d.ConnectionGeneration, d.ReconnectAttempts, d.RecoveryStatus
		if len(d.RecoveryEvents) > m.diagnosticRecoveryEvents {
			for _, ev := range d.RecoveryEvents[m.diagnosticRecoveryEvents:] {
				m.diagnosticOutageMS += ev.DurationMS
			}
			m.diagnosticRecoveryEvents = len(d.RecoveryEvents)
		}
		h.OutageMS = max(m.diagnosticOutageMS, d.RecoveryDurationMS)
		if d.RecoveryStatus == "backoff" || d.RecoveryStatus == "connecting" || d.RecoveryStatus == "validating" || d.RecoveryStatus == "retesting" {
			h.Remaining = max(0, len(reconnectBackoff)-d.RecoveryAttempt)
			h.OutageMS = m.diagnosticOutageMS + d.RecoveryDurationMS
		}
	}
	cutoff := now.Add(-time.Minute).UnixMilli()
	m.recent = slices.DeleteFunc(m.recent, func(p linkSample) bool { return p.at < cutoff })
	h.WindowSamples = len(m.recent)
	h.MedianMS, h.P95MS, h.P99MS = 0, 0, 0
	if h.WindowSamples > 0 {
		samples := make([]int64, 0, len(m.recent))
		for _, v := range m.recent {
			samples = append(samples, v.rtt)
		}
		slices.Sort(samples)
		n := len(samples)
		h.MedianMS = float64(samples[(n-1)/2]+samples[n/2]) / 2
		h.P95MS = samples[(95*n+99)/100-1]
		h.P99MS = samples[(99*n+99)/100-1]
	}
	switch {
	case st.Phase == "fault":
		h.State = "FAULT_LOCKED"
	case st.Phase == "recovering" || h.RecoveryStage == "backoff" || h.RecoveryStage == "connecting" || h.RecoveryStage == "validating" || h.RecoveryStage == "retesting":
		h.State = "RECOVERING_READ_ONLY"
	case st.Phase == "stopping" && r.TimeoutReason == "POSITION_timeout":
		h.State = "SAMPLE_TIMEOUT"
	case st.Phase == "stopping" && r.TimeoutReason == "tcp_disconnected":
		h.State = "CONNECTION_LOST"
	case st.Phase == "stopping":
		h.State = "STOPPING"
	case st.Phase == "observing" || st.Phase == "sampling" || st.Phase == "measuring":
		h.State = "VERIFYING_STATIONARY"
	case r.ZeroConfirmedAt != 0:
		h.State = "STOP_CONFIRMED"
	case h.P95MS > 100 || h.Missing > 0:
		h.State = "DEGRADED"
	case h.WindowSamples > 0 || h.LatestAckAt != 0:
		h.State = "HEALTHY"
	default:
		h.State = ""
	}
	return *h
}
