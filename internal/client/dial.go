package client

import (
	"context"

	"paqet/internal/flog"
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
	}
	return tc.conn, nil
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
