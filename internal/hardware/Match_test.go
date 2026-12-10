package hardware_test

import (
	"path/filepath"
	"testing"

	"github.com/mp-lb/fitout/internal/hardware"
	"github.com/mp-lb/fitout/internal/hardware/hardwaretest"
)

func TestPresent(t *testing.T) {
	hardwaretest.Fake(t, [3]string{"0x8086", "0x7a4c", "0x060400"}, [3]string{"0x10de", "0x2788", "0x030000"})
	cases := []struct {
		m    hardware.Match
		want bool
	}{
		{hardware.Match{Vendor: "10de"}, true},
		{hardware.Match{Vendor: "10DE", Class: "03"}, true},
		{hardware.Match{Vendor: "10de", Class: "0302"}, false},
		{hardware.Match{Vendor: "10de", Device: "2788"}, true},
		{hardware.Match{Vendor: "10de", Device: "2803"}, false},
		{hardware.Match{Vendor: "1002", Class: "03"}, false},
		{hardware.Match{Vendor: "8086", Class: "03"}, false},
	}
	for _, c := range cases {
		if got := hardware.Present(c.m); got != c.want {
			t.Errorf("Present(%+v) = %v, want %v", c.m, got, c.want)
		}
	}
}

func TestNothingMatchesWithoutDevices(t *testing.T) {
	old := hardware.Devices
	hardware.Devices = filepath.Join(t.TempDir(), "missing")
	t.Cleanup(func() { hardware.Devices = old })
	if hardware.Present(hardware.Match{Vendor: "10de"}) {
		t.Fatal("matched with no devices")
	}
}
