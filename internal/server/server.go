package server

import (
	"context"
	"fmt"

	"paqet/internal/conf"
	"paqet/internal/datagram"
	"paqet/internal/flog"
	"paqet/internal/pkg/buffer"
	"paqet/internal/pkg/seal"
	"paqet/internal/socket"
	"paqet/internal/tnet"
	"paqet/internal/tnet/kcp"
)

type Server struct {
	cfg          *conf.Conf
	listener     tnet.Listener
	packetConn   *socket.PacketConn
	datagramPool *datagramPool
}

func New(cfg *conf.Conf) (*Server, error) {
	s := &Server{cfg: cfg, datagramPool: newDatagramPool()}
	return s, nil
}

func (s *Server) Start(ctx context.Context) error {
	sealer, err := seal.New(s.cfg.Transport.Key, s.cfg.Role)
	if err != nil {
		return fmt.Errorf("could not set up encryption: %w", err)
	}
	packetConn, err := socket.New(&s.cfg.Network, s.cfg.Transport.KCP.MTU, sealer)
	if err != nil {
		return fmt.Errorf("could not open packet connection: %w", err)
	}
	listener, err := kcp.Listen(s.cfg.Transport.KCP, packetConn)
	if err != nil {
		return fmt.Errorf("could not start KCP listener: %w", err)
	}
	s.packetConn, s.listener = packetConn, listener
	flog.Infof("server listening for packets on :%d", s.cfg.Listen.Addr.Port)

	go s.readLoop(ctx)
	go s.listen(ctx, listener)
	context.AfterFunc(ctx, func() { listener.Close() })

	return nil
}

func (s *Server) readLoop(ctx context.Context) {
	buf := make([]byte, buffer.UDPSize)
	for {
		p, client, err := s.packetConn.Read(buf)
		if err != nil {
			flog.Errorf("failed to read packets: %v", err)
			return
		}
		if id, target, data, ok := datagram.Decode(p); ok {
			s.handleDatagramProtocol(ctx, datagramKey{client, id}, target, data)
		} else {
			s.listener.Input(p, client)
		}
	}
}

func (s *Server) listen(ctx context.Context, listener tnet.Listener) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				return
			default:
				continue
			}
		}
		flog.Infof("accepted new connection from %s (local: %s)", conn.RemoteAddr(), conn.LocalAddr())

		go func() {
			defer conn.Close()
			defer s.listener.DeleteClientTCPF(conn.RemoteAddr())
			s.handleConn(ctx, conn)
		}()
	}
}
