package tapdevice

import (
	"log/slog"
	"main/internal/entity"
	"sync"
)

func (t *TAPDevice) HealthStatus() entity.HealthStatus {
	return t.healthMonitor.GetHealthStatus()
}

type HealthMonitor struct {
	healthIndex int
	done        chan struct{}
	errorCh     chan error

	logger *slog.Logger

	mu sync.RWMutex
}

func newHealthMonitor(logger *slog.Logger) *HealthMonitor {
	hm := &HealthMonitor{
		healthIndex: 100,
		errorCh:     make(chan error, 100),
		done:        make(chan struct{}),
		logger: logger.With(
			slog.Attr{
				Key:   "system",
				Value: slog.StringValue("health"),
			},
		),
	}

	go func() {
		for {
			select {
			case err, ok := <-hm.errorCh:
				{
					if !ok {
						return
					}

					hm.weightError(err)
				}
			case <-hm.done:
				{
					return
				}
			}
		}
	}()

	return hm
}

func (hm *HealthMonitor) Stop() {
	if hm == nil {
		return
	}

	close(hm.done)
}

func (hm *HealthMonitor) GetHealthStatus() entity.HealthStatus {
	if hm == nil {
		return entity.Good
	}

	hm.mu.RLock()
	index := hm.healthIndex
	hm.mu.RUnlock()

	if index < 30 {
		return entity.Sick
	}

	if index < 70 {
		return entity.Moderate
	}

	return entity.Good
}

func (hm *HealthMonitor) weightError(err error) {
	if hm == nil {
		return
	}

	hm.mu.Lock()
	defer hm.mu.Unlock()

	if err != nil {
		if hm.healthIndex == 0 {
			return
		}
		hm.healthIndex--
	} else {
		if hm.healthIndex == 100 {
			return
		}
		hm.healthIndex++
	}

}

func (hm *HealthMonitor) MonitorError(err error) {
	if hm == nil {
		return
	}

	select {
	case hm.errorCh <- err:
	default:
	}
}
