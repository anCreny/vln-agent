package config

import (
	"errors"

	"github.com/spf13/pflag"
)

type Config struct {
	GUID        string
	CoreHost    string
	CoreTCPPort string
}

func Init() (Config, bool, error) {

	var debugFlag bool

	debugFlagValue := pflag.Bool("debug", false, "Включает вывод логов отладки.")
	if debugFlagValue != nil {
		debugFlag = *debugFlagValue
	}

	guid := pflag.String("guid", "", "Идентификатор адаптера сети в windows.")
	if guid == nil {
		return Config{}, false, errors.New("guid не предоставлен")
	}

	host := pflag.String("core_host", "", "Адрес ядра.")
	if host == nil {
		return Config{}, false, errors.New("core_host не предоставлен")
	}

	tcpPort := pflag.String("core_port", "", "TCP порт ядра.")
	if tcpPort == nil {
		return Config{}, false, errors.New("core_port не предоставлен")
	}

	return Config{
		GUID:        *guid,
		CoreHost:    *host,
		CoreTCPPort: *tcpPort,
	}, debugFlag, nil
}
