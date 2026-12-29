// Package drivers registers supported model/adapter combinations.
// Catalog entries provide offline readers. Hardware access is a separate capability.
package drivers

import (
	"astrocontroller/core/mount"
	"astrocontroller/core/transport"
	"astrocontroller/drivers/celestron"
	"astrocontroller/drivers/skywatcher"
)

type Combination struct {
	Model     string `json:"model"`
	Adapter   string `json:"adapter"`
	Driver    string `json:"driver"`
	Network   string `json:"network"`
	Name      string `json:"name"`
	Interface string `json:"interface"`
	Port      int    `json:"port"`
	reader    func(transport.Open) mount.Reader
}

var catalog = []Combination{
	{"cg5", "skyportal", "celestron-aux", "tcp", "CG-5 Advanced GT", "SkyPortal WiFi", 2000, func(open transport.Open) mount.Reader { return celestron.Reader{Open: open} }},
	{"heq5", "synscan", "skywatcher-mc", "udp", "HEQ5 SynScan", "SynScan Wi-Fi", 11880, func(open transport.Open) mount.Reader { return skywatcher.Reader{Open: open} }},
}

func Catalog() []Combination { return append([]Combination(nil), catalog...) }
func Lookup(model, adapter string) (Combination, bool) {
	for _, v := range catalog {
		if v.Model == model && v.Adapter == adapter {
			return v, true
		}
	}
	return Combination{}, false
}
