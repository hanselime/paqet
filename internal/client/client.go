package client

import (
	"context"

	"paqet/internal/conf"
	"paqet/internal/flog"
	"paqet/internal/pkg/iterator"
)

type Client struct {
	cfg          *conf.Conf
	iter         *iterator.Iterator[*timedConn]
	udpPool      *udpPool
	datagramPool *datagramPool
}

func New(cfg *conf.Conf) (*Client, error) {
	c := &Client{
		cfg:          cfg,
		iter:         &iterator.Iterator[*timedConn]{},
		udpPool:      newUDPPool(),
		datagramPool: newDatagramPool(),
	}
	return c, nil
}

func (c *Client) Start(ctx context.Context) error {
	for i := range c.cfg.Transport.Conn {
		tc, err := newTimedConn(c.cfg)
		if err != nil {
			flog.Errorf("failed to create connection %d: %v", i+1, err)
			return err
		}
		go c.readLoop(tc.conn, tc.packetConn)
		c.iter.Items = append(c.iter.Items, tc)
	}
	context.AfterFunc(ctx, func() {
		for _, tc := range c.iter.Items {
			tc.mu.Lock()
			tc.conn.Close()
			tc.mu.Unlock()
		}
	})

	go c.udpPool.ticker(ctx)

	ipv4Addr := "<nil>"
	ipv6Addr := "<nil>"
	if c.cfg.Network.IPv4.Addr != nil {
		ipv4Addr = c.cfg.Network.IPv4.Addr.IP.String()
	}
	if c.cfg.Network.IPv6.Addr != nil {
		ipv6Addr = c.cfg.Network.IPv6.Addr.IP.String()
	}
	flog.Infof("client IPv4:%s IPv6:%s -> %s (%d connections)", ipv4Addr, ipv6Addr, c.cfg.Server.Addr, len(c.iter.Items))
	return nil
}
