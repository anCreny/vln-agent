package windowsadapter

import (
	"context"
	"main/internal/entity"
	"net/netip"
)

func (w *WindowsPlatformAdapter) GetMAC() (string, error) {
	return w.mac, nil
}

func (w *WindowsPlatformAdapter) Read() (entity.Frame, error) {
	buf := make([]byte, w.mtu+14)
	l, err := w.iface.Read(buf)
	return buf[:l], err
}

func (w *WindowsPlatformAdapter) Restart(ctx context.Context) error {
	ifaceIndex, err := w.pws.RestartAdapter(ctx, w.ifaceIndex)
	if err != nil {
		return err
	}

	w.ifaceIndex = ifaceIndex

	return nil
}

func (w *WindowsPlatformAdapter) SetIP(ctx context.Context, ip netip.Prefix) error {
	return w.pws.SetVirtualIP(ctx, w.ifaceIndex, ip)
}

func (w *WindowsPlatformAdapter) SetMTU(ctx context.Context, mtu int) error {
	if err := w.pws.SetMTU(ctx, w.ifaceIndex, mtu); err != nil {
		return err
	}

	w.mtu = mtu

	return nil
}

func (w *WindowsPlatformAdapter) Write(frame entity.Frame) (int, error) {
	return w.Write(frame)
}
