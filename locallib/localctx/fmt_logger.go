package localctx

import (
	"context"
	"log/slog"
	"simpleforge/locallib/locallog"
)

func WithFmtLogger(ctx context.Context, levels map[slog.Level]struct{}) context.Context {
	logger := locallog.NewFmtLogger(levels)
	return logger.EnabledForContext(ctx, logger.Levels())
}

// TODO: support multiple loggers using type switch
func Logger(ctx context.Context) *slog.Logger {
	return ctx.Value(locallog.LoggerKey{}).(*locallog.FmtLogger).Logger()
}
