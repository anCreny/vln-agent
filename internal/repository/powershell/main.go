package powershell

import "log/slog"

type Powershell struct {
	logger *slog.Logger
}

func New(logger *slog.Logger) *Powershell {
	return &Powershell{
		logger: logger.With(slog.String("repo", "powershell")),
	}
}
