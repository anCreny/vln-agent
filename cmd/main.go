package main

import (
	"context"
	"fmt"
	"log/slog"
	"main/internal/config"
	tapdevice "main/internal/service/TAP-device"
	"main/internal/service/agent"
	"main/internal/service/core"
	corelocal "main/internal/service/core-local"
	"os"
	"os/signal"
)

func main() {

	var level slog.LevelVar
	level.Set(slog.LevelInfo)

	// формируем логгер
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) == 0 &&
				a.Key == slog.TimeKey &&
				a.Value.Kind() == slog.KindTime {
				return slog.String(a.Key, a.Value.Time().Format("15:04:05"))
			}
			return a
		},
		Level: &level,
	}))

	logger.Info("стартуем агента")

	cfg, debug, dry, cfgErr := config.Init()
	if cfgErr != nil {
		logger.Error(fmt.Sprintf("во время сбора конфигурации произошла ошибка: %v", cfgErr))
		os.Exit(1)
	}

	logger.Info("конфиг собран", slog.String("config", fmt.Sprintf("%+v", cfg)), slog.Bool("debug", debug))

	if debug {
		level.Set(slog.LevelDebug)
		logger.Debug("установлен отладочный уровень вывода логов", slog.String("цель", "проверка"))
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	tap, err := tapdevice.New(ctx, cfg.GUID, logger)
	if err != nil {
		logger.Error("во время создания сетевого адаптера TAP произошла ошибка", slog.String("error", err.Error()))
		os.Exit(1)
	}

	var coreConnect agent.VLNCore

	if dry {
		logger.Info("агент запускается в изолированном режиме")
		coreConnect = corelocal.New(logger)
	} else {
		coreConnect = core.New(cfg.CoreHost, cfg.CoreTCPPort, logger)
	}

	logger.Info("собираем агента")

	ag := agent.New(tap, coreConnect, logger)

	logger.Info("начинаем запуск агента...")

	if err := ag.Start(ctx); err != nil {
		logger.Error(fmt.Sprintf("во время запуска агента произошла ошибка: %v", err))
		os.Exit(1)
	}

	go func() {
		if err := coreConnect.ProcessTCPConnection(ctx); err != nil {
			logger.Warn("агент непредвиденно останавливается", slog.Any("причина", err))
			cancel()
		}
	}()

	logger.Info("агент успешно запущен")

	<-ctx.Done()

	logger.Info("завершаю работу агента...")

	ag.Stop()

	logger.Info("агент остановлен")
}
