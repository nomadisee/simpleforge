package localendpoint

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"simpleforge/locallib/localctx"
)

func TestTxRunnerMiddlewareInstallsRunnerWhenProvided(t *testing.T) {
	calledRunner := false
	runner := func(ctx context.Context, fn func(context.Context) error) error {
		calledRunner = true
		return fn(ctx)
	}

	handler := txRunnerMiddleware(runner, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := localctx.WithinTx(r.Context(), func(context.Context) error { return nil }); err != nil {
			t.Fatalf("WithinTx() error = %v", err)
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))

	if !calledRunner {
		t.Fatalf("runner was not called")
	}
}

func TestTxRunnerMiddlewareIsNoopWhenRunnerIsNil(t *testing.T) {
	called := false
	handler := txRunnerMiddleware(nil, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	}))

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))

	if !called {
		t.Fatalf("next handler was not called")
	}
	if rr.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusNoContent)
	}
}
