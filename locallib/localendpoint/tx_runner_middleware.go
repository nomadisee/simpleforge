package localendpoint

import (
	"net/http"
	"simpleforge/locallib/localctx"
)

func txRunnerMiddleware(runner localctx.TxRunner, next http.Handler) http.Handler {
	if runner == nil {
		return next
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := localctx.WithTxRunner(r.Context(), runner)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
