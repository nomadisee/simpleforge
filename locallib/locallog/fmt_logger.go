package locallog

import (
	"context"
	"fmt"
	"log/slog"
)

type FmtLogger struct {
	levels map[slog.Level]struct{}
	logger *slog.Logger
}

func NewFmtLogger(levels map[slog.Level]struct{}) *FmtLogger {
	fmtLogger := FmtLogger{
		levels: levels,
	}

	logger := slog.New(&fmtLogger)

	fmtLogger.logger = logger

	return &fmtLogger
}

func (h *FmtLogger) Levels() map[slog.Level]struct{} {
	return h.levels
}

func (h *FmtLogger) Logger() *slog.Logger {
	return h.logger
}

func (h *FmtLogger) EnabledForContext(ctx context.Context, levels map[slog.Level]struct{}) context.Context {
	h.levels = levels
	return context.WithValue(ctx, LoggerKey{}, h)
}

func (h *FmtLogger) Enabled(ctx context.Context, level slog.Level) bool {
	if _, ok := h.levels[level]; !ok {
		return false
	}

	return true
}

func (h *FmtLogger) Handle(ctx context.Context, record slog.Record) error {
	fmt.Printf("[%s] : %s\n", record.Level, record.Message)

	record.Attrs(func(attr slog.Attr) bool {
		fmt.Printf("%s=%v\n", attr.Key, attr.Value)
		return true
	})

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
