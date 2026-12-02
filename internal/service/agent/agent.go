package agent

import (
	"context"
	"fmt"
	"log/slog"
	"main/internal/entity"
)

// запускаем работу агента
func (a *Agent) Start(ctx context.Context) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}

	// порядок:
	// 1. сопряжение tap <-> ядро
	// 2. открыть каналы связи (Core -> TAP / TAP -> Core)

	// сопряжение

	// получим MAC нашего TAP, чтобы ядро его запомнило
	mac, err := a.tap.GetMAC()
	if err != nil {
		return fmt.Errorf("при получении MAC произошла ошибка: %w", err)
	}

	a.logger.Debug("старт сопряжения", slog.String("MAC", mac.String()))

	// начнем сопряжение и применение настроек ядра
	if err := a.core.Link(ctx, mac, func(ctx context.Context, instructions entity.CoreInstuctions) error {
		a.logger.Debug(
			"установка инструкций от ядра",
			slog.String("virtual_ip", instructions.VirtualIPAddress.String()),
			slog.Int("MTU", instructions.MTU),
		)

		if err := a.tap.SetMTU(ctx, instructions.MTU); err != nil {
			return fmt.Errorf("произошла ошибка при установке MTU для TAP: %w", err)
		}

		if err := a.tap.SetVirtualIP(ctx, instructions.VirtualIPAddress); err != nil {
			return fmt.Errorf("произошла ошибка при установке виртуального IP для TAP: %w", err)
		}

		if err := a.tap.SetHighPriority(ctx); err != nil {
			return fmt.Errorf("произошла ошибка при установке наивысшего приоритета для TAP: %w", err)
		}

		return nil
	}); err != nil {
		return fmt.Errorf("произошла ошибка во время сопряжения: %w", err)
	}

	a.logger.Debug("сопряжение установлено успешно")

	a.healthMonitor = startHealthMonitoring(a.logger)
	a.MonitorHealth()
	a.logger.Debug("отслеживание здоровья включено")

	// откроем каналы связи

	// старт Core -> TAP
	a.startRedirectFromCoreToTAP()

	// старт TAP -> Core
	a.startRedirectFromTAPToCore()

	return nil
}

func (a *Agent) startRedirectFromCoreToTAP() {
	coreToTAPBufferCh := make(chan entity.Frame, BufferCapacity)

	// горутина чтения
	go func() {
		for {
			select {
			case <-a.stop:
				a.logger.Debug("чтение из Core остановлено")
				close(coreToTAPBufferCh)
				return
			default:
				pack, err := a.core.GetPackage()
				a.healthMonitor.noteCoreError(err)
				if err != nil {
					continue
				}

				select {
				case coreToTAPBufferCh <- pack:
				default:
				}
			}
		}
	}()

	// горутина записи
	go func() {
		for {
			select {
			case <-a.stop:
				a.logger.Debug("запись в TAP остановлена")
				return
			case pack := <-coreToTAPBufferCh:
				err := a.tap.WriteFrame(pack)
				a.healthMonitor.noteTAPError(err)
			}
		}
	}()
}

func (a *Agent) startRedirectFromTAPToCore() {
	TAPToCoreBufferCh := make(chan entity.Frame, BufferCapacity)

	// горутина чтения
	go func() {
		for {
			select {
			case <-a.stop:
				a.logger.Debug("чтение из TAP остановлено")
				close(TAPToCoreBufferCh)
				return
			default:
				frame, err := a.tap.ReadFrame()
				a.healthMonitor.noteTAPError(err)
				if err != nil {
					continue
				}

				select {
				case TAPToCoreBufferCh <- frame:
				default:
				}
			}
		}
	}()

	// горутина записи
	go func() {
		for {
			select {
			case <-a.stop:
				a.logger.Debug("запись в Core остановлена")
				return
			case frame := <-TAPToCoreBufferCh:
				err := a.core.SendPackage(frame)
				a.healthMonitor.noteCoreError(err)
			}
		}
	}()
}

func (a *Agent) Stop() {
	close(a.stop)

	a.core.Close()
	a.tap.Close()
}
