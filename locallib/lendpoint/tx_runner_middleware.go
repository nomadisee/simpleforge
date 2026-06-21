package lendpoint

import (
	"net/http"
	"simpleforge/locallib/lctx"
)

func txRunnerMiddleware(runner lctx.TxRunner, next http.Handler) http.Handler {
	if runner == nil {
		return next
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := lctx.WithTxRunner(r.Context(), runner)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
