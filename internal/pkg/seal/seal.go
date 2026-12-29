package seal

import (
	"crypto/cipher"
	"crypto/rand"
	"slices"

	"golang.org/x/crypto/chacha20poly1305"
)

const (
	KeySize   = chacha20poly1305.KeySize
	nonceSize = chacha20poly1305.NonceSizeX
	Overhead  = nonceSize + chacha20poly1305.Overhead
)

type Sealer struct {
	aead cipher.AEAD

	send, recv []byte
}

func New(key []byte, role string) (*Sealer, error) {
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, err
	}
	s := &Sealer{aead: aead, send: []byte("client"), recv: []byte("server")}
	if role == "server" {
		s.send, s.recv = s.recv, s.send
	}
	return s, nil
}

func (s *Sealer) Seal(dst, pkt []byte) []byte {
	n := len(dst)
	dst = slices.Grow(dst, len(pkt)+Overhead)[:n+nonceSize]
	nonce := dst[n:]
	rand.Read(nonce)
	return s.aead.Seal(dst, nonce, pkt, s.send)
}

func (s *Sealer) Open(pkt []byte) ([]byte, bool) {
	if len(pkt) < Overhead {
		return nil, false
	}
	nonce, data := pkt[:nonceSize], pkt[nonceSize:]
	p, err := s.aead.Open(data[:0], nonce, data, s.recv)
	return p, err == nil
}
