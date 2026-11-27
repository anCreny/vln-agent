package agent

import (
	"context"
	"main/internal/entity"
	"net/netip"
)

type TAPDevice interface {
	WriteFrame(frame entity.Frame)
	ReadChannel() (<-chan entity.Frame, error)

	GetMAC() (string, error)
	SetMTU(ctx context.Context, mtu int) error
	SetVirtualIP(ctx context.Context, ip netip.Prefix) error

	HealthStatus() entity.HealthStatus

	Init(ctx context.Context) error
	Restart(ctx context.Context) error
	Stop()
}

type VLNCore interface {
	SendPackage(pack entity.Frame)
	ReadChannel() (<-chan entity.Frame, error)

	StartLink(ctx context.Context, MAC string) (entity.CoreInstuctions, error)
	FinishLink(ctx context.Context) error

	HealthStatus() entity.HealthStatus

	Init() error
	Stop()
}
