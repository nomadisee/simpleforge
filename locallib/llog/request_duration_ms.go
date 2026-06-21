package llog

import (
	"context"
	"simpleforge/locallib/lctx"
	"time"
)

func RequestDurationMs(ctx context.Context) int64 {
	start, ok := ctx.Value(lctx.RequestTimeKey{}).(time.Time)
	if !ok {
		return 0
	}

	return time.Since(start).Milliseconds()
}
