package main

import (
	"bytes"
	"encoding/binary"
	"net"
	"syscall"
	"unsafe"
)

const windowsIEEE80211 = 71
const windowsIPUnicastIF = 31

func portalWiFiGateway(nic *net.Interface) bool {
	index := uint32(nic.Index)
	row := syscall.MibIfRow{Index: index}
	if syscall.GetIfEntry(&row) != nil || row.Type != windowsIEEE80211 {
		return false
	}
	var size uint32
	if syscall.GetAdaptersInfo(nil, &size) != syscall.ERROR_BUFFER_OVERFLOW || size < uint32(unsafe.Sizeof(syscall.IpAdapterInfo{})) {
		return false
	}
	// The Win32 result stores linked records inside this aligned buffer.
	buffer := make([]uint64, (size+7)/8)
	adapters := (*syscall.IpAdapterInfo)(unsafe.Pointer(&buffer[0]))
	if syscall.GetAdaptersInfo(adapters, &size) != nil {
		return false
	}
	for adapter := adapters; adapter != nil; adapter = adapter.Next {
		if adapter.Index != index {
			continue
		}
		for gateway := &adapter.GatewayList; gateway != nil; gateway = gateway.Next {
			if string(bytes.TrimRight(gateway.IpAddress.String[:], "\x00")) == skyPortalGateway.String() {
				return true
			}
		}
	}
	return false
}

func bindPortalInterface(fd uintptr, nic *net.Interface) error {
	var networkOrder [4]byte
	binary.BigEndian.PutUint32(networkOrder[:], uint32(nic.Index))
	return syscall.SetsockoptInt(syscall.Handle(fd), syscall.IPPROTO_IP, windowsIPUnicastIF, int(binary.NativeEndian.Uint32(networkOrder[:])))
}
