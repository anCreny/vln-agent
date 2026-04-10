package device

import (
	"context"
	"fmt"

	"github.com/sirupsen/logrus"
	"github.com/songgao/packets/ethernet"
)

type WriteStream chan<- ethernet.Frame

type writeResult struct {
	netErr     error
	wroteBytes int
	wroteFrame ethernet.Frame
}

// Пишем в сетевой интерфейс
func InitWriteStream(d TAPDevice, ctx context.Context) chan<- ethernet.Frame {
	funcLabel := "[write-stream]"

	inCh := make(chan ethernet.Frame, NET_CAPACITY)
	errCheck := newWriteErrorHandler()

	writeResultCh := make(chan writeResult, NET_CAPACITY)

	// Постобработка ошибок записи в сетевой интерфейс
	//
	// Принцип:
	//
	// После записи в сетевой интерфейс результат записи
	// отправляется в параллельный канал для того, чтобы
	// не замедлять процесс записи.
	//
	// В параллельном канале анализируются результаты записи
	// чтобы принять решение о необходимости перезапуска
	// интерфейса.
	go func() {
		for {
			select {
			case <-ctx.Done():
				// Не будем логировать остановку горутины.
				return

			default:

				for writeResult := range writeResultCh {
					expectWroteBytes := len(writeResult.wroteFrame)

					if errCheck.IsCriticalError(expectWroteBytes, writeResult.wroteBytes, writeResult.netErr) {
						logrus.Warnf("%s Возникла критическая ошибка в работе сетевого интерфейса, производится рестарт.", funcLabel)
						d.Synchronizer().RunSyncORWait(RESTART_SYNC_KEY, func() {
							d.Restart(funcLabel)
						})
					}

				}
			}
		}

	}()

	go func() {
		for {
			switch d.GetStatus() {
			case ACTIVE:
				for frame := range inCh {

					select {
					case <-ctx.Done():

						logrus.Infof("%s Канал записи в сетевой интерфейс завершен в связи с завершением контекста", funcLabel)

						err := ctx.Err()
						if err != nil {
							logrus.WithField(
								"error", err.Error(),
							).Warnf("%s Канал записи в сетевой интерфейс завершен из-за ошибки", funcLabel)
						}

						return

					default:

						if d.GetStatus() == DOWN {
							break
						}

						// Да, каждый раз запрашивать новый сетевой интерфейс у
						// экземпляра device не эффективно, но во время рестарта
						// сетевого интерфейса указатель на экземпляр сетевого
						// интерфейса изменится и нужно каждый раз получать
						// легитимный сетевой интерфейс.
						wroteBytes, err := d.GetNetInterface().Write(frame)

						writeRes := writeResult{
							netErr:     err,
							wroteBytes: wroteBytes,
							wroteFrame: frame,
						}

						select {

						case writeResultCh <- writeRes:

						default:
							// Если буффер переполнен, просто дропаем frame,
							// но сообщаем об этом через Warning
							logrus.Warnf("%s Буффер канала проверки ошибок записи в сетевой интерфейс переполнен", funcLabel)

						}
					}
				}

			case DOWN:
				// Во время остановки сетевого интерфейса
				// мы не должны производить с ним никаких
				// действий.
				//
				// Все frame складываем в буффер для дальнейшей
				// доотправки, если интерфейс корректно
				// восстановится.

			default:
				panic(fmt.Sprintf("%s Неизвестный статус сетевого интферейса", funcLabel))
			}

		}
	}()

	return inCh
}

type writeErrorHandler struct {
	errCount int
}

func newWriteErrorHandler() *writeErrorHandler {
	return &writeErrorHandler{
		errCount: 0,
	}
}

func (w *writeErrorHandler) IsCriticalError(expect, current int, netErr error) bool {

	if netErr == nil || expect == current {
		w.errCount = 0
	} else {
		w.errCount++
	}

	if w.errCount >= NET_ERRORS_LIMIT {
		w.errCount = 0

		return true
	}

	return false
}
