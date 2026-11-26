package tapdevice

import (
	"context"
	"fmt"
	"log/slog"
	cnst "main/internal/const"
	"main/internal/entity"
	windowsadapter "main/internal/service/TAP-device/adapters/windows"
	"sync"
)

type TAPDevice struct {
	adapter PlatformAdapter

	healthMonitor *HealthMonitor

	inputBufferCh chan entity.Frame
	outputCh      chan entity.Frame

	wg sync.WaitGroup

	done chan struct{}

	logger *slog.Logger
}

func NewForWindows(ctx context.Context, guid string, pws windowsadapter.Powershell, logger *slog.Logger) (*TAPDevice, error) {
	adapter, err := windowsadapter.New(ctx, guid, pws, logger)
	if err != nil {
		return nil, fmt.Errorf("ошибка при формировании адаптера платформы: %w", err)
	}

	return &TAPDevice{
		adapter: adapter,
		logger:  logger,
	}, nil
}

func (t *TAPDevice) Stop() {
	close(t.done)

	t.wg.Wait()
}

func (t *TAPDevice) Init(ctx context.Context) error {

	t.healthMonitor = newHealthMonitor(t.logger)
	t.inputBufferCh = make(chan entity.Frame, cnst.FrameChannelCapacity)
	t.wg = sync.WaitGroup{}
	t.done = make(chan struct{})

	if err := t.adapter.Restart(ctx); err != nil {
		return fmt.Errorf("ошибка во время перезагрузки адаптера: %w", err)
	}

	// input
	t.wg.Add(1)
	go func() {
		defer t.wg.Done()
		for {
			select {
			case <-t.done:
				return
			case frame := <-t.inputBufferCh:
				_, err := t.adapter.Write(frame)
				t.healthMonitor.MonitorError(err)
			}
		}
	}()

	// output
	t.wg.Add(1)
	go func() {
		t.wg.Done()
		for {
			select {
			case <-t.done:
				return
			default:
				{
					frame, err := t.adapter.Read()
					t.healthMonitor.MonitorError(err)
					if err != nil {
						continue
					}

					select {
					case t.outputCh <- frame:
					default:
					}
				}
			}
		}
	}()

	return nil

}
