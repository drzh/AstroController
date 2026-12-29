package safety_test

import (
	"testing"
	"time"

	"astrocontroller/core/mount"
	"astrocontroller/core/safety"
	"astrocontroller/simulator"
)

func TestMissingAxisAcknowledgment(t *testing.T) {
	for _, fault := range []string{"lost-ra-ack", "lost-dec-ack", "lost-ack"} {
		for _, action := range []string{"release", "stop", "interrupt"} {
			d := setup(t)
			d.do(t, "tracking")
			d.do(t, "manual")
			next := d.intent("simulate")
			next.Fault = fault
			if err := d.Apply("a", next); err != nil {
				t.Fatal(err)
			}
			if d.Apply("a", d.intent(action)) == nil {
				t.Fatal("missing acknowledgement ignored")
			}
			d.now = d.now.Add(time.Second)
			st := d.Status("a")
			if st.Motion != "UNKNOWN" || st.Owner || st.Connection != "FAULT" || st.Confirmed.RA != (fault == "lost-dec-ack") || st.Confirmed.DEC != (fault == "lost-ra-ack") {
				t.Fatal(st)
			}
			if d.Apply("a", d.intent("tracking")) == nil || d.Apply("a", d.intent("authorize")) == nil {
				t.Fatal("unsafe recovery")
			}
			d.do(t, "stop")
			if s := d.Status("a"); !s.Confirmed.Both() || s.Owner || s.Connection != "READ_ONLY" || s.Motion != "OFF" || s.Rate != 0 {
				t.Fatal(s)
			}
		}
	}
}

type partial struct{ simulator.Motor }

func (m *partial) SetRates(now time.Time, ra, dec float64) mount.Confirmation {
	ack := m.Motor.SetRates(now, ra, dec)
	if ra != 0 || dec != 0 {
		ack.DEC = false
	}
	return ack
}
func TestPartialStartRequestsBothZeros(t *testing.T) {
	for _, action := range []string{"manual", "tracking"} {
		m := &partial{simulator.Motor{Firmware: [2]string{"5.07", "5.07"}}}
		d := &demo{now: time.Unix(42, 0)}
		d.Supervisor = safety.New(m, func() time.Time { return d.now })
		d.do(t, "connect")
		d.do(t, "authorize")
		if err := d.Apply("a", d.intent(action)); err == nil || err.Error() != "rate_failed" {
			t.Fatal(err)
		}
		if s := d.Status("a"); s.Owner || s.Motion != "OFF" || !s.Confirmed.Both() || m.Rates() != (mount.Rates{}) {
			t.Fatal(s)
		}
	}
}
