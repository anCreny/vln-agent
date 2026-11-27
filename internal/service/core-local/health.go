package corelocal

import "main/internal/entity"

func (l *LocalCore) HealthStatus() entity.HealthStatus {
	// у такого ядра со здоровьем всегда все хорошо
	return entity.Good
}
