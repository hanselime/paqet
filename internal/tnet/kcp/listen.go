package kcp

import (
	"fmt"
	"net"
	"net/netip"

	"github.com/xtaci/kcp-go/v5"
	"github.com/xtaci/smux"

	"paqet/internal/conf"
	"paqet/internal/socket"
	"paqet/internal/tnet"
)

type Listener struct {
	PacketConn *socket.PacketConn
	cfg        *conf.KCP
	listener   *kcp.Listener
	input      *inputConn
}

func Listen(cfg *conf.KCP, packetConn *socket.PacketConn) (tnet.Listener, error) {
	input := &inputConn{PacketConn: packetConn}
	l, err := kcp.ServeConn(nil, cfg.Dshard, cfg.Pshard, input)
	if err != nil {
		packetConn.Close()
		return nil, fmt.Errorf("kcp: failed to serve connection: %w", err)
	}

	return &Listener{PacketConn: packetConn, cfg: cfg, listener: l, input: input}, nil
}

func (l *Listener) Accept() (tnet.Conn, error) {
	conn, err := l.listener.AcceptKCP()
	if err != nil {
		return nil, fmt.Errorf("kcp: failed to accept connection: %w", err)
	}
	aplConf(conn, l.cfg, l.PacketConn.MaxPacket())
	sess, err := smux.Server(conn, smuxConf(l.cfg))
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("kcp: failed to create smux session: %w", err)
	}
	return &Conn{nil, conn, sess, l.input}, nil
}

func (l *Listener) Input(p []byte, src netip.AddrPort) { l.input.input(p, src) }

func (l *Listener) Close() error {
	var err error
	if l.listener != nil {
		if e := l.listener.Close(); e != nil {
			err = e
		}
	}
	if l.PacketConn != nil {
		if e := l.PacketConn.Close(); e != nil && err == nil {
			err = e
		}
	}
	return err
}

func (l *Listener) Addr() net.Addr {
	return l.listener.Addr()
}

func (l *Listener) SetClientTCPF(addr net.Addr, f []conf.TCPF) {
	l.PacketConn.SetClientTCPF(addr, f)
}

func (l *Listener) DeleteClientTCPF(addr net.Addr) {
	l.PacketConn.DeleteClientTCPF(addr)
}
