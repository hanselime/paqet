package forward

import (
	"context"
	"net"
	"net/netip"
	"time"

	"paqet/internal/datagram"
	"paqet/internal/flog"
	"paqet/internal/pkg/buffer"
)

const datagramIdle = 60 * time.Second

type datagramSess struct {
	id    uint32
	timer *time.Timer
}

func (f *Forward) serveDatagram(ctx context.Context, conn *net.UDPConn) {
	flog.Infof("datagram forwarder listening on %s -> %s", f.listenAddr, f.targetAddr)
	buffer.GrowU(conn)

	var p []byte
	buf := make([]byte, buffer.UDPSize)
	for {
		n, cAddr, err := conn.ReadFromUDPAddrPort(buf)
		if err != nil {
			select {
			case <-ctx.Done():
				return
			default:
				continue
			}
		}

		sess := f.openDatagramSess(conn, cAddr)
		p = datagram.Encode(p[:0], sess.id, f.targetAddr, buf[:n])
		f.client.SendDatagram(ctx, sess.id, p)
	}
}

func (f *Forward) openDatagramSess(conn *net.UDPConn, cAddr netip.AddrPort) *datagramSess {
	f.datagramMu.Lock()
	defer f.datagramMu.Unlock()
	if sess, ok := f.datagramPool[cAddr]; ok {
		sess.timer.Reset(datagramIdle)
		return sess
	}
	sess := &datagramSess{id: f.client.OpenDatagram(func(data []byte) {
		conn.WriteToUDPAddrPort(data, cAddr)
	})}
	sess.timer = time.AfterFunc(datagramIdle, func() { f.closeDatagramSess(cAddr, sess) })
	f.datagramPool[cAddr] = sess
	flog.Infof("accepted datagram flow %s -> %s", cAddr, f.targetAddr)
	return sess
}

func (f *Forward) closeDatagramSess(cAddr netip.AddrPort, sess *datagramSess) {
	f.datagramMu.Lock()
	defer f.datagramMu.Unlock()
	if f.datagramPool[cAddr] == sess {
		delete(f.datagramPool, cAddr)
		f.client.CloseDatagram(sess.id)
		flog.Debugf("closed idle datagram flow %s -> %s", cAddr, f.targetAddr)
	}
}
