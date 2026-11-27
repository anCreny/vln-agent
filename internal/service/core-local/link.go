package corelocal

import (
	"context"
	"log/slog"
	"main/internal/entity"
	"net/netip"
)

func (l *LocalCore) StartLink(ctx context.Context, MAC string) (entity.CoreInstuctions, error) {
	l.logger.Debug("сопряжение начато", slog.String("MAC", MAC))

	l.MAC = MAC

	ip, _ := netip.ParsePrefix(TAPInstactionsVirtualIPString)

	instructions := entity.CoreInstuctions{
		VirtualIPAddress: ip,
		MTU:              TAPInstactionsMTU,
	}

	return instructions, nil
}

func (l *LocalCore) FinishLink(ctx context.Context) error {
	l.logger.Debug("сопряжение установлено")

	return nil
}
