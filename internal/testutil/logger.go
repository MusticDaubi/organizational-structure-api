package testutil

import (
	"io"
	"log/slog"
)

func NewTestLogger() *slog.Logger {
	opts := &slog.HandlerOptions{Level: slog.LevelError}
	return slog.New(slog.NewTextHandler(io.Discard, opts))
}
