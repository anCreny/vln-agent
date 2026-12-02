package tapdevice

import (
	"context"
	"errors"
	"log/slog"
	"main/internal/entity"
	"net"
	"net/netip"
)

type TAPDevice struct {
}

// Close implements [agent.TAPDevice].
func (t *TAPDevice) Close() {
	panic("unimplemented")
}

// GetMAC implements [agent.TAPDevice].
func (t *TAPDevice) GetMAC() (net.HardwareAddr, error) {
	panic("unimplemented")
}

// ReadFrame implements [agent.TAPDevice].
func (t *TAPDevice) ReadFrame() (entity.Frame, error) {
	panic("unimplemented")
}

// Restart implements [agent.TAPDevice].
func (t *TAPDevice) Restart(ctx context.Context) error {
	panic("unimplemented")
}

// SetMTU implements [agent.TAPDevice].
func (t *TAPDevice) SetMTU(ctx context.Context, mtu int) error {
	panic("unimplemented")
}

// SetVirtualIP implements [agent.TAPDevice].
func (t *TAPDevice) SetVirtualIP(ctx context.Context, ip netip.Prefix) error {
	panic("unimplemented")
}

// WriteFrame implements [agent.TAPDevice].
func (t *TAPDevice) WriteFrame(frame entity.Frame) error {
	panic("unimplemented")
}

func (t *TAPDevice) SetHighPriority(ctx context.Context) error {
	panic("unimplemented")
}

func New(_ context.Context, _ string, _ *slog.Logger) (*TAPDevice, error) {
	return nil, errors.New("платформа не поддерживается")
}
