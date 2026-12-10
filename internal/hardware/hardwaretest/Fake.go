// Package hardwaretest fakes the computer's PCI devices in tests.
package hardwaretest

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/mp-lb/fitout/internal/hardware"
)

// Fake makes hardware see only devices, each "vendor device class" in sysfs
// form (0x10de 0x2788 0x030000), until the test ends.
func Fake(t testing.TB, devices ...[3]string) {
	t.Helper()
	root := t.TempDir()
	for i, d := range devices {
		dir := filepath.Join(root, fmt.Sprintf("0000:%02x:00.0", i))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for j, name := range []string{"vendor", "device", "class"} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(d[j]+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	old := hardware.Devices
	hardware.Devices = root
	t.Cleanup(func() { hardware.Devices = old })
}
