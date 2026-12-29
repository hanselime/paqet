package server

import (
	"bytes"
	"context"
	"errors"
	"net"
	"time"

	"paqet/internal/datagram"
	"paqet/internal/flog"
	"paqet/internal/pkg/buffer"
)

const datagramIdle = 60 * time.Second

func (s *Server) handleDatagramProtocol(ctx context.Context, key datagramKey, target, data []byte) {
	f, created := s.datagramPool.open(key, target)
	if f == nil {
		return
	}
	if created {
		flog.Infof("accepted datagram flow %s -> %s", key.client, f.target)
		go s.handleDatagram(ctx, f)
	}
	select {
	case f.queue <- bytes.Clone(data):
	default:
	}
}

func (s *Server) handleDatagram(ctx context.Context, f *datagramFlow) {
	defer s.datagramPool.delete(f.key)

	dialer := &net.Dialer{Timeout: 8 * time.Second}
	conn, err := dialer.DialContext(ctx, "udp", f.target)
	if err != nil {
		flog.Errorf("failed to establish datagram flow %s -> %s: %v", f.key.client, f.target, err)
		return
	}
	defer func() {
		conn.Close()
		flog.Debugf("closed datagram flow %s -> %s", f.key.client, f.target)
	}()
	buffer.GrowU(conn.(*net.UDPConn))
	go s.udpToDatagram(f, conn)

	timer := time.NewTimer(datagramIdle)
	defer timer.Stop()
	for {
		select {
		case data := <-f.queue:
			conn.Write(data)
			timer.Reset(datagramIdle)
		case <-timer.C:
			return
		case <-ctx.Done():
			return
		}
	}
}

func (s *Server) udpToDatagram(f *datagramFlow, conn net.Conn) {
	client := net.UDPAddrFromAddrPort(f.key.client)
	var p []byte
	buf := make([]byte, buffer.UDPSize)
	for {
		n, err := conn.Read(buf)
		if errors.Is(err, net.ErrClosed) {
			return
		}
		if err != nil {
			continue
		}
		p = datagram.Encode(p[:0], f.key.id, "", buf[:n])
		if _, err := s.packetConn.WriteTo(p, client); err != nil {
			flog.Debugf("datagram %s -> %s: %v", f.target, client, err)
		}
	}
}
