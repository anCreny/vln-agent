package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	cnst "main/internal/const"
	"main/internal/entity"
	"net"
	"net/netip"
	"time"
)

func (c *Core) Link(ctx context.Context, MAC net.HardwareAddr, setInstructions func(ctx context.Context, instructions entity.CoreInstuctions) error) error {
	tcpAddr := net.JoinHostPort(c.host, c.tcpPort)
	d := net.Dialer{}

	// цель: инициировать сопряжение с ядром
	// план:
	// 1. отправить tcp запрос с MAC нашего TAP
	// 2. получить ответ с UDP портом, ключем сопряжения и инструкциями для TAP

	c.logger.Debug("устанавливаю tcp соединение с ядром", slog.String("addr", tcpAddr))

	// устанавливаем tcp соединение
	tcpConn, err := d.DialContext(ctx, "tcp4", tcpAddr)
	if err != nil {
		return fmt.Errorf("во время установки tcp соединения с ядром произошла ошибка: %w", err)
	}

	request := StartLinkRequest{
		MAC: MAC,
	}

	tcpConn.SetWriteDeadline(time.Now().Add(TCPRequestTimeout))

	c.logger.Debug("отправляю запрос на сопряжение")

	if err := json.NewEncoder(tcpConn).Encode(request); err != nil {
		tcpConn.Close()
		return fmt.Errorf("ошибка при отправке запроса в ядро по tcp: %w", err)
	}

	tcpConn.SetReadDeadline(time.Now().Add(StartLinkResponseTimeout))
	decoder := json.NewDecoder(tcpConn)

	var resp StartLinkResponse
	errChan := make(chan error, 1)
	go func() {
		err := decoder.Decode(&resp)
		errChan <- err
	}()

	c.logger.Debug("ожидаю ответ на запрос сопряжения...")

	select {
	case <-ctx.Done():
		if err := tcpConn.Close(); err != nil {
			c.logger.Warn("tcp соединение закрылось в ошибкой", slog.Any("error", err))
		}
		return ctx.Err()
	case err := <-errChan:
		if err != nil {
			if err := tcpConn.Close(); err != nil {
				c.logger.Warn("tcp соединение закрылось в ошибкой", slog.Any("error", err))
			}
			return fmt.Errorf("ошибка при десериализации полученного ответа от ядра по tcp: %w", err)
		}
	}

	c.logger.Debug("ответ на запрос сопряжения получен", slog.String("инструкции ядра", fmt.Sprintf("%+v", resp)))

	virtualIP, err := netip.ParsePrefix(resp.VirtualIP)
	if err != nil {
		if err := tcpConn.Close(); err != nil {
			c.logger.Warn("tcp соединение закрылось в ошибкой", slog.Any("error", err))
		}

		return fmt.Errorf("ошибка при парсинге виртуального адреса %s: %w", resp.VirtualIP, err)
	}

	instructions := entity.CoreInstuctions{
		VirtualIPAddress: virtualIP,
		MTU:              resp.MTU,
	}

	// устанавливаем инструкции ядра
	if err := setInstructions(ctx, instructions); err != nil {
		if err := tcpConn.Close(); err != nil {
			c.logger.Warn("tcp соединение закрылось в ошибкой", slog.Any("error", err))
		}

		return fmt.Errorf("произошла ошибка при применении настроек ядра: %w", err)
	}

	c.mtu = resp.MTU

	tcpConn.SetDeadline(time.Time{})

	udpAddr := net.JoinHostPort(c.host, resp.UDPPort)

	c.logger.Debug("открываем udp соединение с ядром", slog.String("addr", udpAddr))
	// открываем долгоживущее udp соединение с ядром
	udpConn, err := d.DialContext(ctx, "udp4", udpAddr)
	if err != nil {
		if err := tcpConn.Close(); err != nil {
			c.logger.Warn("tcp соединение закрылось в ошибкой", slog.Any("error", err))
		}

		return fmt.Errorf("ошибка при установлении udp соединения с ядром: %w", err)
	}

	// формируем датаграмму для сопряжения
	pack := FinishLinkFrame{
		LinkKey: resp.LinkKey,
	}

	// превращаем ее в байты
	packBytes, err := json.Marshal(pack)
	if err != nil {
		if err := tcpConn.Close(); err != nil {
			c.logger.Warn("tcp соединение закрылось в ошибкой", slog.Any("error", err))
		}

		if err := udpConn.Close(); err != nil {
			c.logger.Warn("udp соединение закрылось в ошибкой", slog.Any("error", err))
		}
		return fmt.Errorf("ошибка сериализации данных: %w", err)
	}

	errCh := make(chan error, 1)

	var coreApprove FinishLinkCoreApprove
	var retryCount int

	// асинхронно ждем ответа
	go func() {
		tcpConn.SetReadDeadline(time.Now().Add(FinishLinkResponseRetries * FinishLinkResponseTimeout))
		err := decoder.Decode(&coreApprove)
		errCh <- err
	}()

	for retryCount < FinishLinkResponseRetries {

		c.logger.Debug("отправляю тестовую udp датаграмму в ядро", slog.Int("попытка", retryCount+1), slog.String("датаграмма", fmt.Sprintf("%+v", pack)))

		// отправляем пакет
		if _, err := udpConn.Write(packBytes); err != nil {
			if err := tcpConn.Close(); err != nil {
				c.logger.Warn("tcp соединение закрылось в ошибкой", slog.Any("error", err))
			}

			if err := udpConn.Close(); err != nil {
				c.logger.Warn("udp соединение закрылось в ошибкой", slog.Any("error", err))
			}
			return fmt.Errorf("ошибка отправки данных в ядро по udp: %w", err)
		}

		select {
		case err := <-errCh:
			if err != nil {
				if err := tcpConn.Close(); err != nil {
					c.logger.Warn("tcp соединение закрылось в ошибкой", slog.Any("error", err))
				}

				if err := udpConn.Close(); err != nil {
					c.logger.Warn("udp соединение закрылось в ошибкой", slog.Any("error", err))
				}

				return fmt.Errorf("ошибка при чтении подтверждения от ядра по tcp: %w", err)
			} else {
				if coreApprove.LinkKey != pack.LinkKey {
					if err := tcpConn.Close(); err != nil {
						c.logger.Warn("tcp соединение закрылось в ошибкой", slog.Any("error", err))
					}

					if err := udpConn.Close(); err != nil {
						c.logger.Warn("udp соединение закрылось в ошибкой", slog.Any("error", err))
					}

					return fmt.Errorf("ключ сопряжения не совпадает: отправленный ключ - '%s' | полученный ключ - '%s'", pack.LinkKey, coreApprove.LinkKey)
				}
				// положительное окончание сопряжения

				c.logger.Debug("сопряжение успешно установлено")

				c.udpConn = udpConn

				tcpConn.SetDeadline(time.Time{})
				c.tcpConn = tcpConn

				return nil
			}
		case <-ctx.Done():
			if err := tcpConn.Close(); err != nil {
				c.logger.Warn("tcp соединение закрылось в ошибкой", slog.Any("error", err))
			}

			if err := udpConn.Close(); err != nil {
				c.logger.Warn("udp соединение закрылось в ошибкой", slog.Any("error", err))
			}

			return ctx.Err()
		case <-time.After(FinishLinkResponseTimeout):
			retryCount++
		}
	}

	if err := tcpConn.Close(); err != nil {
		c.logger.Warn("tcp соединение закрылось в ошибкой", slog.Any("error", err))
	}

	if err := udpConn.Close(); err != nil {
		c.logger.Warn("udp соединение закрылось в ошибкой", slog.Any("error", err))
	}

	return errors.New("не удалось дождаться от ядра подтверждения сопряжения")
}

func (c *Core) ProcessTCPConnection(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
			buf := make([]byte, c.mtu+cnst.FrameSizeAddtitional)
			bytes, err := c.tcpConn.Read(buf)
			if err != nil {
				if errors.Is(err, net.ErrClosed) {
					return nil
				}

				if errors.Is(err, io.EOF) {
					return errors.New("соединение с ядром разоравно")
				}

				c.logger.Warn("ошибка чтения пакета из tcp соединения", slog.Any("error", err))
				continue
			}

			pack := buf[:bytes]

			c.logger.Info("пришел пакет из tcp соединения, обработка команд не реализована, обработан не будет.", slog.String("package", string(pack)))
		}
	}
}
