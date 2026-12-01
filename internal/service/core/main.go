package core

import (
	"log/slog"
	"net"
)

// правила работы с core:
//
// 1. Создать сопряжение с удаленным ядром
// с помощью функций StartLink() и FinishLink()
// 2. Инициализировать работу через Init()
// 3. Читать через канал readCh, который
// возвращается из функции ReadChannel()
// / отправлять через SendPackage()

// правила перезагрузки:
//
// 1. Вызвать Stop(), дождаться завершения
// 2. Повторить сопряжение
// 3. Повторить Init()

type Core struct {
	host    string
	tcpPort string

	mtu int

	udpConn net.Conn
	tcpConn net.Conn

	logger *slog.Logger
}

func New(host, tcpPort string, logger *slog.Logger) *Core {
	return &Core{
		host:    host,
		tcpPort: tcpPort,
		logger: logger.With(slog.Attr{
			Key:   "author",
			Value: slog.StringValue(SlogAuthor),
		}),
	}
}

func (c *Core) Close() {
	if c.udpConn != nil {
		if err := c.udpConn.Close(); err != nil {
			c.logger.Warn("udp соединение с ядром закрылось с ошибкой", slog.String("error", err.Error()))
		}
	}

	c.tcpConn.Close()
}
