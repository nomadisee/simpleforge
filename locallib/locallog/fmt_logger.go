package locallog

import (
	"context"
	"fmt"
	"log/slog"
	"simpleforge/locallib/localerr"
)

type FmtLogger struct {
	enabledLevels map[slog.Level]struct{}
	logger        *slog.Logger
}

func NewFmtLogger(levels []slog.Level) *slog.Logger {
	enabledLevels := make(map[slog.Level]struct{})
	for _, level := range levels {
		enabledLevels[level] = struct{}{}
	}

	fmtLogger := FmtLogger{
		enabledLevels: enabledLevels,
	}

	logger := slog.New(&fmtLogger)

	fmtLogger.logger = logger

	return logger
}

func (h *FmtLogger) EnabledForContext(ctx context.Context, levels map[slog.Level]struct{}) context.Context {
	h.enabledLevels = levels
	return context.WithValue(ctx, LoggerKey{}, true)
}

func (h *FmtLogger) Enabled(ctx context.Context, level slog.Level) bool {
	enabled, ok := ctx.Value(LoggerKey{}).(bool)
	if !ok {
		return false
	}

	if _, ok := h.enabledLevels[level]; !ok {
		return false
	}

	return enabled
}

func (h *FmtLogger) Handle(ctx context.Context, record slog.Record) error {
	if !h.Enabled(ctx, record.Level) {
		return localerr.Validation("FmtLogger is not enabled", "enabled FmtLogger in context using FmtLogger.EnabledForContext")
	}

	fmt.Printf("[%s] %s", record.Level, record.Message)
	return nil
}

func (h *FmtLogger) WithAttrs(attrs []slog.Attr) slog.Handler {
	h.logger = h.logger.With(attrs)
	return h
}

func (h *FmtLogger) WithGroup(name string) slog.Handler {
	h.logger = h.logger.WithGroup(name)
	return h
}
