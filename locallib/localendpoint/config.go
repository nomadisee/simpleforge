package localendpoint

import (
	"context"
	"simpleforge/locallib/localdata"
	"simpleforge/locallib/localdb"
)

type Config interface {
	Build(db *localdb.DB) Endpoint
}

type HandlerConfig[TRequest, TResponse any] struct {
	Path   Path
	Method Method
	Codec  Codec

	queryParams map[string]struct{}

	db *localdb.DB

	Handler func(ctx context.Context, request Request[TRequest]) (response TResponse, err error)
}

func (c HandlerConfig[TRequest, TResponse]) WithQueryParams(params ...string) HandlerConfig[TRequest, TResponse] {
	c.queryParams = make(map[string]struct{}, len(params))
	for _, p := range params {
		c.queryParams[p] = struct{}{}
	}

	return c
}

func (c HandlerConfig[TRequest, TResponse]) Build(db *localdb.DB) Endpoint {
	c.db = db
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
