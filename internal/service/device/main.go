package device

import (
	"main/internal/pkg/synchronizer"
	netinterface "main/internal/service/device/net_interface"
	"time"
)

const (
	RESTART_SYNC_KEY = "[restart]"
)

// Константные настройки адаптера
const (
	STANDART_MTU          = 1400
	NET_CAPACITY          = 1000
	NET_ERRORS_LIMIT      = 100
	MAX_RESTART_COUNT     = 3
	MIN_PROP_RESTART_TIME = 5 * time.Minute
)

// Статус сетевого интерфейса.
type DeviceStatus int

const (
	ACTIVE = DeviceStatus(iota)
	DOWN
)

type TAPDevice interface {
	GetStatus() DeviceStatus
	GetNetInterface() netinterface.NetIntreface
	Synchronizer() synchronizer.Synchronizer
	Restart(author string)
}
