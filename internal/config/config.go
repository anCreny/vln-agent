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

// Config, debug, dry, error
func Init() (Config, bool, bool, error) {

	debugFlag := pflag.Bool("debug", false, "Включает вывод логов отладки.")

	dryFlag := pflag.Bool("dry", false, "Изолированный запуск.")

	guid := pflag.String("guid", "", "Идентификатор адаптера сети в windows.")

	host := pflag.String("core_host", "", "Адрес ядра.")

	tcpPort := pflag.String("core_port", "", "TCP порт ядра.")

	pflag.Parse()

	if *guid == "" {
		return Config{}, false, false, errors.New("guid не предоставлен")
	}

	if !*dryFlag {

		if *host == "" {
			return Config{}, false, false, errors.New("core_host не предоставлен")
		}

		if *tcpPort == "" {
			return Config{}, false, false, errors.New("core_port не предоставлен")
		}

	}

	return Config{
		GUID:        *guid,
		CoreHost:    *host,
		CoreTCPPort: *tcpPort,
	}, *debugFlag, *dryFlag, nil
}
