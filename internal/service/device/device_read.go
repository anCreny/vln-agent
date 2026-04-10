package device

import (
	"context"

	"github.com/sirupsen/logrus"
	"github.com/songgao/packets/ethernet"
)

type ReadStream <-chan ethernet.Frame

type readResult struct {
	frame  ethernet.Frame
	netErr error
}

func InitReadStream(d TAPDevice, ctx context.Context) <-chan ethernet.Frame {
	funcLabel := "[read-stream]"

	bufferInCh := make(chan readResult, NET_CAPACITY)
	bufferOutCh := make(chan ethernet.Frame, NET_CAPACITY)

	// Буффер чтения для того,
	// чтобы операции рассчета критической
	// ошибки не тормозили процесс
	// чтения.
	//
	// Принцип:
	//
	// цикл_чтения(->bufferInCh) -> буффер_чтения(->bufferOutCh) -> vln_core
	//
	go func() {
		var errCount int

		for readRes := range bufferInCh {
			if readRes.netErr != nil {
				errCount++

				if errCount == NET_CAPACITY {
					logrus.Warnf("%s Была обнаружена критическая ошибка в работе сетевого интерфейса, производится рестарт.", funcLabel)
					errCount = 0
					d.Synchronizer().RunSyncORWait(RESTART_SYNC_KEY, func() {
						d.Restart(funcLabel)
					})
				}

				continue
				// Если при чтении frame
				// произошла ошибка, дропаем его
			}

			select {
			case bufferOutCh <- readRes.frame:

			default:
				// Если буффер переполнен, дропаем frame
			}
		}
	}()

	go func() {
		for {
			select {
			case <-ctx.Done():
				logrus.Infof("%s Канал чтения сетевого интерфейса завершен в связи с завершением контекста", funcLabel)

				err := ctx.Err()
				if err != nil {
					logrus.WithField(
						"error", err.Error(),
					).Errorf("%s Канал чтения сетевого интерфейса завершен из-за ошибки", funcLabel)
				}

			default:
				switch d.GetStatus() {

				case ACTIVE:

					frame := ethernet.Frame{}
					frame.Resize(STANDART_MTU)

					readBytes, err := d.GetNetInterface().Read(frame)

					frame = frame[:readBytes]

					res := readResult{
						frame:  frame,
						netErr: err,
					}

					select {
					case bufferInCh <- res:

					default:
						// Если буффер на чтение переполнен
						// отпарвляем Warning и дропаем frame.
						logrus.Warnf("%s Frame был дропнут в связи с переполнением буффера чтения(%d)", funcLabel, NET_CAPACITY)
						continue
					}

				case DOWN:
					// Если сетевой интерфейс в состоянии DOWN,
					// не производим чтение, пока он не восстановится.

				}
			}
		}
	}()

	return bufferOutCh
}
