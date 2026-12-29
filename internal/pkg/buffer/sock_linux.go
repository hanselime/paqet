package buffer

import (
	"net"
	"syscall"
)

func GrowU(conn *net.UDPConn) {
	conn.SetReadBuffer(UDPSockSize)
	if rc, err := conn.SyscallConn(); err == nil {
		rc.Control(func(fd uintptr) {
			syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_RCVBUFFORCE, UDPSockSize)
		})
	}
}
