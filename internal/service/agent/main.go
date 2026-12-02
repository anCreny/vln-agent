package agent

import (
	"log/slog"
)

type Agent struct {
	tap  TAPDevice
	core VLNCore

	logger *slog.Logger

	healthMonitor *HealthMonitor

	stop chan struct{}
}

func New(tap TAPDevice, core VLNCore, logger *slog.Logger) *Agent {
	return &Agent{
		tap:  tap,
		core: core,
		stop: make(chan struct{}),
		logger: logger.With(slog.Attr{
			Key:   "author",
			Value: slog.StringValue(SlogAuthor),
		}),
	}
}
