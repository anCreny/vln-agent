package windows

import (
	"context"
	"errors"
	"fmt"
	"main/internal/pkg/synchronizer"
	"main/internal/repository/windows"
	"main/internal/repository/windows/powershell"
	"main/internal/repository/windows/powershell/models"
	"main/internal/service/device"
	netinterface "main/internal/service/device/net_interface"
	"time"
)

type WinTAPDevice struct {
	netInterface netinterface.NetIntreface
	adapterName  string
	winTerminal  *windows.Terminal

	status device.DeviceStatus

	lastRestart  time.Time
	restartCount int

	readStream  device.ReadStream
	writeStream device.WriteStream

	sync synchronizer.Synchronizer
}

func NewWinDevice(ctx context.Context, winTerminal *windows.Terminal, name *string) (device.TAPDevice, error) {
	funcLabel := "[new-win-device]"

	// Порядок действий для определения
	// сетевого адаптера:
	//
	// 1. Найти сетевой адаптер и
	// запомнить его имя;
	// 2. Настроить сетевой адаптер;
	// 3. Запустить параллельные процессы
	// чтения и записи (не будут работать,
	// пока адаптер в статусе "DOWN").

	tapDevice := WinTAPDevice{
		winTerminal: winTerminal,
	}

	pws := winTerminal.Powershell

	// Сразу определяем, что сетевой адаптер пока
	// в выключеном состоянии.
	tapDevice.status = device.DOWN

	// Либо на основе имени, либо из всего списка
	// ищем сетевые адаптеры в системе.
	var netAdapter models.NetAdapter

	if name != nil && *name != "" {
		adapter, err := pws.GetNetAdapterByName(*name)
		if err != nil {
			return nil, fmt.Errorf("%s Ошибка при получении сетевого адаптера: %v", funcLabel, err)
		}

		netAdapter = adapter

	} else {
		adapters, err := pws.GetNetAdapters(powershell.GetNetAdaptersOpts{Limit: 1, TapOnly: true})
		if err != nil {

			// Если не было найдено ни одного TAP адаптера,
			// значит нужно сообщить пользователю, что таковых
			// нет в системе и их нужно установить самостоятельно.
			if errors.Is(err, powershell.NotFoundErr) {
				return nil, fmt.Errorf("%s Необходимо установить TAP драйвер.", funcLabel)
			}

			return nil, fmt.Errorf("%s Ошибка при получении списка сетевых адаптеров: %v", funcLabel, err)
		}

		// Маловероятная ошибка
		if len(adapters) == 0 {
			return nil, fmt.Errorf("%s Было получено нулевое количество сетевых адаптеров: %v", funcLabel, err)
		}

		netAdapter = adapters[0]
	}

	// Запоминаем только имя сетевого адаптера
	// для дальнейшей идентификации этого достаточно.
	//
	// Все остальные данные будут получены динамически,
	// потому что могут произвольно меняться.
	tapDevice.adapterName = netAdapter.Name

	// Самая сложная часть - настройка сетевого адаптера.

	// Для начала выключаем сетевой адаптер,
	// чтобы не было проблем с настройкой.
	if err := tapDevice.disable(); err != nil {
		return nil, fmt.Errorf("%s Ошибка при попытке выключить сетевой адаптер: %v", funcLabel, err)
	}

	// Теперь включим автоматический DHCP.
	if err := pws.EnableNetAdapterDHCP(tapDevice.adapterName); err != nil {
		return nil, fmt.Errorf("%s Ошибка при включении DHCP сетевого адаптера: %v", funcLabel, err)
	}

	// Сразу после обнуляем текущее положение
	// адреса для сетевого адаптера,
	// для корректной работы с DHCP.
	if err := pws.ResetNetAdapterAddress(tapDevice.adapterName); err != nil {
		return nil, fmt.Errorf("%s Ошибка при попытке сброса адреса сетевого адаптера: %v", funcLabel, err)
	}

	// Далее устанавливаем кастомный MTU
	if err := tapDevice.setMtu(device.STANDART_MTU); err != nil {
		return nil, fmt.Errorf("%s Ошибка при попытке установить MTU: %v", funcLabel, err)
	}

	// Настраиваем синхронизатор
	tapDevice.sync = synchronizer.New(3)

	// Запускаем каналы чтения и записи
	// и сохраняем их.

	readStream := device.InitReadStream(&tapDevice, ctx)
	writeSteam := device.InitWriteStream(&tapDevice, ctx)

	tapDevice.readStream = readStream
	tapDevice.writeStream = writeSteam

	return &tapDevice, nil
}
