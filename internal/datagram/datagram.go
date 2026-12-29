package datagram

import (
	"encoding/binary"
	"time"
)

// Idle is how long a flow is kept after the last packet from the client.
const Idle = 60 * time.Second

const (
	mark       = 0xf8
	headerSize = 6
)

func Encode(b []byte, flow uint32, target string, data []byte) []byte {
	b = binary.BigEndian.AppendUint32(b, flow)
	b = append(b, mark, byte(len(target)))
	b = append(b, target...)
	return append(b, data...)
}

func Decode(p []byte) (flow uint32, target, data []byte, ok bool) {
	if len(p) < headerSize || p[4] != mark {
		return 0, nil, nil, false
	}
	n := headerSize + int(p[5])
	if len(p) < n {
		return 0, nil, nil, false
	}
	return binary.BigEndian.Uint32(p), p[headerSize:n], p[n:], true
}
