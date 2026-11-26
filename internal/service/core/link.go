package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"main/internal/entity"
	"net"
	"net/netip"
	"time"
)

func (c *Core) StartLink(ctx context.Context, MAC string) (entity.CoreInstuctions, error) {
	tcpAddr := net.JoinHostPort(c.host, c.tcpPort)
	d := net.Dialer{}

	// цель: инициировать сопряжение с ядром
	// план:
	// 1. отправить tcp запрос с MAC нашего TAP
	// 2. получить ответ с UDP портом, ключем сопряжения и инструкциями для TAP

	c.logger.Debug("устанавливаю tcp соединение с ядром", slog.String("addr", tcpAddr))

	// устанавливаем tcp соединение
	conn, err := d.DialContext(ctx, "tcp4", tcpAddr)
	if err != nil {
		return entity.CoreInstuctions{}, fmt.Errorf("во время установления tcp соединения с ядром произошла ошибка: %w", err)
	}

	request := StartLinkRequest{
		MAC: MAC,
	}

	conn.SetWriteDeadline(time.Now().Add(TCPRequestTimeout))

	c.logger.Debug("отправляю запрос на сопряжение")

	if err := json.NewEncoder(conn).Encode(request); err != nil {
		conn.Close()
		return entity.CoreInstuctions{}, fmt.Errorf("ошибка при отправке запроса в ядро по tcp: %w", err)
	}

	conn.SetReadDeadline(time.Now().Add(StartLinkResponseTimeout))
	decoder := json.NewDecoder(conn)

	var resp StartLinkResponse
	errChan := make(chan error, 1)
	go func() {
		err := decoder.Decode(&resp)
		errChan <- err
	}()

	c.logger.Debug("ожидаю ответа на запрос на сопряжение...")

	select {
	case <-ctx.Done():
		conn.Close()
		return entity.CoreInstuctions{}, ctx.Err()
	case err := <-errChan:
		if err != nil {
			conn.Close()
			return entity.CoreInstuctions{}, fmt.Errorf("ошибка при десериализации полученного ответа от ядра по tcp: %w", err)
		}
	}

	c.logger.Debug("ответ на запрос на сопряжение получен", slog.String("инструкции ядра", fmt.Sprintf("%+v", resp)))

	virtualIP, err := netip.ParsePrefix(resp.VirtualIP)
	if err != nil {
		conn.Close()
		return entity.CoreInstuctions{}, fmt.Errorf("ошибка при парсинге виртуального адреса %s: %w", resp.VirtualIP, err)
	}

	res := entity.CoreInstuctions{
		VirtualIPAddress: virtualIP,
		MTU:              resp.MTU,
	}

	c.linkKey = resp.LinkKey
	c.udpPort = resp.UDPPort
	c.mtu = resp.MTU

	conn.SetDeadline(time.Time{})
	c.tcpDecoder = decoder
	c.tcpConn = conn

	c.logger.Debug("первая фаза сопряжение пройдена")

	return res, nil
}

func (c *Core) FinishLink(ctx context.Context) error {
	udpAddr := net.JoinHostPort(c.host, c.udpPort)
	d := net.Dialer{}

	// цель: завершить процесс сопряжения с ядром
	// план:
	// 1. отправить по полученному UDP порту ключ сопряжения
	// 2. дождаться ответа по tcp об успешном завершении сопряжения

	c.logger.Debug("открываем udp соединение с ядром", slog.String("addr", udpAddr))
	// открываем долгоживущее udp соединение с ядром
	conn, err := d.DialContext(ctx, "udp4", udpAddr)
	if err != nil {
		return fmt.Errorf("ошибка при установлении udp соединения с ядром: %w", err)
	}

	// формируем датаграмму для сопряжения
	pack := FinishLinkFrame{
		LinkKey: c.linkKey,
	}

	// превращаем ее в байты
	packBytes, err := json.Marshal(pack)
	if err != nil {
		conn.Close()
		return fmt.Errorf("ошибка сериализации данных: %w", err)
	}

	errCh := make(chan error, 1)

	var coreApprove FinishLinkCoreApprove
	var retryCount int

	// асинхронно ждем ответа
	go func() {
		c.tcpConn.SetReadDeadline(time.Now().Add(FinishLinkResponseRetries * FinishLinkResponseTimeout))
		err := c.tcpDecoder.Decode(&coreApprove)
		errCh <- err
	}()

	for retryCount < FinishLinkResponseRetries {

		c.logger.Debug("отправляю тестовую udp датаграмму в ядро", slog.Int("попытка", retryCount+1), slog.String("датаграмма", fmt.Sprintf("%+v", pack)))

		// отправляем пакет
		if _, err := conn.Write(packBytes); err != nil {
			conn.Close()
			return fmt.Errorf("ошибка отправки данных в ядро по udp: %w", err)
		}

		select {
		case err := <-errCh:
			if err != nil {
				conn.Close()
				return fmt.Errorf("ошибка при чтении подтверждения от ядра по tcp: %w", err)
			} else {
				if coreApprove.LinkKey != pack.LinkKey {
					conn.Close()
					return fmt.Errorf("ключ сопряжения не совпадает: отправленный ключ - '%s' | полученный ключ - '%s'", pack.LinkKey, coreApprove.LinkKey)
				}
				// положительное окончание сопряжения

				c.logger.Debug("сопряжение успешно установлено")

				c.linked.Store(true)
				c.tcpConn.SetDeadline(time.Time{})
				c.udpConn = conn

				return nil
			}
		case <-ctx.Done():
			conn.Close()
			return ctx.Err()
		case <-time.After(FinishLinkResponseTimeout):
			retryCount++
		}
	}

	conn.Close()
	return errors.New("не удалось дождаться от ядра подтверждения сопряжения")
}
