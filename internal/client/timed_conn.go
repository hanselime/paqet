package client

import (
	"sync"

	"paqet/internal/conf"
	"paqet/internal/pkg/seal"
	"paqet/internal/protocol"
	"paqet/internal/socket"
	"paqet/internal/tnet"
	"paqet/internal/tnet/kcp"
)

type timedConn struct {
	cfg        *conf.Conf
	mu         sync.Mutex
	conn       tnet.Conn
	packetConn *socket.PacketConn
}

func newTimedConn(cfg *conf.Conf) (*timedConn, error) {
	tc := timedConn{cfg: cfg}
	if err := tc.createConn(); err != nil {
		return nil, err
	}

	return &tc, nil
}

func (tc *timedConn) createConn() error {
	sealer, err := seal.New(tc.cfg.Transport.Key, tc.cfg.Role)
	if err != nil {
		return err
	}
	netCfg := tc.cfg.Network
	packetConn, err := socket.New(&netCfg, tc.cfg.Transport.KCP.MTU, sealer)
	if err != nil {
		return err
	}
	conn, err := kcp.Dial(tc.cfg.Server.Addr, tc.cfg.Transport.KCP, packetConn)
	if err != nil {
		return err
	}
	err = tc.sendTCPF(conn)
	if err != nil {
		conn.Close()
		return err
	}
	tc.conn, tc.packetConn = conn, packetConn
	return nil
}

func (tc *timedConn) sendTCPF(conn tnet.Conn) error {
	strm, err := conn.OpenStrm()
	if err != nil {
		return err
	}
	defer strm.Close()

	p := protocol.Proto{Type: protocol.PTCPF, TCPF: tc.cfg.Network.TCP.RF}
	err = p.Write(strm)
	if err != nil {
		return err
	}
	return nil
}
