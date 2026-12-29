package kcp

import (
	"fmt"
	"net"

	"github.com/xtaci/kcp-go/v5"
	"github.com/xtaci/smux"

	"paqet/internal/conf"
	"paqet/internal/socket"
	"paqet/internal/tnet"
)

func Dial(addr *net.UDPAddr, cfg *conf.KCP, packetConn *socket.PacketConn) (tnet.Conn, error) {
	input := &inputConn{PacketConn: packetConn}
	conn, err := kcp.NewConn(addr.String(), nil, cfg.Dshard, cfg.Pshard, input)
	if err != nil {
		packetConn.Close()
		return nil, fmt.Errorf("kcp: failed to dial connection: %w", err)
	}
	aplConf(conn, cfg, packetConn.MaxPacket())

	sess, err := smux.Client(conn, smuxConf(cfg))
	if err != nil {
		conn.Close()
		packetConn.Close()
		return nil, fmt.Errorf("kcp: failed to create smux session: %w", err)
	}

	return &Conn{packetConn, conn, sess, input}, nil
}
