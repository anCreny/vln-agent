package agent

import (
	"log/slog"
	"time"
)

func (a *Agent) MonitoringHealth() {
	ticker := time.NewTicker(10 * time.Second)
	go func() {
		for {
			select {
			case <-a.stop:
				return
			case <-ticker.C:
				a.logger.Debug("проверка здоровья Core", slog.String("health", string(a.core.HealthStatus())))
				a.logger.Debug("проверка здоровья TAP", slog.String("health", string(a.tap.HealthStatus())))
			}
		}
	}()
}
