package localctx

import (
	"context"
	"simpleforge/domain/client"
	"simpleforge/domain/generic"
	"time"
)

type Context struct {
	ctx context.Context

	clientContext
	metadataContext
}

func NewContext(
	ctx context.Context,
	clientId client.ClientId,
	clientName generic.Name,
	metadata map[string]any,
) Context {
	return Context{
		ctx: ctx,
		clientContext: clientContext{
			clientId:   clientId,
			clientName: clientName,
		},
		metadataContext: metadataContext{
			metadata: metadata,
		},
	}
}

func (ctx Context) Deadline() (deadline time.Time, ok bool) {
	return ctx.ctx.Deadline()
}

func (ctx Context) Done() <-chan struct{} {
	return ctx.ctx.Done()
}

func (ctx Context) Err() error {
	return ctx.ctx.Err()
}

func (ctx Context) Value(key any) any {
	return ctx.ctx.Value(key)
}
