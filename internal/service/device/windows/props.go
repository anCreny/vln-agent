package windows

import (
	"fmt"
	"main/internal/repository/windows/powershell/models"

	"github.com/songgao/water"
)

// WARN: данная функция сломает
// сетевой интерфейс взаимодействия и
// включит сетевой адаптер.
func (d *WinTAPDevice) setMtu(mtu int) error {
	funcLabel := "[set-mtu]"

	pws := d.winTerminal.Powershell
	name := d.adapterName

	// Установим MTU
	if err := pws.SetNetAdapterMTU(name, mtu); err != nil {
		return fmt.Errorf("%s Ошибка при попытке установить MTU сетевого адаптера: %v", funcLabel, err)
	}

	// Теперь дождемся того, что оно будет установлено
	// корректно.
	var retryesCount int

	for {

		// Перезагружаем сетевой адаптер.
		if err := d.restartNetAdapter(); err != nil {
			return fmt.Errorf("%s Ошибка при попытке перезагрузки сетевого адаптера: %v", funcLabel, err)
		}

		// Теперь проверим установилось ли MTU.

		// Получим текущий MTU.
		currentMTU, err := pws.GetNetAdapterMTU(name)
		if err != nil {
			return fmt.Errorf("%s Ошибка при получении MTU сетевого адаптера: %v", funcLabel, err)
		}

		// Сравним текущий MTU с необходимым.
		if currentMTU == mtu {
			break
		}

		// Если 5 попыток не хватило,
		// чтобы MTU установился,
		// значит произошла какая-то ошибка.
		if retryesCount == 4 {
			return fmt.Errorf("%s Превышено время ожидания MTU сетевого адаптера", funcLabel)
		}

		retryesCount++
	}

	return nil
}

func (d *WinTAPDevice) enable() error {
	funcLabel := "[enable]"

	pws := d.winTerminal.Powershell
	name := d.adapterName
	targetStatus := models.UP

	// Получим текущий статус,
	// а вдруг он уже тот, что нам нужен
	currentStatus, err := pws.GetNetAdapterStatus(name)
	if err != nil {
		return fmt.Errorf("%s Ошибка при попытке получения статуса сетевого адаптера: %v", funcLabel, err)
	}

	// Если адаптер уже находится в необходимом статусе
	// незачем его переводить и ожидать повторно
	if currentStatus == targetStatus {
		return nil
	}
	// Включаем
	if err := pws.EnableNetAdapter(name); err != nil {
		return fmt.Errorf("%s Ошибка при попытке инициализировать включение сетевого адаптера: %v", funcLabel, err)
	}

	// Ожидаем корректного включения
	if err := waitForStatus(targetStatus, func() (models.Status, error) {
		return pws.GetNetAdapterStatus(name)
	}, 3); err != nil {
		return fmt.Errorf("%s Ошибка во время ожидания статуса UP: %v", funcLabel, err)
	}

	return nil
}

func (d *WinTAPDevice) disable() error {
	funcLabel := "[disable]"

	pws := d.winTerminal.Powershell
	name := d.adapterName
	targetStatus := models.DISABLED

	// Получим текущий статус,
	// а вдруг он уже тот, что нам нужен
	currentStatus, err := pws.GetNetAdapterStatus(name)
	if err != nil {
		return fmt.Errorf("%s Ошибка при попытке получения статуса сетевого адаптера: %v", funcLabel, err)
	}

	// Если адаптер уже находится в необходимом статусе
	// незачем его переводить и ожидать повторно
	if currentStatus == targetStatus {
		return nil
	}

	// Выключаем
	if err := pws.DisableNetAdapter(name); err != nil {
		return fmt.Errorf("%s Ошибка при попытке инициализировать выключение сетевого адаптера: %v", funcLabel, err)
	}

	// Ожидаем корректного выключения
	if err := waitForStatus(targetStatus, func() (models.Status, error) {
		return pws.GetNetAdapterStatus(name)
	}, 3); err != nil {
		return fmt.Errorf("%s Ошибка во время ожидания статуса DISABLED: %v", funcLabel, err)
	}

	return nil
}

func (d *WinTAPDevice) renewNetInterface() error {
	funcLabel := "[renew-net-interface]"

	name := d.adapterName

	if d.netInterface != nil {
		if err := d.netInterface.Close(); err != nil {
			return fmt.Errorf("%s Ошибка при попытке закрыть предыдущее соединение с сетевым адаптером: %v", funcLabel, err)
		}
	}

	netConfig := water.Config{
		DeviceType: water.TAP,
	}

	netConfig.Name = name

	netIf, err := water.New(netConfig)
	if err != nil {
		return fmt.Errorf("%s Ошибка при подключении к сетевому адаптеру: %v", funcLabel, err)
	}

	d.netInterface = netIf

	return nil
}

func (d *WinTAPDevice) restartNetAdapter() error {
	funcLabel := "[restart-net-adapter]"

	// Выключаем адаптер.
	if err := d.disable(); err != nil {
		return fmt.Errorf("%s Ошибка при попытке выключить device: %v", funcLabel, err)
	}

	// Включаем адаптер.
	if err := d.enable(); err != nil {
		return fmt.Errorf("%s Ошибка при попытке включить device: %v", funcLabel, err)
	}

	return nil
}
