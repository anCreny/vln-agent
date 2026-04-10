package windows

import (
	"fmt"
	"main/internal/pkg/synchronizer"
	"main/internal/service/device"
	netinterface "main/internal/service/device/net_interface"
	"time"
)

// Активируем сетевой адаптер для работы.
//
// Включаем сетевой адаптер и подключаем интерфейс
// взаимодействия с ним.
func (d *WinTAPDevice) Activate() error {
	funcLabel := "[activate]"

	// Включаем сетевой адаптер.
	if err := d.enable(); err != nil {
		return fmt.Errorf("%s Ошибка при попытке включить сетевой адаптер: %v", funcLabel, err)
	}

	if err := d.renewNetInterface(); err != nil {
		return fmt.Errorf("%s Ошибка при попытке установить новый сетевой интерфейс: %v", funcLabel, err)
	}

	return nil
}

func (d *WinTAPDevice) GetReadStream() device.ReadStream {
	return d.readStream
}

func (d *WinTAPDevice) GetWriteStream() device.WriteStream {
	return d.writeStream
}

// Перезагрузка сетевого адаптера.
// Выполняется в тех случаях, когда
// по какой-то причине произошла критическая
// ошибка в работе оного.
//
// Примечание: любая ошибка в рамках
// перезагрузки полностью останавливает
// работу приложения, потому что это
// ключевой механизм.
func (d *WinTAPDevice) Restart(author string) {
	funcLabel := fmt.Sprintf("{Author: %s}[restart]", author)

	// При работе сетевой адаптер генерирует ошибки,
	// определенное число этих ошибок должно вызвать перезагрузку
	// сетевого адаптера, чтобы попытаться устранить появление
	// ошибок. Однако, если сетевой адаптер в течение какого-то времнеи
	// перезагружался некоторое кол-во раз, но ошибки все равно продолжают
	// появляться в большом колчестве, необходимо остановить работу приложения
	// и попросить пользователя наладить сетевой адаптер для дальнейшей работы.

	// Проверяем, если последняя перезагрузка по отношению к текущему
	// времени была раньше, чем минимальное допустимое время перезагрузки,
	// тогда нужно обнулить счетчик кол-ва перезагрузок.
	//
	// Идея в том, что "поломка" сетевого адаптера может быть
	// стихийной и зависеть от внешних факторов, которые могут
	// то появляться, то исчезать, для этого у нас интервал времени
	// в рамках которого большое количество перезагрузок будет критично
	// для работы приложения.
	if time.Since(d.lastRestart) > device.MIN_PROP_RESTART_TIME {
		d.restartCount = 0
	}

	// Если мы вышли за пределы допустимого кол-ва
	// перезагрузок, необходимо остановить работу приложения.
	if d.restartCount > device.MAX_RESTART_COUNT {
		panic(fmt.Sprintf("%s Превышено максимальное количество перезагрузок сетевого адаптера в течение %s", funcLabel, device.MIN_PROP_RESTART_TIME.String()))
	}

	// Если mutex заблокировать удалось,
	// спокойной выполняем перезагрузку
	// по следующим шагам:
	//
	// 1. Установить Status "DOWN"
	// для сетевого адаптера, чтобы
	// исключить взаимодействие с ним;
	//
	// 2. Обнулить текущий интерфейс
	// взаимодействия с адаптером;
	//
	// 3. Перезагрузить адаптер;
	//
	// 4. Восстановить сетевой интерфейс
	// взаимодействия с адаптером.

	d.status = device.DOWN

	// Мы не можем просто присвоить сетевому
	// интерфейсу пустое значение, поскольку
	// процессы протекают асинхронно и нам не нужно
	// получить панику в случайном месте.
	// Для этого просто подсунем фейковый
	// сетевой интерфейс, чтобы он "ничего не делал", но
	// и в то же время ничего и не ломал.
	d.netInterface = netinterface.NewNooPNetInterface()

	if err := d.restartNetAdapter(); err != nil {
		panic(fmt.Sprintf("%s Ошибка при попытке перезагрузить сетевой адаптер: %v", funcLabel, err))
	}

	if err := d.renewNetInterface(); err != nil {
		panic(fmt.Sprintf("%s Ошибка при попытке восстановить сетевой интерфейс: %v", funcLabel, err))
	}

	d.restartCount++
	d.lastRestart = time.Now()

	d.status = device.ACTIVE
}

func (d *WinTAPDevice) GetStatus() device.DeviceStatus {
	return d.status
}

func (d *WinTAPDevice) GetNetInterface() netinterface.NetIntreface {
	return d.netInterface
}

func (d *WinTAPDevice) Synchronizer() synchronizer.Synchronizer {
	return d.sync
}
