package agent

import (
	"log/slog"
	"main/internal/entity"
	"sync"
	"sync/atomic"
	"time"
)

func (a *Agent) MonitorHealth() {
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		for {
			select {
			case <-ticker.C:
				a.logger.Debug("проводится проверка здоровья систем")

				// tap
				a.healthMonitor.tapMu.RLock()
				tapHealthIndex := a.healthMonitor.tapHealthIndex
				a.healthMonitor.tapMu.RUnlock()

				tapHealthStatus := MapHealthIndex(tapHealthIndex)

				switch tapHealthStatus {
				case entity.Good:
					a.logger.Debug("отчет здоровья tap", slog.Int("health_index", int(tapHealthIndex)))
				case entity.Moderate:
					a.logger.Warn("была обнаружена деградация здоровья tap")
				case entity.Sick:
					a.logger.Warn("был обнаружен критический уровень здоровья tap")

					a.logger.Warn("проводится перезагрузка tap...")
					a.healthMonitor.tapRestart.Store(true)
					if err := a.RestartTAP(); err != nil {
						a.logger.Error("во время перезагрузки tap произошла ошибка", slog.String("error", err.Error()))
						a.logger.Warn("агент будет выключен")
						a.Stop()
						return
					}
					a.healthMonitor.ResetTAPHealth()
					a.healthMonitor.tapRestart.Store(false)
					a.logger.Warn("tap успешно перезагружен")
				}

				// core
				a.healthMonitor.coreMu.RLock()
				coreHealthIndex := a.healthMonitor.coreHealthIndex
				a.healthMonitor.coreMu.RUnlock()

				coreHealthStatus := MapHealthIndex(coreHealthIndex)

				switch coreHealthStatus {
				case entity.Good:
					a.logger.Debug("отчет здоровья core", slog.Int("health_index", int(coreHealthIndex)))
				case entity.Moderate:
					a.logger.Warn("была обнаружена деградация здоровья core")
				case entity.Sick:
					a.logger.Warn("был обнаружен критический уровень здоровья core")

					a.logger.Warn("проводится перезагрузка core...")
					a.healthMonitor.coreRestart.Store(true)
					if err := a.RestartCore(); err != nil {
						a.logger.Error("во время перезагрузки core произошла ошибка", slog.String("error", err.Error()))
						a.logger.Warn("агент будет выключен")
						a.Stop()
						return
					}

					a.healthMonitor.ResetCoreHealth()
					a.healthMonitor.coreRestart.Store(false)
					a.logger.Warn("core успешно перезагружен")
				}

			case <-a.stop:
				a.logger.Debug("проверка здоровья остановлена")
				return
			}
		}

	}()
}

func (a *Agent) RestartTAP() error {
	// TODO: реализовать
	return nil

}

func (a *Agent) RestartCore() error {
	// TODO: реализовать
	return nil
}

type HealthMonitor struct {
	coreHealthIndex uint32
	tapHealthIndex  uint32

	coreHealthCh chan error
	tapHealthCh  chan error

	coreMu sync.RWMutex
	tapMu  sync.RWMutex

	coreRestart atomic.Bool
	tapRestart  atomic.Bool

	stop chan struct{}

	logger *slog.Logger
}

func startHealthMonitoring(logger *slog.Logger) *HealthMonitor {
	hm := &HealthMonitor{
		logger: logger.With(slog.String("system", "health")),
	}

	hm.coreHealthIndex = 100
	hm.coreHealthCh = make(chan error, 1000)

	hm.tapHealthIndex = 100
	hm.tapHealthCh = make(chan error, 1000)

	// core
	go func() {
		for {
			select {
			case err, ok := <-hm.coreHealthCh:
				if !ok {
					return
				}

				if hm.coreRestart.Load() {
					continue
				}

				if err != nil {
					hm.DecrementCore()
				} else {
					hm.IncrementCore()
				}

			case <-hm.stop:
				return
			}
		}
	}()

	// tap
	go func() {
		for {
			select {
			case err, ok := <-hm.tapHealthCh:
				if !ok {
					return
				}

				if hm.tapRestart.Load() {
					continue
				}

				if err != nil {
					hm.DecrementTAP()
				} else {
					hm.IncrementTAP()
				}

			case <-hm.stop:
				return
			}
		}
	}()

	return hm
}

func (hm *HealthMonitor) Stop() {
	close(hm.stop)
}

func (hm *HealthMonitor) noteCoreError(err error) {
	if hm.coreRestart.Load() {
		return
	}

	select {
	case hm.coreHealthCh <- err:
	default:
	}
}

func (hm *HealthMonitor) noteTAPError(err error) {
	if hm.tapRestart.Load() {
		return
	}

	select {
	case hm.tapHealthCh <- err:
	default:
	}
}

func (hm *HealthMonitor) ResetCoreHealth() {
	hm.coreHealthIndex = 100
}

func (hm *HealthMonitor) ResetTAPHealth() {
	hm.tapHealthIndex = 100
}

func MapHealthIndex(index uint32) entity.HealthStatus {
	if index < 30 {
		return entity.Sick
	}

	if index < 70 {
		return entity.Moderate
	}

	return entity.Good
}

func (hm *HealthMonitor) IncrementCore() {
	hm.coreMu.Lock()
	defer hm.coreMu.Unlock()

	if hm.coreHealthIndex == 100 {
		return
	}

	hm.coreHealthIndex++
}

func (hm *HealthMonitor) DecrementCore() {
	hm.coreMu.Lock()
	defer hm.coreMu.Unlock()

	if hm.coreHealthIndex == 0 {
		return
	}

	hm.coreHealthIndex--
}

func (hm *HealthMonitor) IncrementTAP() {
	hm.tapMu.Lock()
	defer hm.tapMu.Unlock()

	if hm.tapHealthIndex == 100 {
		return
	}

	hm.tapHealthIndex++
}

func (hm *HealthMonitor) DecrementTAP() {
	hm.tapMu.Lock()
	defer hm.tapMu.Unlock()

	if hm.tapHealthIndex == 0 {
		return
	}

	hm.tapHealthIndex--
}
