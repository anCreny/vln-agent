package tapdevice

import (
	"context"
	"fmt"
	"log/slog"
	cnst "main/internal/const"
	"main/internal/entity"
	"main/internal/repository/powershell"
	"net"
	"net/netip"
	"strings"

	"github.com/songgao/water"
)

type TAPDevice struct {
	pws   *powershell.Powershell
	iface *water.Interface

	adapter adapaterInfo

	logger *slog.Logger
}

type adapaterInfo struct {
	mac            net.HardwareAddr
	mtu            int
	name           string
	componentID    string
	interfaceIndex uint32
}

// NEW + CLOSE

func New(ctx context.Context, guid string, logger *slog.Logger) (*TAPDevice, error) {
	l := logger.With(
		slog.Attr{
			Key:   "system",
			Value: slog.StringValue("windows-tap"),
		},
	)

	tap := &TAPDevice{
		pws:    powershell.New(l),
		logger: l,
	}

	l.Debug("поиск сетевого адаптера", slog.String("guid", guid))
	adapter, err := tap.pws.GetTAPAdapterByGUID(ctx, guid)
	if err != nil {
		return nil, fmt.Errorf("ошибка при получении адаптера: %w", err)
	}

	l.Debug("сетевой адаптер найден", slog.String("adapter", fmt.Sprintf("%+v", adapter)))
	l.Debug("подключение сетевого адаптера...")

	iface, err := ConnectNetAdapter(adapter.Name, adapter.ComponentID)
	if err != nil {
		return nil, fmt.Errorf("ошибка при подключении к адаптеру: %w", err)
	}

	l.Debug("сетевой адаптер подключен")

	mac, err := net.ParseMAC(adapter.MAC)
	if err != nil {
		return nil, fmt.Errorf("ошибка при обработке MAC: %w", err)
	}

	tap.iface = iface
	tap.adapter = adapaterInfo{
		mac:            mac,
		name:           adapter.Name,
		componentID:    adapter.ComponentID,
		interfaceIndex: adapter.InterfaceIndex,
	}

	return tap, nil
}

func (t *TAPDevice) Close() {
	if err := t.iface.Close(); err != nil {
		t.logger.Warn("TAP завершился с ошибкой", slog.String("error", err.Error()))
	}
}

// METHODS

func (t *TAPDevice) GetMAC() (net.HardwareAddr, error) {
	return t.adapter.mac, nil
}

func (t *TAPDevice) ReadFrame() (entity.Frame, error) {
	buf := make([]byte, t.adapter.mtu+cnst.FrameSizeAddtitional)
	bytes, err := t.iface.Read(buf)
	return buf[:bytes], err
}

func (t *TAPDevice) Restart(ctx context.Context) error {
	if err := t.iface.Close(); err != nil {
		t.logger.Warn("ошибка при закрытии подключения к сетевому адаптеру", slog.String("error", err.Error()))
	}

	ifaceIndex, err := t.pws.RestartAdapter(ctx, t.adapter.interfaceIndex)
	if err != nil {
		return fmt.Errorf("во время перезагрузки сетевого адаптера произошла ошибка: %w", err)
	}

	t.adapter.interfaceIndex = ifaceIndex
	t.iface, err = ConnectNetAdapter(t.adapter.name, t.adapter.componentID)
	if err != nil {
		return fmt.Errorf("во время подключения к сетевому адаптеру произошла ошибка: %w", err)
	}

	return nil
}

func (t *TAPDevice) SetMTU(ctx context.Context, mtu int) error {
	t.adapter.mtu = mtu
	return t.pws.SetMTU(ctx, t.adapter.interfaceIndex, mtu)
}

func (t *TAPDevice) SetVirtualIP(ctx context.Context, ip netip.Prefix) error {
	return t.pws.SetVirtualIP(ctx, t.adapter.interfaceIndex, ip)
}

func (t *TAPDevice) SetHighPriority(ctx context.Context) error {
	return t.pws.SetHighInterfacePriority(ctx, t.adapter.interfaceIndex)
}

func (t *TAPDevice) WriteFrame(frame entity.Frame) error {
	_, err := t.iface.Write(frame)
	return err
}

// UTILS

func ConnectNetAdapter(name, componentID string) (*water.Interface, error) {
	return water.New(water.Config{
		DeviceType: water.TAP,
		PlatformSpecificParams: water.PlatformSpecificParams{
			InterfaceName: name,
			ComponentID:   componentID,
		},
	})
}

// 00:FF:11:22:33:44
func MACToSource(mac string) string {
	mac = strings.ReplaceAll(mac, ":", "-")
	mac = strings.ToLower(mac)

	return mac
}
