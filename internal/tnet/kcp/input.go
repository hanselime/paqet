package kcp

import (
	"errors"
	"net"
	"net/netip"
	"sync/atomic"

	"github.com/xtaci/kcp-go/v5"

	"paqet/internal/flog"
	"paqet/internal/socket"
)

var _ kcp.PacketPusher = (*inputConn)(nil)

type inputConn struct {
	*socket.PacketConn
	receiver atomic.Pointer[func(p []byte, addr net.Addr, err error)]
	src      netip.AddrPort
	addr     *net.UDPAddr
}

func (c *inputConn) SetPacketReceiver(f func(p []byte, addr net.Addr, err error)) {
	if f == nil {
		c.receiver.Store(nil)
		return
	}
	c.receiver.Store(&f)
}

func (c *inputConn) WriteTo(p []byte, addr net.Addr) (int, error) {
	_, err := c.PacketConn.WriteTo(p, addr)
	if errors.Is(err, net.ErrClosed) {
		return 0, err
	}
	if err != nil {
		flog.Debugf("failed to send KCP packet to %s: %v", addr, err)
	}
	return len(p), nil
}

func (c *inputConn) input(p []byte, src netip.AddrPort) {
	receive := c.receiver.Load()
	if receive == nil {
		return
	}
	if src != c.src {
		c.src, c.addr = src, net.UDPAddrFromAddrPort(src)
	}
	(*receive)(p, c.addr, nil)
}
