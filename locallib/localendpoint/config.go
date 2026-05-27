package localendpoint

import (
	"context"
	"simpleforge/locallib/localctx"
	"simpleforge/locallib/localdata"
)

type Config interface {
	Build(runner localctx.TxRunner) Endpoint
}

type HandlerConfig[TRequest, TResponse any] struct {
	Path   Path
	Method Method
	Codec  Codec

	txRunner localctx.TxRunner

	Handler func(ctx context.Context, request TRequest) (response TResponse, err error)
}

func (c HandlerConfig[TRequest, TResponse]) Build(runner localctx.TxRunner) Endpoint {
	c.txRunner = runner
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
