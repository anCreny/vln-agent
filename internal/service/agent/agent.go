package agent

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// запускаем работу агента
func (a *Agent) Start(ctx context.Context) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}

	// порядок:
	// 1. сопряжение tap <-> ядро
	// 2. инициализировать tap и ядро
	// 3. открыть каналы связи (Core -> TAP / TAP -> Core)

	// сопряжение

	// получим MAC нашего TAP, чтобы ядро его запомнило
	mac, err := a.tap.GetMAC()
	if err != nil {
		return fmt.Errorf("при получении MAC произошла ошибка: %w", err)
	}

	a.logger.Debug("старт сопряжения", slog.String("MAC", mac))

	// начнем сопряжение и получим инструкции от ядра
	instructions, err := a.core.StartLink(ctx, mac)
	if err != nil {
		return fmt.Errorf("произошла ошибка во время начала сопряжения: %w", err)
	}

	a.logger.Debug(
		"установка инструкций от ядра",
		slog.String("virtual_ip", instructions.VirtualIPAddress.String()),
		slog.Int("MTU", instructions.MTU),
	)

	// применим полученные инструкции

	if err := a.tap.SetMTU(ctx, instructions.MTU); err != nil {
		return fmt.Errorf("произошла ошибка при установке MTU для TAP: %w", err)
	}

	if err := a.tap.SetVirtualIP(ctx, instructions.VirtualIPAddress); err != nil {
		return fmt.Errorf("произошла ошибка при установке виртуального IP для TAP: %w", err)
	}

	// завершим сопряжение
	if err := a.core.FinishLink(ctx); err != nil {
		return fmt.Errorf("произошла ошибка при завершении сопряжения: %w", err)
	}

	a.logger.Debug("сопряжение установлено успешно")

	// инициализируем ядро и tap

	if err := a.tap.Init(ctx); err != nil {
		return fmt.Errorf("произошла ошибка при инициализации TAP: %w", err)
	}

	a.logger.Debug("TAP инициализирован и готов")

	if err := a.core.Init(); err != nil {
		return fmt.Errorf("произошла ошибка при инициализации Core: %w", err)
	}

	a.logger.Debug("Core инициализирован и готов")

	// откроем каналы связи

	// старт Core -> TAP
	if err := a.startRedirectFromCoreToTAP(ctx); err != nil {
		return fmt.Errorf("произошла ошибка при установлении пересылки Core -> TAP: %w", err)
	}

	// старт TAP -> Core
	if err := a.startRedirectFromTAPToCore(ctx); err != nil {
		return fmt.Errorf("произошла ошибка при установлении пересылки TAP -> Core: %w", err)
	}

	return nil
}

func (a *Agent) startRedirectFromCoreToTAP(ctx context.Context) error {
	var retryCount int

	for retryCount < RetryGetCoreReadChannel {
		readCh, err := a.core.ReadChannel()
		if err == nil {
			a.coreReadCh = readCh
			break
		}

		a.logger.Error(
			fmt.Sprintf("при получении канала чтения из Core произошла ошибка: %v", err),
			slog.Int("попытка", retryCount+1),
		)
		retryCount++
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(RetryTimeBackoff):
		}

	}

	if retryCount == RetryGetCoreReadChannel {
		return fmt.Errorf("не удалось получить канал чтения из Core после %d попыток", RetryGetCoreReadChannel)
	}

	if a.coreReadCh == nil {
		return errors.New("полученный канал чтения из Core является nil")
	}

	go func() {
		for {
			select {
			case <-a.stop:
				a.logger.Info("доставка Core -> TAP была остановлена")
				return

			case frame, ok := <-a.coreReadCh:
				if ok {
					a.core.SendPackage(frame)
				} else {
					a.logger.Info("канал чтения из Core был закрыт")
					close(a.stop)
				}
			}
		}
	}()

	return nil
}

func (a *Agent) startRedirectFromTAPToCore(ctx context.Context) error {
	// читаем из TAP, пишем в core
	var (
		retryCount int
	)

	for retryCount < RetryGetTAPReadChannel {
		readCh, lastError := a.tap.ReadChannel()
		if lastError == nil {
			a.tapReadCh = readCh
			break
		}

		a.logger.Error(
			fmt.Sprintf("при получении канала чтения из TAP произошла ошибка: %v", lastError),
			slog.Int("попытка", retryCount+1),
		)
		retryCount++
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(RetryTimeBackoff):
		}
	}

	if retryCount == RetryGetTAPReadChannel {
		return fmt.Errorf("не удалось получить канал чтения из TAP после %d попыток", RetryGetTAPReadChannel)

	}

	if a.tapReadCh == nil {
		return errors.New("полученный канал чтения из TAP является nil")
	}

	go func() {
		for {
			select {
			case <-a.stop:
				a.logger.Info("доставка TAP -> Core была остановлена")
				return

			case frame, ok := <-a.tapReadCh:
				if ok {
					a.core.SendPackage(frame)
				} else {
					a.logger.Info("канал чтения из TAP был закрыт")
					close(a.stop)
				}
			}
		}
	}()

	return nil
}

func (a *Agent) Stop() {
	close(a.stop)
}
