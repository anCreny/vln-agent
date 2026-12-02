package agent

import (
	"context"
	"main/internal/entity"
	"net"
	"net/netip"
)

type TAPDevice interface {
	WriteFrame(frame entity.Frame) error
	ReadFrame() (entity.Frame, error)

	GetMAC() (net.HardwareAddr, error)
	SetMTU(ctx context.Context, mtu int) error
	SetVirtualIP(ctx context.Context, ip netip.Prefix) error
	SetHighPriority(ctx context.Context) error

	Restart(ctx context.Context) error
	Close()
}

type VLNCore interface {
	SendPackage(pack entity.Frame) error
	GetPackage() (entity.Frame, error)

	Link(ctx context.Context, MAC net.HardwareAddr, setInstructions func(ctx context.Context, instructions entity.CoreInstuctions) error) error
	ProcessTCPConnection(ctx context.Context) error

	Close()
}
