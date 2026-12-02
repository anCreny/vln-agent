package corelocal

import (
	"log/slog"
	"net"
	"sync/atomic"
	"time"
)

type LocalCore struct {
	MAC net.HardwareAddr

	logger *slog.Logger

	count atomic.Int64
	done  chan struct{}
}

func (l *LocalCore) Close() {
}

func New(logger *slog.Logger) *LocalCore {
	c := &LocalCore{
		logger: logger.With(slog.String("author", SlogAuthor)),
		done:   make(chan struct{}),
	}

	go func() {
		ticker := time.NewTicker(1 * time.Second)
		for {
			select {
			case <-ticker.C:
				c.logger.Info("отчет работы локального ядра", slog.Int64("кадры/секунда", c.count.Swap(0)))
			case <-c.done:
				return
			}
		}
	}()

	return c
}
