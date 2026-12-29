package client

import (
	"context"
	"time"

	"paqet/internal/flog"
)

func (c *Client) OpenDatagram(reply func(data []byte)) uint32 {
	return c.datagramPool.add(reply)
}

func (c *Client) CloseDatagram(id uint32) {
	c.datagramPool.delete(id)
}

func (c *Client) SendDatagram(ctx context.Context, id uint32, p []byte) {
	_, packetConn, err := c.newConn(ctx, c.iter.Items[id%uint32(len(c.iter.Items))])
	if ctx.Err() != nil {
		return
	}
	if err != nil {
		flog.Errorf("failed to establish connection: %v", err)
		time.Sleep(time.Second)
		return
	}
	if _, err := packetConn.WriteTo(p, c.cfg.Server.Addr); err != nil {
		flog.Debugf("datagram: %v", err)
	}
}

func (c *Client) handleDatagram(id uint32, data []byte) {
	if reply := c.datagramPool.get(id); reply != nil {
		reply(data)
	}
}
