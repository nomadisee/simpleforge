package locallog

import (
	"context"
	"simpleforge/locallib/localctx"
	"time"
)

func RequestDurationMs(ctx context.Context) int64 {
	start, ok := ctx.Value(localctx.RequestTimeKey{}).(time.Time)
	if !ok {
		return 0
	}

	return time.Since(start).Milliseconds()
}
