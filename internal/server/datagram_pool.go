package server

import (
	"net/netip"
	"sync"
)

const (
	datagramFlows = 4096
	datagramQueue = 1024
)

type datagramKey struct {
	client netip.AddrPort
	id     uint32
}

type datagramFlow struct {
	key    datagramKey
	target string
	queue  chan []byte
}

type datagramPool struct {
	flows map[datagramKey]*datagramFlow
	mu    sync.Mutex
}

func newDatagramPool() *datagramPool {
	return &datagramPool{flows: make(map[datagramKey]*datagramFlow)}
}

func (p *datagramPool) open(key datagramKey, target []byte) (f *datagramFlow, created bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if f, ok := p.flows[key]; ok {
		return f, false
	}
	if len(p.flows) >= datagramFlows {
		return nil, false
	}
	f = &datagramFlow{key: key, target: string(target), queue: make(chan []byte, datagramQueue)}
	p.flows[key] = f
	return f, true
}

func (p *datagramPool) delete(key datagramKey) {
	p.mu.Lock()
	delete(p.flows, key)
	p.mu.Unlock()
}
