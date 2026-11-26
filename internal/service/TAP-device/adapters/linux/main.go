package linuxadapter

import (
	"context"
	"fmt"
	"main/internal/entity"
	"net/netip"
)

type LinuxPlatformAdapter struct {
}

// GetMAC implements [tapdevice.platformAdapter].
func (l *LinuxPlatformAdapter) GetMAC() (string, error) {
	panic("unimplemented")
}

// Read implements [tapdevice.platformAdapter].
func (l *LinuxPlatformAdapter) Read() (entity.Frame, error) {
	panic("unimplemented")
}

// Restart implements [tapdevice.platformAdapter].
func (l *LinuxPlatformAdapter) Restart() error {
	panic("unimplemented")
}

// SetIP implements [tapdevice.platformAdapter].
func (l *LinuxPlatformAdapter) SetIP(ctx context.Context, ip netip.Prefix) error {
	panic("unimplemented")
}

// SetMTU implements [tapdevice.platformAdapter].
func (l *LinuxPlatformAdapter) SetMTU(ctx context.Context, mtu int) error {
	panic("unimplemented")
}

// Write implements [tapdevice.platformAdapter].
func (l *LinuxPlatformAdapter) Write(frame entity.Frame) (int, error) {
	panic("unimplemented")
}

func New() (*LinuxPlatformAdapter, error) {
	return nil, fmt.Errorf("платформа не поддерживается")
}
