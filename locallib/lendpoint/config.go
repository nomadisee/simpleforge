package lendpoint

import (
	"context"
	"log/slog"
	"simpleforge/config"
	"simpleforge/locallib/ldata"
	"simpleforge/locallib/ldb"
)

type Config interface {
	Build(cfg config.Config, db *ldb.DB) Endpoint
}

type HandlerConfig[TRequest, TResponse any] struct {
	Path   Path
	Method Method
	Codec  Codec

	Handler func(ctx context.Context, request Request[TRequest]) (response TResponse, err error)

	queryParams map[string]struct{}

	db *ldb.DB

	logPretty bool
	logLevels map[slog.Level]struct{}

	disableAuth bool // for dev only
}

func (c HandlerConfig[TRequest, TResponse]) WithQueryParams(params ...string) HandlerConfig[TRequest, TResponse] {
	c.queryParams = make(map[string]struct{}, len(params))
	for _, p := range params {
		c.queryParams[p] = struct{}{}
	}

	return c
}

func (c HandlerConfig[TRequest, TResponse]) Build(cfg config.Config, db *ldb.DB) Endpoint {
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

	c.disableAuth = cfg.DisableAuth

	return NewEndpoint(c)
}

func (c *HandlerConfig[TRequest, TResponse]) Validate() error {
	// Defaulting

	defaulters := []ldata.Defaulter{&c.Codec}

	for _, d := range defaulters {
		d.Default()
	}

	// Validating

	validators := []ldata.Validator{c.Path, c.Method, &c.Codec}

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
