package agent

import (
	"log/slog"
	"main/internal/entity"
)

type Agent struct {
	tap  TAPDevice
	core VLNCore

	logger *slog.Logger

	coreReadCh <-chan entity.Frame
	tapReadCh  <-chan entity.Frame

	stop chan struct{}
}

func New(tap TAPDevice, core VLNCore, logger *slog.Logger) *Agent {
	return &Agent{
		tap:  tap,
		core: core,
		logger: logger.WithGroup(SlogGroupName).With(slog.Attr{
			Key:   "author",
			Value: slog.StringValue(SlogAuthor),
		}),
	}
}
