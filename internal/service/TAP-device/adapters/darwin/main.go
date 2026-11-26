package darwinadapter

import (
	"context"
	"errors"
	"main/internal/entity"
	"net/netip"
)

type DarwinPlatformAdapter struct {
}

// GetMAC implements [tapdevice.platformAdapter].
func (d *DarwinPlatformAdapter) GetMAC() (string, error) {
	panic("unimplemented")
}

// Read implements [tapdevice.platformAdapter].
func (d *DarwinPlatformAdapter) Read() (entity.Frame, error) {
	panic("unimplemented")
}

// Restart implements [tapdevice.platformAdapter].
func (d *DarwinPlatformAdapter) Restart() error {
	panic("unimplemented")
}

// SetIP implements [tapdevice.platformAdapter].
func (d *DarwinPlatformAdapter) SetIP(ctx context.Context, ip netip.Prefix) error {
	panic("unimplemented")
}

// SetMTU implements [tapdevice.platformAdapter].
func (d *DarwinPlatformAdapter) SetMTU(ctx context.Context, mtu int) error {
	panic("unimplemented")
}

// Write implements [tapdevice.platformAdapter].
func (d *DarwinPlatformAdapter) Write(frame entity.Frame) (int, error) {
	panic("unimplemented")
}

func New() (*DarwinPlatformAdapter, error) {
	return nil, errors.New("платформа не поддерживается")
}
