package buffer

import (
	"encoding/binary"
	"errors"
	"io"
)

const (
	TCPSize = 8 * 1024
	UDPSize = 4 * 1024

	UDPSockSize = 4 * 1024 * 1024

	_ = uint(0xFFFF - UDPSize)
)

func CopyT(dst io.Writer, src io.Reader) error {
	buf := make([]byte, TCPSize)
	for {
		n, err := src.Read(buf)
		if n > 0 {
			w, werr := dst.Write(buf[:n])
			if werr != nil {
				return werr
			}
			if w < n {
				return io.ErrShortWrite
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
	}
}

func WriteU(strm io.Writer, d []byte) error {
	b := make([]byte, 2, 2+len(d))
	binary.BigEndian.PutUint16(b, uint16(len(d)))
	_, err := strm.Write(append(b, d...))
	return err
}

func ReadU(strm io.Reader, buf []byte) (int, error) {
	if _, err := io.ReadFull(strm, buf[:2]); err != nil {
		return 0, err
	}
	n := int(binary.BigEndian.Uint16(buf))
	if n > len(buf) {
		return 0, io.ErrShortBuffer
	}
	return io.ReadFull(strm, buf[:n])
}

func CopyToU(strm io.Writer, conn io.Reader) error {
	buf := make([]byte, UDPSize+1)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			return err
		}
		if n > UDPSize {
			continue
		}
		if err := WriteU(strm, buf[:n]); err != nil {
			return err
		}
	}
}

func CopyFromU(conn io.Writer, strm io.Reader) error {
	buf := make([]byte, UDPSize)
	for {
		n, err := ReadU(strm, buf)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if _, err := conn.Write(buf[:n]); err != nil {
			return err
		}
	}
}
