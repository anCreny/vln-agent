package tapdevice

import (
	"context"
	"main/internal/entity"
	"net/netip"
)

type PlatformAdapter interface {
	Read() (entity.Frame, error)
	Write(frame entity.Frame) (int, error)
	Restart(ctx context.Context) error

	SetMTU(ctx context.Context, mtu int) error
	SetIP(ctx context.Context, ip netip.Prefix) error
	GetMAC() (string, error)
}
