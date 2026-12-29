package client

import (
	"math/rand/v2"
	"sync"
)

type datagramPool struct {
	flows map[uint32]func(data []byte)
	mu    sync.RWMutex
}

func newDatagramPool() *datagramPool {
	return &datagramPool{flows: make(map[uint32]func([]byte))}
}

func (p *datagramPool) add(reply func(data []byte)) uint32 {
	p.mu.Lock()
	defer p.mu.Unlock()
	for {
		id := rand.Uint32()
		if _, ok := p.flows[id]; !ok {
			p.flows[id] = reply
			return id
		}
	}
}

func (p *datagramPool) get(id uint32) func(data []byte) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.flows[id]
}

func (p *datagramPool) delete(id uint32) {
	p.mu.Lock()
	delete(p.flows, id)
	p.mu.Unlock()
}
