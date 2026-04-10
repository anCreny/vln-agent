package config

import (
	"fmt"
	"os"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

const CONFIG_PATH = "/etc/vln.conf"

type Config struct {
	InterfaceName string `mapstructure:"interface_name" default:"amb0"`
	CoreAddress   string `mapstructure:"core_address"`
}

func Init() (Config, bool, error) {

	// Стандартный путь для конфига в системе: /etc/vln.conf

	// Проверяем существует ли файл конфига в системе
	if _, err := os.Open(CONFIG_PATH); os.IsNotExist(err) {

		// Если файла нет, не запускаем работу приложения,
		// потому что для работы очень важно иметь IP-адрес
		// ядра, которое будет менеджерить frames.
		return Config{}, false, fmt.Errorf("[config-init-config_path] Файл конфигурации не существует по пути %s", CONFIG_PATH)
	} else if err != nil {

		// Проверяем нет ли других ошибок
		// при открытии файла.
		return Config{}, false, fmt.Errorf("[config-init-config_path] Ошибка при попытке открытия файла конфигурации по пути %s", CONFIG_PATH)
	}

	// Обрабатываем флаг debug,
	// чтобы понимать какие логи выводить в дальнейшем.
	debugFlag := pflag.Bool("debug", false, "Enable debug mod for logs.")

	// Указываем путь к файлу конфигурации.
	viper.SetConfigFile(CONFIG_PATH)

	var cfg Config

	if err := viper.Unmarshal(&cfg); err != nil {
		return Config{}, false, fmt.Errorf("[config-init-unmarshal-config] Ошибка unmarshal конфига: %v", err)
	}

	return cfg, *debugFlag, nil

}
