package socket

import (
	"github.com/gopacket/gopacket/pcap"

	"paqet/internal/conf"
)

func deviceName(cfg *conf.Network) string {
	return cfg.GUID
}

func setDirection(*pcap.Handle, pcap.Direction) error {
	return nil
}
