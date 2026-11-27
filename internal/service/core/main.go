package core

import (
	"encoding/json"
	"fmt"
	"log/slog"
	cnst "main/internal/const"
	"main/internal/entity"
	"net"
	"sync"
	"sync/atomic"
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
	udpPort string

	linkKey string
	mtu     int

	tcpConn    net.Conn
	tcpDecoder *json.Decoder
	udpConn    net.Conn

	inputBufferCh chan entity.Frame
	outputCh      chan entity.Frame

	linked atomic.Bool

	done chan struct{}

	logger *slog.Logger

	wg sync.WaitGroup

	healthMonitor *HealthMonitor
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

func (c *Core) Stop() {

	if c.done != nil {
		close(c.done)
	}

	c.wg.Wait()

	if c.tcpConn != nil {
		c.tcpConn.Close()
	}

	if c.udpConn != nil {
		c.udpConn.Close()
	}

	c.linked.Store(false)
}

func (c *Core) Init() error {
	if !c.linked.Load() {
		return fmt.Errorf("сопряжение не установлено")
	}

	c.inputBufferCh = make(chan entity.Frame, cnst.FrameChannelCapacity)
	c.outputCh = make(chan entity.Frame, cnst.FrameChannelCapacity)
	c.done = make(chan struct{})
	c.wg = sync.WaitGroup{}
	c.healthMonitor = newHealthMonitor(c.logger)

	// прием на запись из вне
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		for {
			select {
			case frame, ok := <-c.inputBufferCh:
				{
					if !ok {
						return
					}

					_, err := c.udpConn.Write(frame)
					c.healthMonitor.MonitorError(err)
				}
			case <-c.done:
				c.logger.Info("прием на запись закрыт")
				return
			}
		}
	}()

	// читаем из ядра и отправляем во вне
	c.wg.Add(1)
	go func() {
		c.wg.Done()
		for {
			select {
			case <-c.done:
				c.logger.Info("чтение ядра закрыто")
				return
			default:

				buf := make([]byte, c.mtu+14)
				l, err := c.udpConn.Read(buf)
				c.healthMonitor.MonitorError(err)
				if err != nil {
					continue
				}

				frame := buf[:l]

				select {
				case c.outputCh <- frame:
				default:
				}
			}
		}
	}()

	return nil
}
