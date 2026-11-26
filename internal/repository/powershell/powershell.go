package powershell

import (
	"context"
	"encoding/json"
	"fmt"
	"main/internal/entity"
	"main/internal/repository/powershell/models"
	"net/netip"
	"os/exec"
)

func (p *Powershell) GetTAPAdapterByGUID(ctx context.Context, guid string) (entity.WindowsTAPAdapter, error) {
	command := getAdapterByGUIDCommand(guid)

	out, err := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", command).CombinedOutput()
	if err != nil {
		return entity.WindowsTAPAdapter{}, fmt.Errorf("ошибка при выполнении powershell команды: %w", err)
	}

	var res models.TAPAdapter
	if err := json.Unmarshal(out, &res); err != nil {
		return entity.WindowsTAPAdapter{}, fmt.Errorf("ошибка при десериализации ответа от powershell команды: %w", err)
	}

	return res.ToEntity(), nil
}

func (p *Powershell) RestartAdapter(ctx context.Context, ifaceIndex uint32) (uint32, error) {
	command := restartAdapterCommand(ifaceIndex)

	out, err := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", command).CombinedOutput()
	if err != nil {
		return 0, fmt.Errorf("ошибка при выполнении powershell команды: %w", err)
	}

	var res models.RestartResult
	if err := json.Unmarshal(out, &res); err != nil {
		return 0, fmt.Errorf("ошибка при десериализации ответа от powershell команды: %w", err)
	}

	return res.InterfaceIndex, nil
}

func (p *Powershell) SetMTU(ctx context.Context, ifaceIndex uint32, mtu int) error {
	command := setMTUCommand(ifaceIndex, mtu)

	if err := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", command).Run(); err != nil {
		return fmt.Errorf("ошибка при выполнении powershell команды: %w", err)
	}

	return nil
}

func (p *Powershell) SetVirtualIP(ctx context.Context, ifaceIndex uint32, addr netip.Prefix) error {
	command := setVirtualIPCommand(ifaceIndex, addr)

	if err := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", command).Run(); err != nil {
		return fmt.Errorf("ошибка при выполнении powershell команды: %w", err)
	}

	return nil
}
