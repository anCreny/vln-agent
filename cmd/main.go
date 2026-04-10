package main

import (
	"fmt"
	"main/internal/config"
	"os"

	"github.com/sirupsen/logrus"
)

func main() {

	// Получаем конфиг и флаг
	cfg, debug, err := config.Init()
	if err != nil {
		fmt.Printf("[main] Ошибка при инициализация конфига: %v", err)
	}

	logrus.SetFormatter(&logrus.TextFormatter{})
	logrus.SetOutput(os.Stdout)
	logrus.SetLevel(logrus.InfoLevel)
	if debug {
		logrus.SetLevel(logrus.DebugLevel)
	}

}
