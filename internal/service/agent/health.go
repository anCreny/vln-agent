package agent

import (
	"log/slog"
	"main/internal/entity"
	"sync"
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
				tapHealthStatus := MapHealthIndex(a.healthMonitor.tapHealthIndex)

				switch tapHealthStatus {
				case entity.Good:
					a.logger.Debug("отчет здоровья tap", slog.Int("health_index", int(a.healthMonitor.tapHealthIndex)))
				case entity.Moderate:
					a.logger.Warn("была обнаружена деградация здоровья tap")
				case entity.Sick:
					a.logger.Warn("был обнаружен критический уровень здоровья tap")

					a.logger.Warn("проводится перезагрузка tap...")
					if err := a.RestartTAP(); err != nil {
						a.logger.Error("во время перезагрузки tap произошла ошибка", slog.String("error", err.Error()))
						a.logger.Warn("агент будет выключен")
						a.Stop()
						return
					}
					a.healthMonitor.ResetTAPHealth()
					a.logger.Warn("tap успешно перезагружен")
				}

				// core
				coreHealthStatus := MapHealthIndex(a.healthMonitor.coreHealthIndex)

				switch coreHealthStatus {
				case entity.Good:
					a.logger.Debug("отчет здоровья core", slog.Int("health_index", int(a.healthMonitor.coreHealthIndex)))
				case entity.Moderate:
					a.logger.Warn("была обнаружена деградация здоровья core")
				case entity.Sick:
					a.logger.Warn("был обнаружен критический уровень здоровья core")

					a.logger.Warn("проводится перезагрузка core...")
					if err := a.RestartCore(); err != nil {
						a.logger.Error("во время перезагрузки core произошла ошибка", slog.String("error", err.Error()))
						a.logger.Warn("агент будет выключен")
						a.Stop()
						return
					}

					a.healthMonitor.ResetCoreHealth()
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

	stop chan struct{}

	mu sync.Mutex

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

				if err != nil {
					Decrement(hm.coreHealthIndex)
				} else {
					Increment(hm.coreHealthIndex)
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

				if err != nil {
					Decrement(hm.tapHealthIndex)
				} else {
					Increment(hm.tapHealthIndex)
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
	select {
	case hm.coreHealthCh <- err:
	default:
	}
}

func (hm *HealthMonitor) noteTAPError(err error) {
	select {
	case hm.tapHealthCh <- err:
	default:
	}
}

func (hm *HealthMonitor) ResetCoreHealth() {
	hm.coreHealthCh = make(chan error, 1000)
	hm.coreHealthIndex = 100
}

func (hm *HealthMonitor) ResetTAPHealth() {
	hm.tapHealthCh = make(chan error, 1000)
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

func Increment(index uint32) uint32 {
	if index == 100 {
		return index
	}

	return index + 1
}

func Decrement(index uint32) uint32 {
	if index == 0 {
		return index
	}

	return index - 1
}
