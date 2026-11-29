package corelocal

import (
	"context"
	"fmt"
	"log/slog"
	"main/internal/entity"
	"net"
	"net/netip"
)

func (l *LocalCore) Link(ctx context.Context, MAC net.HardwareAddr, setInstructions func(ctx context.Context, instructions entity.CoreInstuctions) error) error {
	l.logger.Debug("локальное сопряжение начато", slog.String("MAC", MAC.String()))

	l.MAC = MAC

	ip, _ := netip.ParsePrefix(TAPInstactionsVirtualIPString)

	instructions := entity.CoreInstuctions{
		VirtualIPAddress: ip,
		MTU:              TAPInstactionsMTU,
	}

	if err := setInstructions(ctx, instructions); err != nil {
		return fmt.Errorf("произошла ошибка при применении настроек ядра: %w", err)
	}

	l.logger.Debug("локальное сопряжение установлено")

	return nil
}
