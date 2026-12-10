// Package hardware finds the devices in this computer, so a layer can be
// offered only where its hardware is present (a driver).
package hardware

import (
	"os"
	"path/filepath"
	"strings"
)

// Devices is the folder of PCI devices (Linux sysfs). Tests point it elsewhere.
var Devices = "/sys/bus/pci/devices"

// Match describes a PCI device by hex ids, as lspci -nn shows them. Vendor
// is required; Device and Class narrow it. Class matches as a prefix, so
// "03" is any display controller and "0300" a VGA one.
type Match struct {
	Vendor string `yaml:"vendor"`
	Device string `yaml:"device"`
	Class  string `yaml:"class"`
}

// Present reports whether a device in this computer matches. With no PCI
// devices to read (macOS), nothing matches.
func Present(m Match) bool {
	dirs, err := os.ReadDir(Devices)
	if err != nil {
		return false
	}
	for _, d := range dirs {
		dir := filepath.Join(Devices, d.Name())
		if read(dir, "vendor") == normal(m.Vendor) &&
			(m.Device == "" || read(dir, "device") == normal(m.Device)) &&
			strings.HasPrefix(read(dir, "class"), normal(m.Class)) {
			return true
		}
	}
	return false
}

func read(dir, name string) string {
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return ""
	}
	return normal(string(data))
}

func normal(s string) string {
	return strings.TrimPrefix(strings.ToLower(strings.TrimSpace(s)), "0x")
}
