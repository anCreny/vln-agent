package windowsadapter

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/songgao/water"
)

type WindowsPlatformAdapter struct {
	pws        Powershell
	ifaceIndex uint32
	iface      *water.Interface
	mac        string
	mtu        int

	logger *slog.Logger
}

func New(ctx context.Context, guid string, pws Powershell, logger *slog.Logger) (*WindowsPlatformAdapter, error) {
	l := logger.With(
		slog.Attr{
			Key:   "system",
			Value: slog.StringValue("windows-tap"),
		},
	)

	l.Debug("поиск сетевого адаптера", slog.String("guid", guid))
	adapter, err := pws.GetTAPAdapterByGUID(ctx, guid)
	if err != nil {
		return nil, fmt.Errorf("ошибка при получении адаптера: %w", err)
	}

	l.Debug("сетевой адаптер найден", slog.String("adapter", fmt.Sprintf("%+v", adapter)))
	l.Debug("подключение сетевого адаптера...")

	iface, err := water.New(water.Config{
		DeviceType: water.TAP,
		PlatformSpecificParams: water.PlatformSpecificParams{
			InterfaceName: adapter.Name,
			ComponentID:   adapter.ComponentID,
		},
	})

	if err != nil {
		return nil, fmt.Errorf("ошибка при подключении к адаптеру: %w", err)
	}

	l.Debug("сетевой адаптер подключен")

	platformAdapter := &WindowsPlatformAdapter{
		pws:        pws,
		ifaceIndex: adapter.InterfaceIndex,
		mac:        adapter.MAC,
		iface:      iface,

		logger: logger.With(
			slog.Attr{
				Key:   "system",
				Value: slog.StringValue("windows-tap"),
			},
		),
	}

	return platformAdapter, nil
}
