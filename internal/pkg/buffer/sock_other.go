//go:build !linux

package buffer

import "net"

func GrowU(conn *net.UDPConn) { conn.SetReadBuffer(UDPSockSize) }
