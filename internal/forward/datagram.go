package forward

import (
	"context"
	"errors"
	"maps"
	"net"
	"net/netip"
	"os"
	"time"

	"paqet/internal/datagram"
	"paqet/internal/flog"
	"paqet/internal/pkg/buffer"
)

type datagramSess struct {
	id       uint32
	lastSeen time.Time
}

func (f *Forward) serveDatagram(ctx context.Context, conn *net.UDPConn) {
	flog.Infof("datagram forwarder listening on %s -> %s", f.listenAddr, f.targetAddr)
	buffer.GrowU(conn)
	conn.SetReadDeadline(time.Now().Add(datagram.Idle))

	sessions := make(map[netip.AddrPort]*datagramSess)
	var p []byte
	buf := make([]byte, buffer.UDPSize)
	for {
		n, cAddr, err := conn.ReadFromUDPAddrPort(buf)
		if errors.Is(err, os.ErrDeadlineExceeded) {
			f.sweepDatagram(sessions)
			conn.SetReadDeadline(time.Now().Add(datagram.Idle))
			continue
		}
		if err != nil {
			select {
			case <-ctx.Done():
				return
			default:
				continue
			}
		}

		sess, ok := sessions[cAddr]
		if !ok {
			sess = &datagramSess{id: f.client.OpenDatagram(func(data []byte) {
				conn.WriteToUDPAddrPort(data, cAddr)
			})}
			sessions[cAddr] = sess
			flog.Infof("accepted datagram flow %s -> %s", cAddr, f.targetAddr)
		}
		sess.lastSeen = time.Now()

		p = datagram.Encode(p[:0], sess.id, f.targetAddr, buf[:n])
		f.client.SendDatagram(ctx, sess.id, p)
	}
}

func (f *Forward) sweepDatagram(sessions map[netip.AddrPort]*datagramSess) {
	maps.DeleteFunc(sessions, func(_ netip.AddrPort, sess *datagramSess) bool {
		idle := time.Since(sess.lastSeen) >= datagram.Idle
		if idle {
			f.client.CloseDatagram(sess.id)
		}
		return idle
	})
}
