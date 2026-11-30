package powershell

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"main/internal/entity"
	"main/internal/repository/powershell/models"
	"net/netip"
	"os/exec"
	"strings"
)

func (p *Powershell) GetTAPAdapterByGUID(ctx context.Context, guid string) (entity.WindowsTAPAdapter, error) {
	command := getAdapterByGUIDCommand(guid)

	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", command)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		p.logger.Debug("проблемная команда", slog.String("команда", command))
		return entity.WindowsTAPAdapter{}, fmt.Errorf("ошибка при выполнении powershell команды: %w; %s", err, strings.TrimSpace(stderr.String()))
	}

	var res models.TAPAdapter
	if err := json.Unmarshal(out, &res); err != nil {
		return entity.WindowsTAPAdapter{}, fmt.Errorf("ошибка при десериализации ответа от powershell команды: %w", err)
	}

	return res.ToEntity(), nil
}

func (p *Powershell) RestartAdapter(ctx context.Context, ifaceIndex uint32) (uint32, error) {
	command := restartAdapterCommand(ifaceIndex)

	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", command)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		p.logger.Debug("проблемная команда", slog.String("команда", command))
		return 0, fmt.Errorf("ошибка при выполнении powershell команды: %w; %s", err, strings.TrimSpace(stderr.String()))
	}

	var res uint32
	if err := json.Unmarshal(out, &res); err != nil {
		return 0, fmt.Errorf("ошибка при десериализации ответа от powershell команды: %w", err)
	}

	return res, nil
}

func (p *Powershell) SetMTU(ctx context.Context, ifaceIndex uint32, mtu int) error {
	command := setMTUCommand(ifaceIndex, mtu)

	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", command)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		p.logger.Debug("проблемная команда", slog.String("команда", command))
		return fmt.Errorf("ошибка при выполнении powershell команды: %w; %s", err, strings.TrimSpace(stderr.String()))
	}

	return nil
}

func (p *Powershell) SetVirtualIP(ctx context.Context, ifaceIndex uint32, addr netip.Prefix) error {
	command := setVirtualIPCommand(ifaceIndex, addr)

	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", command)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		p.logger.Debug("проблемная команда", slog.String("команда", command))
		return fmt.Errorf("ошибка при выполнении powershell команды: %w; %s", err, strings.TrimSpace(stderr.String()))
	}

	return nil
}

func (p *Powershell) SetHighInterfacePriority(ctx context.Context, ifaceIndex uint32) error {
	command := setHighInterfacePriotityCommand(ifaceIndex)

	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", command)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		p.logger.Debug("проблемная команда", slog.String("команда", command))
		return fmt.Errorf("ошибка при выполнении powershell команды: %w; %s", err, strings.TrimSpace(stderr.String()))
	}

	return nil
}

func (p *Powershell) GetSubnetsAndRoutes(ctx context.Context, ifaceIndex uint32) (entity.NetData, error) {
	command := getSubnetsAndRoutesCommand(ifaceIndex)

	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", command)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		p.logger.Debug("проблемная команда", slog.String("команда", command))
		return entity.NetData{}, fmt.Errorf("ошибка при выполнении powershell команды: %w; %s", err, strings.TrimSpace(stderr.String()))
	}

	var res models.NetData
	if err := json.Unmarshal(out, &res); err != nil {
		return entity.NetData{}, fmt.Errorf("ошибка при десериализации ответа от powershell команды: %w", err)
	}

	return res.ToEntity(), nil
}
