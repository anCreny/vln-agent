package main

import (
	"context"
	"fmt"
	"log/slog"
	"main/internal/config"
	"main/internal/repository/powershell"
	tapdevice "main/internal/service/TAP-device"
	"main/internal/service/agent"
	"main/internal/service/core"
	corelocal "main/internal/service/core-local"
	"os"
	"os/signal"
	"runtime"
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

	logger.Info("определение OS...")

	var tapAdapter agent.TAPDevice

	switch runtime.GOOS {
	case "darwin":
		logger.Warn("платформа не поддерживается", slog.String("os_detected", "darwin"))
		os.Exit(0)
	case "linux":
		logger.Warn("платформа не поддерживается", slog.String("os_detected", "linux"))
		os.Exit(0)
	case "windows":
		pws := powershell.New(logger)
		windowsTapAdapter, err := tapdevice.NewForWindows(ctx, cfg.GUID, pws, logger)
		if err != nil {
			logger.Error(fmt.Sprintf("во время создания адаптера TAP произошла ошибка: %v", err))
			os.Exit(1)
		}

		tapAdapter = windowsTapAdapter
	}

	logger.Info("OS определена и создан для нее соответствующий адаптер сетевого интерфейса")

	logger.Info("создаем подключение с ядром")

	var coreConnect agent.VLNCore

	if dry {
		logger.Info("агент запускается в изолированном режиме")
		coreConnect = corelocal.New(logger)
	} else {
		coreConnect = core.New(cfg.CoreHost, cfg.CoreTCPPort, logger)
	}

	logger.Info("собираем агента")

	ag := agent.New(tapAdapter, coreConnect, logger)

	logger.Info("начинаем запуск агента...")

	if err := ag.Start(ctx); err != nil {
		logger.Error(fmt.Sprintf("во время запуска агента произошла ошибка: %v", err))
		os.Exit(1)
	}

	logger.Info("агент успешно запущен")

	<-ctx.Done()

	logger.Info("завершаю работу агента...")

	coreConnect.Stop()
	logger.Info("связь с ядром остановлена")

	tapAdapter.Stop()
	logger.Info("подключение к сетевому адаптеру остановлено")

	ag.Stop()
	logger.Info("агент остановлен")
}
