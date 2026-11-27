package corelocal

import (
	"log/slog"
)

type LocalCore struct {
	MAC string

	logger *slog.Logger
}

func (l *LocalCore) Init() error {
	return nil
}

func (l *LocalCore) Stop() {
	return
}

func New(logger *slog.Logger) *LocalCore {
	return &LocalCore{
		logger: logger.With(slog.String("author", SlogAuthor)),
	}
}
