package windowsadapter

import (
	"context"
	"main/internal/entity"
	"net/netip"
)

type Powershell interface {
	GetTAPAdapterByGUID(ctx context.Context, guid string) (entity.WindowsTAPAdapter, error)
	SetVirtualIP(ctx context.Context, ifaceIndex uint32, addr netip.Prefix) error
	SetMTU(ctx context.Context, ifaceIndex uint32, mtu int) error
	RestartAdapter(ctx context.Context, ifaceIndex uint32) (uint32, error)
}
