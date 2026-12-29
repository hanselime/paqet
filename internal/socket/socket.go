package socket

import (
	"errors"
	"fmt"
	"math/rand"
	"net"
	"net/netip"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gopacket/gopacket/pcap"

	"paqet/internal/conf"
	"paqet/internal/pkg/seal"
)

const (
	linkMTU   = 1500
	ipHeader  = 40
	tcpHeader = 40
)

var bufPool = sync.Pool{New: func() any { return new([]byte) }}

type PacketConn struct {
	cfg           *conf.Network
	sealer        *seal.Sealer
	maxPacket     int
	sendHandle    *SendHandle
	recvHandle    *RecvHandle
	readDeadline  atomic.Value
	writeDeadline atomic.Value
}

func New(cfg *conf.Network, mtu int, sealer *seal.Sealer) (*PacketConn, error) {
	if cfg.Port == 0 {
		cfg.Port = 32768 + rand.Intn(32768)
	}

	sendHandle, err := NewSendHandle(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create send handle on %s: %v", cfg.Interface.Name, err)
	}

	recvHandle, err := NewRecvHandle(cfg)
	if err != nil {
		sendHandle.Close()
		return nil, fmt.Errorf("failed to create receive handle on %s: %v", cfg.Interface.Name, err)
	}

	maxPacket := min(mtu, linkMTU-ipHeader-tcpHeader)
	if sealer != nil {
		maxPacket -= seal.Overhead
	}

	conn := &PacketConn{
		cfg:        cfg,
		sealer:     sealer,
		maxPacket:  maxPacket,
		sendHandle: sendHandle,
		recvHandle: recvHandle,
	}

	return conn, nil
}

func (c *PacketConn) MaxPacket() int {
	return c.maxPacket
}

func (c *PacketConn) Read(buf []byte) ([]byte, netip.AddrPort, error) {
	for {
		if d, ok := c.readDeadline.Load().(time.Time); ok && !d.IsZero() && !time.Now().Before(d) {
			return nil, netip.AddrPort{}, os.ErrDeadlineExceeded
		}

		n, src, err := c.recvHandle.Read(buf)
		if err != nil {
			if errors.Is(err, pcap.NextErrorTimeoutExpired) || errors.Is(err, errNoPayload) {
				continue
			}
			return nil, netip.AddrPort{}, err
		}

		if c.sealer == nil {
			return buf[:n], src, nil
		}
		if p, ok := c.sealer.Open(buf[:n]); ok {
			return p, src, nil
		}
	}
}

func (c *PacketConn) ReadFrom(data []byte) (n int, addr net.Addr, err error) {
	p, src, err := c.Read(data)
	if err != nil {
		return 0, nil, err
	}
	return copy(data, p), net.UDPAddrFromAddrPort(src), nil
}

func (c *PacketConn) WriteTo(data []byte, addr net.Addr) (n int, err error) {
	if d, ok := c.writeDeadline.Load().(time.Time); ok && !d.IsZero() && !time.Now().Before(d) {
		return 0, os.ErrDeadlineExceeded
	}

	daddr, ok := addr.(*net.UDPAddr)
	if !ok {
		return 0, net.InvalidAddrError("invalid address")
	}

	if len(data) > c.maxPacket {
		return 0, fmt.Errorf("socket: packet too large, %d bytes (limit %d)", len(data), c.maxPacket)
	}

	pkt := data
	if c.sealer != nil {
		buf := bufPool.Get().(*[]byte)
		defer bufPool.Put(buf)
		*buf = c.sealer.Seal((*buf)[:0], data)
		pkt = *buf
	}

	err = c.sendHandle.Write(pkt, daddr)
	if err != nil {
		return 0, err
	}

	return len(data), nil
}

func (c *PacketConn) Close() error {
	if c.sendHandle != nil {
		c.sendHandle.Close()
	}
	if c.recvHandle != nil {
		c.recvHandle.Close()
	}
	return nil
}

func (c *PacketConn) LocalAddr() net.Addr {
	return nil
	// return &net.UDPAddr{
	// 	IP:   append([]byte(nil), c.cfg.PrimaryAddr().IP...),
	// 	Port: c.cfg.PrimaryAddr().Port,
	// 	Zone: c.cfg.PrimaryAddr().Zone,
	// }
}

func (c *PacketConn) SetDeadline(t time.Time) error {
	c.readDeadline.Store(t)
	c.writeDeadline.Store(t)
	return nil
}

func (c *PacketConn) SetReadDeadline(t time.Time) error {
	c.readDeadline.Store(t)
	return nil
}

func (c *PacketConn) SetWriteDeadline(t time.Time) error {
	c.writeDeadline.Store(t)
	return nil
}

func (c *PacketConn) SetDSCP(dscp int) error {
	return nil
}

func (c *PacketConn) SetClientTCPF(addr net.Addr, f []conf.TCPF) {
	c.sendHandle.setClientTCPF(addr, f)
}

func (c *PacketConn) DeleteClientTCPF(addr net.Addr) {
	c.sendHandle.deleteClientTCPF(addr)
}
