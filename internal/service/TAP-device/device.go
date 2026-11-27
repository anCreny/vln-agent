package tapdevice

import (
	"context"
	"errors"
	"main/internal/entity"
	"net/netip"
)

func (t *TAPDevice) GetMAC() (string, error) {
	return t.adapter.GetMAC()
}

func (t *TAPDevice) ReadChannel() (<-chan entity.Frame, error) {
	if t.outputCh == nil {
		return nil, errors.New("канал не иницализирован")
	}

	return t.outputCh, nil
}

func (t *TAPDevice) SetMTU(ctx context.Context, mtu int) error {
	return t.adapter.SetMTU(ctx, mtu)
}

func (t *TAPDevice) SetVirtualIP(ctx context.Context, ip netip.Prefix) error {
	return t.adapter.SetIP(ctx, ip)
}

func (t *TAPDevice) WriteFrame(frame entity.Frame) {
	select {
	case t.inputBufferCh <- frame:
	default:
	}
}

func (t *TAPDevice) Restart(ctx context.Context) error {
	return t.adapter.Restart(ctx)
}
