package forward

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"sync"

	"paqet/internal/client"
	"paqet/internal/flog"
)

type Forward struct {
	client     *client.Client
	listenAddr string
	targetAddr string

	udpMu   sync.RWMutex
	udpPool map[netip.AddrPort]*udpSess

	datagramMu   sync.Mutex
	datagramPool map[netip.AddrPort]*datagramSess
}

func New(client *client.Client, listenAddr, targetAddr string) (*Forward, error) {
	return &Forward{
		client:       client,
		listenAddr:   listenAddr,
		targetAddr:   targetAddr,
		udpPool:      make(map[netip.AddrPort]*udpSess),
		datagramPool: make(map[netip.AddrPort]*datagramSess),
	}, nil
}

func (f *Forward) Start(ctx context.Context, protocol string) error {
	switch protocol {
	case "tcp":
		return f.startTCP(ctx)
	case "udp":
		return f.startUDP(ctx)
	case "datagram":
		return f.startDatagram(ctx)
	default:
		flog.Errorf("unsupported protocol: %s", protocol)
		return fmt.Errorf("unsupported protocol: %s", protocol)
	}
}

func (f *Forward) startTCP(ctx context.Context) error {
	listener, err := net.Listen("tcp", f.listenAddr)
	if err != nil {
		flog.Errorf("failed to bind TCP socket on %s: %v", f.listenAddr, err)
		return err
	}

	go f.serveTCP(ctx, listener)
	context.AfterFunc(ctx, func() { listener.Close() })

	return nil
}

func (f *Forward) startUDP(ctx context.Context) error {
	laddr, err := net.ResolveUDPAddr("udp", f.listenAddr)
	if err != nil {
		flog.Errorf("failed to resolve UDP listen address '%s': %v", f.listenAddr, err)
		return err
	}
	conn, err := net.ListenUDP("udp", laddr)
	if err != nil {
		flog.Errorf("failed to bind UDP socket on %s: %v", laddr, err)
		return err
	}

	go f.serveUDP(ctx, conn)
	context.AfterFunc(ctx, func() { conn.Close() })

	return nil
}

func (f *Forward) startDatagram(ctx context.Context) error {
	laddr, err := net.ResolveUDPAddr("udp", f.listenAddr)
	if err != nil {
		flog.Errorf("failed to resolve datagram listen address '%s': %v", f.listenAddr, err)
		return err
	}
	conn, err := net.ListenUDP("udp", laddr)
	if err != nil {
		flog.Errorf("failed to bind datagram socket on %s: %v", laddr, err)
		return err
	}

	go f.serveDatagram(ctx, conn)
	context.AfterFunc(ctx, func() { conn.Close() })

	return nil
}
