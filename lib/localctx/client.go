package localctx

import (
	"context"
	"simpleforge/domain/client"
	"simpleforge/domain/generic"
)

type clientContext struct {
	clientId   client.ClientId
	clientName generic.Name
}

func (c *clientContext) ClientId() client.ClientId {
	return c.clientId
}

func (c *clientContext) ClientName() generic.Name {
	return c.clientName
}

func GetClientId(ctx context.Context) (client.ClientId, bool) {
	switch o := ctx.(type) {
	case Context:
		return o.ClientId(), true
	default:
		return client.ClientId{}, false
	}
}

func GetClientName(ctx context.Context) (generic.Name, bool) {
	switch o := ctx.(type) {
	case Context:
		return o.ClientName(), true
	default:
		return "", false
	}
}
