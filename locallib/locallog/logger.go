package locallog

import (
	"context"
	"log/slog"
	"simpleforge/locallib/localctx"
)

func WithFmtLogger(ctx context.Context, pretty bool, levels map[slog.Level]struct{}) context.Context {
	logger := NewFmtLogger(pretty, levels)
	return logger.EnabledForContext(ctx, logger.Levels())
}

// TODO: support multiple loggers using type switch
func UniversalLogger(ctx context.Context) *slog.Logger {
	args := []ArgTuple[string, any]{
		{RequestIdKey, ctx.Value(localctx.RequestIDCtxKey{})},
		{RequestTimeKey, ctx.Value(localctx.RequestTimeKey{})},
		{TenantKey, ctx.Value(localctx.TenantCtxKey{})},
	}

	value, ok := ctx.Value(localctx.LoggerKey{}).(*FmtLogger)
	if !ok || value == nil {
		return slog.Default()
	}

	logger := value.Logger()

	for _, arg := range args {
		if arg.Second != nil {
			logger = logger.With(arg.First, arg.Second)
		}
	}

	return logger
}

func AppLogger(ctx context.Context, domain string, operation string) *slog.Logger {
	args := []ArgTuple[string, any]{
		{DomainKey, domain},
		{OperationKey, operation},
	}

	logger := UniversalLogger(ctx)

	for _, arg := range args {
		if arg.Second != nil {
			logger = logger.With(arg.First, arg.Second)
		}
	}

	logger.Debug("[APP LOGGER CONTEXT CREATED]")

	return logger
}
