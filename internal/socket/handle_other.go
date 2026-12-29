//go:build !windows

package socket

import (
	"github.com/gopacket/gopacket/pcap"

	"paqet/internal/conf"
)

func deviceName(cfg *conf.Network) string {
	return cfg.Interface.Name
}

func setDirection(handle *pcap.Handle, dir pcap.Direction) error {
	return handle.SetDirection(dir)
}
