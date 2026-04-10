package windows

import (
	"fmt"
	"main/internal/repository/windows/powershell/models"
	"main/internal/service/device"
	"time"
)

func (d *WinTAPDevice) startHealtCheck() {
	funcLabel := "[health-check]"

	pws := d.winTerminal.Powershell
	name := d.adapterName

	go func() {
		for {
			time.Sleep(10 * time.Second)
			// "Здоровье" сетевого адаптера
			// базируется на следующих параметрах:
			// - Status
			// - Connecting
			// - CorrectMTU
			//
			// При обнаружении неисправности в параметрах
			// данная функция будет стремиться их устранить.
			//
			// Каждый из параметров одинаково важен. Однако
			// после попытки устранения неисправности,
			// следует начать проверку заново, потому что
			// это могло исправить остальные пункты.

			// Status
			// Во время своей работы совершенно нормально,
			// если сетевой адаптер будет находится в статусе
			// Disabled, это порождается выполнением программного кода,
			// однако во время работы программа всегда устанавливается
			// внутренний статус сетевого адаптера - "DOWN".
			//
			// Если сетевой адаптер выключен (в статусе DISABLED), но
			// для системы он включен (в статусе ACTIVE), значит он был
			// выключен из вне и для корректной работы программы необходимо его
			// включить.
			adapterStatus, err := pws.GetNetAdapterStatus(name)
			if err != nil {
				panic(fmt.Sprintf("%s Ошибка при попытке получить статус сетевого адаптера: %v", funcLabel, err))
			}

			systemStatus := d.GetStatus()

			if systemStatus == device.ACTIVE && adapterStatus == models.DISABLED {
				// Для корректно включения адаптера
				// используем перезагрузку.
				//
				// Плюсом использования перезагрузки
				// вместо включения является отлавливание
				// частой попытки выключения, что приведет
				// к остановке программы.
				d.Synchronizer().RunSyncORWait(
					device.RESTART_SYNC_KEY,
					func() {
						d.Restart(funcLabel)
					},
				)

				continue
			}

			// Еще существует статус, при котором
			// адаптер считается "мертвым" - Not Present.
			//
			// Попробуем его перезагрузить в таком случае
			// Если не получится, значит адаптер придется
			// чинить пользователю самостоятельно.
			if adapterStatus == models.NOT_PRESENT {
				d.Synchronizer().RunSyncORWait(
					device.RESTART_SYNC_KEY,
					func() {
						d.Restart(funcLabel)
					},
				)

				continue
			}

			// Connecting
			// Если сетевой адаптер смог корректно
			// подключиться к сети, то есть получил сетевой статус
			// Connected, значит можно (и нужно) проверить его
			// через системный запрос на адрес, который ему
			// выдал DHCP сети, к которой он смог подключиться.
			netAdapterState, err := pws.GetNetAdapterNetState(name)
			if err != nil {
				panic(fmt.Sprintf("%s Ошибка при попытке получить сетевое состояние сетевого адаптера: %v", funcLabel, err))
			}

			if netAdapterState == models.CONNECTED {
				// Получаем установившийся адрес
				ipAddress, err := pws.GetNetAdapterIPAddress(name)
				if err != nil {
					panic(fmt.Sprintf("%s Ошибка при попытке получить ip-адрес сетевого адаптера: %v", funcLabel, err))
				}

				// Проверяем его
				ipCheckStatus, err := pws.TestNetAdapterIP(ipAddress)
				if err != nil {
					panic(fmt.Sprintf("%s Ошибка при попытке проверить ip-адрес %s сетевого адаптера: %v", funcLabel, ipAddress, err))
				}

				// Если тест не удался,
				// перезагрузим адаптер, еще раз
				// попробуем на следующем круге.
				if !ipCheckStatus {
					d.Synchronizer().RunSyncORWait(
						device.RESTART_SYNC_KEY,
						func() {
							d.Restart(funcLabel)
						},
					)

					continue
				}
			}

			// CorrectMTU
			// Так же, наравне с остальными,
			// важно MTU, с которым будет работать
			// наша сеть. Некорректные значения могут
			// сделать сеть нестабильной или вовсе ее
			// сломать, поэтому необходимо попытаться
			// вернуть MTU к необходимому значению.

			// Получаем текущее значение MTU
			adapterMTU, err := pws.GetNetAdapterMTU(name)
			if err != nil {
				panic(fmt.Sprintf("%s Ошибка при попытке получить MTU сетевого адаптера: %v", funcLabel, err))
			}

			if adapterMTU != device.STANDART_MTU {

				d.sync.RunSync("set-mtu", func() {

					// Выключаем сервис внутри программы
					d.status = device.DOWN

					// Устанавливаем MTU
					err := d.setMtu(device.STANDART_MTU)
					if err != nil {
						panic(fmt.Sprintf("%s Ошибка при попытке установить MTU сетевого адаптера: %v,", funcLabel, err))
					}

					// Выполняем внешюю перезагрузку,
					// чтобы корректно включить и переустановить
					// сетевые интерфейсы.
					d.Restart(funcLabel)
				})

				continue
			}

		}
	}()
}
