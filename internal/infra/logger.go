package infra

import (
	"log/slog"
	"os"

	"github.com/Today-Asked/Fulfill-Backend/internal/lib"
)

func NewLogger(env lib.Env) *slog.Logger {
	level := slog.LevelInfo
	if env.GetAppEnv() == "local" {
		level = slog.LevelDebug
	}

	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
	}))
}
