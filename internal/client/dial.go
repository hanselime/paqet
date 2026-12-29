package client

import (
	"context"

	"paqet/internal/flog"
	"paqet/internal/pkg/buffer"
	"paqet/internal/socket"
	"paqet/internal/tnet"
)

func (c *Client) newConn(ctx context.Context, tc *timedConn) (tnet.Conn, error) {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	if tc.conn.Closed() {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		flog.Infof("connection lost, retrying....")
		tc.conn.Close()
		if err := tc.createConn(); err != nil {
			return nil, err
		}
		go c.readLoop(tc.conn, tc.packetConn)
	}
	return tc.conn, nil
}

func (c *Client) readLoop(conn tnet.Conn, packetConn *socket.PacketConn) {
	defer conn.Close()
	buf := make([]byte, buffer.UDPSize)
	for {
		p, src, err := packetConn.Read(buf)
		if err != nil {
			flog.Errorf("failed to read packets: %v", err)
			return
		}
		conn.Input(p, src)
	}
}

func (c *Client) newStrm(ctx context.Context) (tnet.Strm, error) {
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		tc := c.iter.Next()
		conn, err := c.newConn(ctx, tc)
		if err != nil {
			flog.Debugf("failed to open conn, retrying: %v", err)
			continue
		}
		go tc.sendTCPF(conn)
		strm, err := conn.OpenStrm()
		if err != nil {
			flog.Debugf("failed to open stream, retrying: %v", err)
			conn.Close()
			continue
		}
		return strm, nil
	}
}
