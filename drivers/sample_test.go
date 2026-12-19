package drivers_test

import (
	"context"
	"reflect"
	"testing"
	"time"

	"astrocontroller/core/mount"
	"astrocontroller/drivers"
)

func TestSharedReaderContract(t *testing.T) {
	for _, c := range drivers.Catalog() {
		t.Run(c.Driver, func(t *testing.T) {
			var trace drivers.Trace
			reader, done, err := drivers.OpenSample(c.Model, c.Adapter, "", &trace)
			if err != nil {
				t.Fatal(err)
			}
			defer done()
			version := "5.07"
			want := []string{"3b032010fecf", "3b03201001cc", "3b032011fece", "3b03201101cb"}
			if c.Model == "heq5" {
				version = "032F00"
				want = []string{"3a65310d", "3a61310d", "3a6a310d", "3a65320d", "3a61320d", "3a6a320d"}
			}
			for axis, deg := range []float64{90, 270} {
				got := drivers.ReadAxis(t.Context(), reader, mount.Axis(axis))
				if got.Error != "" || got.Version != version || got.Degrees == nil || *got.Degrees != deg || got.SampledAt == 0 {
					t.Fatalf("%+v", got)
				}
			}
			if _, err := reader.Version(t.Context(), 2); err == nil {
				t.Fatal("invalid axis")
			}
			var sent []string
			for _, row := range trace {
				if row.Direction == "tx" {
					sent = append(sent, row.Hex)
				}
			}
			if !reflect.DeepEqual(sent, want) {
				t.Fatal(sent)
			}
			for _, fault := range []string{"ra_invalid", "dec_timeout"} {
				r, closeSample, err := drivers.OpenSample(c.Model, c.Adapter, fault, nil)
				if err != nil {
					t.Fatal(err)
				}
				good, bad := mount.DEC, mount.RA
				code := "invalid_reply"
				if fault == "dec_timeout" {
					good, bad = bad, good
					code = "timeout"
				}
				ctx, cancel := context.WithTimeout(t.Context(), 150*time.Millisecond)
				got := drivers.ReadAxis(ctx, r, bad)
				cancel()
				if got.Error != code || got.Degrees != nil {
					t.Fatalf("%+v", got)
				}
				if drivers.ReadAxis(t.Context(), r, good).Error != "" {
					t.Fatal("lost other axis")
				}
				if drivers.ReadAxis(ctx, r, bad).Error == "" {
					t.Fatal("accepted cancelled result")
				}
				closeSample()
			}
		})
	}
	for _, pair := range [][2]string{{"cg5", "synscan"}, {"heq5", "skyportal"}, {"unknown", "skyportal"}} {
		if _, _, err := drivers.OpenSample(pair[0], pair[1], "", nil); err == nil {
			t.Fatal(pair)
		}
	}
}

type changedBoard struct{ version string }

func (b changedBoard) Version(context.Context, mount.Axis) (string, error) { return b.version, nil }
func (b changedBoard) PositionDegrees(context.Context, mount.Axis) (float64, error) {
	return 0, context.DeadlineExceeded
}

func TestNewFirmwareDoesNotInheritPriorPosition(t *testing.T) {
	r, done, err := drivers.OpenSample("cg5", "skyportal", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer done()
	before := drivers.ReadAxis(t.Context(), r, mount.RA)
	after := drivers.ReadAxis(t.Context(), changedBoard{"5.08"}, mount.RA)
	if before.Version != "5.07" || before.Degrees == nil || after.Version != "5.08" || after.Degrees != nil || after.Error != "timeout" {
		t.Fatal(before, after)
	}
}
