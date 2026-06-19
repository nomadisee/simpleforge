package localctx

import (
	"context"
	"log/slog"
	"simpleforge/locallib/locallog"
)

func WithFmtLogger(ctx context.Context, pretty bool, levels map[slog.Level]struct{}) context.Context {
	logger := locallog.NewFmtLogger(pretty, levels)
	return logger.EnabledForContext(ctx, logger.Levels())
}

// TODO: support multiple loggers using type switch
func UniversalLogger(ctx context.Context) *slog.Logger {
	return ctx.Value(locallog.LoggerKey{}).(*locallog.FmtLogger).Logger()
}

func DomainLogger(ctx context.Context, domain string) *slog.Logger {
	return UniversalLogger(ctx).With("domain", domain)
}
