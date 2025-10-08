package logger

import (
	"log/slog"
	"os"
	"strings"
)

func NewLogger(logLevel string) *slog.Logger {
	return slog.New(
		slog.NewJSONHandler(
			os.Stdout,
			&slog.HandlerOptions{
				AddSource: true,
				Level: map[string]slog.Leveler{
					"DEBUG": slog.LevelDebug,
					"INFO":  slog.LevelInfo,
					"WARN":  slog.LevelWarn,
					"ERROR": slog.LevelError,
				}[strings.ToUpper(logLevel)],
			},
		),
	)
}
