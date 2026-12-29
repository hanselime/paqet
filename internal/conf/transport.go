package conf

import (
	"crypto/sha256"
	"fmt"
	"slices"

	"golang.org/x/crypto/pbkdf2"
)

type Transport struct {
	Protocol string `yaml:"protocol"`
	Conn     int    `yaml:"conn"`
	Key_     string `yaml:"key"`
	KCP      *KCP   `yaml:"kcp"`
	Key      []byte `yaml:"-"`
}

func (t *Transport) setDefaults(role string) {
	if t.Conn == 0 {
		t.Conn = 1
	}

	switch t.Protocol {
	case "kcp":
		if t.KCP != nil {
			t.KCP.setDefaults(role)
		}
	}
}

func (t *Transport) validate() []error {
	var errors []error

	validProtocols := []string{"kcp"}
	if !slices.Contains(validProtocols, t.Protocol) {
		errors = append(errors, fmt.Errorf("transport protocol must be one of: %v", validProtocols))
	}

	if t.Conn < 1 || t.Conn > 256 {
		errors = append(errors, fmt.Errorf("KCP conn must be between 1-256 connections"))
	}

	if t.Key_ == "" {
		errors = append(errors, fmt.Errorf("transport.key is required"))
	}
	t.Key = pbkdf2.Key([]byte(t.Key_), []byte("paqet"), 100_000, 32, sha256.New)

	switch t.Protocol {
	case "kcp":
		if t.KCP == nil {
			errors = append(errors, fmt.Errorf("transport.kcp configuration is required"))
		} else {
			errors = append(errors, t.KCP.validate()...)
		}
	}

	return errors
}
