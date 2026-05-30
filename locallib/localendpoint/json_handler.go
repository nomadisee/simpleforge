package localendpoint

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"simpleforge/locallib/localctx"

	kithttp "github.com/go-kit/kit/transport/http"
)

func JSONHandler[TRequest any, TResponse any](
	config HandlerConfig[TRequest, TResponse],
) http.Handler {
	specificEndpoint := config.Handler

	genericEndpoint := func(ctx context.Context, request any) (any, error) {
		req, ok := request.(TRequest)
		if !ok {
			return nil, errors.New("invalid request type")
		}

		return specificEndpoint(ctx, req)
	}

	decoder := func(_ context.Context, r *http.Request) (any, error) {
		var req TRequest

		if r.Method == http.MethodGet {
			request, ok := any(r).(TRequest)
			if !ok {
				return nil, errors.New("GET request type must be *http.Request")
			}

			return request, nil
		}

		if r.Body == nil {
			return req, nil
		}

		err := json.NewDecoder(r.Body).Decode(&req)
		return req, err
	}

	return kithttp.NewServer(
		genericEndpoint,
		decoder,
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
	)
}
