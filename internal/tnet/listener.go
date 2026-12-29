package tnet

import (
	"net"
	"net/netip"

	"paqet/internal/conf"
)

type Listener interface {
	Accept() (Conn, error)
	Input(p []byte, src netip.AddrPort)
	Close() error
	Addr() net.Addr
	SetClientTCPF(addr net.Addr, f []conf.TCPF)
	DeleteClientTCPF(addr net.Addr)
}
