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

	debugFlag := pflag.Bool("debug", false, "Включает вывод логов отладки.")

	guid := pflag.String("guid", "", "Идентификатор адаптера сети в windows.")

	host := pflag.String("core_host", "", "Адрес ядра.")

	tcpPort := pflag.String("core_port", "", "TCP порт ядра.")

	pflag.Parse()

	if guid == nil || *guid == "" {
		return Config{}, false, errors.New("guid не предоставлен")
	}

	if host == nil || *host == "" {
		return Config{}, false, errors.New("core_host не предоставлен")
	}

	if tcpPort == nil || *tcpPort == "" {
		return Config{}, false, errors.New("core_port не предоставлен")
	}

	return Config{
		GUID:        *guid,
		CoreHost:    *host,
		CoreTCPPort: *tcpPort,
	}, *debugFlag, nil
}
