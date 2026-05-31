package localendpoint

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"simpleforge/locallib/localctx"
	"simpleforge/locallib/localerr"

	kithttp "github.com/go-kit/kit/transport/http"
)

func JSONHandler[TRequest any, TResponse any](
	config HandlerConfig[TRequest, TResponse],
) http.Handler {
	return kithttp.NewServer(
		func(ctx context.Context, request any) (any, error) {
			req, ok := request.(Request[TRequest])
			if !ok {
				return nil, errors.New("invalid request type")
			}

			return config.Handler(ctx, req)
		},
		func(_ context.Context, r *http.Request) (any, error) {
			var body TRequest

			if r.Body != nil && r.Method != http.MethodGet {
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					return nil, localerr.BadRequest("invalid JSON request body")
				}
			}

			return NewRequest(r, body, config.queryParams), nil
		},

		func(_ context.Context, w http.ResponseWriter, response any) error {
			w.Header().Set("Content-Type", "application/json")
			return json.NewEncoder(w).Encode(response)
		},

		kithttp.ServerBefore(func(ctx context.Context, r *http.Request) context.Context {
			if tenant := r.PathValue(Tenant); tenant != "" {
				ctx = context.WithValue(ctx, localctx.TenantCtxKey{}, tenant)
			}

			return ctx
		}),

		kithttp.ServerErrorEncoder(func(_ context.Context, err error, w http.ResponseWriter) {
			WriteError(w, err)
		}),
	)
}
