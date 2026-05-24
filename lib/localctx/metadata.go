package localctx

import (
	"context"
)

type metadataContext struct {
	metadata map[string]any
}

func (c metadataContext) Metadata(key string) (any, bool) {
	value, ok := c.metadata[key]
	return value, ok
}

func GetMetadata[T any](ctx context.Context, key string) (T, bool) {
	if c, ok := ctx.(Context); ok {
		if value, ok := c.Metadata(key); ok {
			if t, ok := value.(T); ok {
				return t, true
			}
		}
	}

	var zero T
	return zero, false
}
