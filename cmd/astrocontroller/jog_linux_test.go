//go:build linux && !android

package main

import "testing"

func TestSkyPortalGatewayMustBeOnSelectedInterface(t *testing.T) {
	const routes = "Iface Destination Gateway Flags RefCnt Use Metric Mask\nwlan0 00000000 04030201 0003 0 0 90 00000000\neth0 00000000 0101A8C0 0003 0 0 100 00000000\nwlan1 00030201 04030201 0001 0 0 100 F0FFFFFF\n"
	if !hasPortalDefaultRoute("wlan0", routes) || hasPortalDefaultRoute("eth0", routes) || hasPortalDefaultRoute("wlan1", routes) {
		t.Fatal(routes)
	}
}
