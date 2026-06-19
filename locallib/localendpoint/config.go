package localendpoint

import (
	"context"
	"log/slog"
	"simpleforge/config"
	"simpleforge/locallib/localdata"
	"simpleforge/locallib/localdb"
)

type Config interface {
	Build(cfg config.Config, db *localdb.DB) Endpoint
}

type HandlerConfig[TRequest, TResponse any] struct {
	Path   Path
	Method Method
	Codec  Codec

	Handler func(ctx context.Context, request Request[TRequest]) (response TResponse, err error)

	queryParams map[string]struct{}

	db *localdb.DB

	logPretty bool
	logLevels map[slog.Level]struct{}
}

func (c HandlerConfig[TRequest, TResponse]) WithQueryParams(params ...string) HandlerConfig[TRequest, TResponse] {
	c.queryParams = make(map[string]struct{}, len(params))
	for _, p := range params {
		c.queryParams[p] = struct{}{}
	}

	return c
}

func (c HandlerConfig[TRequest, TResponse]) Build(cfg config.Config, db *localdb.DB) Endpoint {
	// LOGGER-LEVELS

	logLevels := make(map[slog.Level]struct{})
	for _, logLevel := range cfg.LogLevels {
		switch logLevel {
		case "debug":
			logLevels[slog.LevelDebug] = struct{}{}
		case "info":
			logLevels[slog.LevelInfo] = struct{}{}
		case "warn":
			logLevels[slog.LevelWarn] = struct{}{}
		case "error":
			logLevels[slog.LevelError] = struct{}{}
		}
	}

	c.db = db
	c.logPretty = cfg.LogPretty
	c.logLevels = logLevels
	return NewEndpoint(c)
}

func (c *HandlerConfig[TRequest, TResponse]) Validate() error {
	// Defaulting

	defaulters := []localdata.Defaulter{&c.Codec}

	for _, d := range defaulters {
		d.Default()
	}

	// Validating

	validators := []localdata.Validator{c.Path, c.Method, &c.Codec}

	for _, v := range validators {
		if err := v.Validate(); err != nil {
			return err
		}
	}

	return nil
}

func (c HandlerConfig[TRequest, TResponse]) getQueryParams() map[string]struct{} {
	if c.queryParams == nil {
		return map[string]struct{}{}
	}

	return c.queryParams
}
