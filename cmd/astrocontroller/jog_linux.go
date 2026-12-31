//go:build linux && !android

package main

import (
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

func portalWiFiGateway(nic *net.Interface) bool {
	base := filepath.Join("/sys/class/net", nic.Name)
	if _, err := os.Stat(filepath.Join(base, "phy80211")); err != nil {
		if _, err := os.Stat(filepath.Join(base, "wireless")); err != nil {
			return false
		}
	}
	routes, err := os.ReadFile("/proc/net/route")
	return err == nil && hasPortalDefaultRoute(nic.Name, string(routes))
}

func hasPortalDefaultRoute(name, routes string) bool {
	for _, line := range strings.Split(routes, "\n") {
		cols := strings.Fields(line)
		if len(cols) >= 8 && cols[0] == name && cols[1] == "00000000" && cols[2] == "04030201" && cols[7] == "00000000" {
			flags, err := strconv.ParseUint(cols[3], 16, 16)
			if err == nil && flags&3 == 3 && flags&0x200 == 0 {
				return true
			}
		}
	}
	return false
}

func bindPortalInterface(fd uintptr, nic *net.Interface) error {
	return syscall.SetsockoptString(int(fd), syscall.SOL_SOCKET, syscall.SO_BINDTODEVICE, nic.Name)
}
