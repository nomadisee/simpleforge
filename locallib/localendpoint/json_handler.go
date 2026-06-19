package localendpoint

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"simpleforge/locallib/localctx"
	"simpleforge/locallib/localerr"
	"simpleforge/locallib/locallog"
	"strings"
	"time"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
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

			logger := locallog.UniversalLogger(ctx).
				With(locallog.RequestIdKey, ctx.Value(localctx.RequestIDCtxKey{})).
				With(locallog.MethodKey, config.Method).
				With(locallog.PathKey, config.Path).
				With(locallog.TenantKey, ctx.Value(localctx.TenantCtxKey{}))

			logger.Info("request received")
			logger.Debug("request object", locallog.StructKey, req)

			// handle
			resp, err := config.Handler(ctx, req)

			status := http.StatusOK
			text := http.StatusText(status)
			if err != nil {
				status, text = localerr.HttpDefinition(err)
			}

			logger = logger.
				With(locallog.DurationMsKey, locallog.RequestDurationMs(ctx)).
				With(locallog.StatusKey, status).
				With(locallog.StatusTextKey, text)

			if err != nil {
				if status >= 500 {
					logger.Error("request failed", locallog.ErrorKey, err)
				} else {
					logger.Warn("request rejected", locallog.ErrorKey, err)
				}

				return resp, err
			}

			logger.Info("request completed successfully")
			logger.Debug("response object", locallog.StructKey, resp, locallog.StatusKey, status, locallog.StatusTextKey, text)

			return resp, err
		},
		func(ctx context.Context, r *http.Request) (any, error) {
			if tenant := r.PathValue(Tenant); tenant != "" {
				ctx = context.WithValue(ctx, localctx.TenantCtxKey{}, tenant)
				apiKey := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
				if apiKey == "" {
					return nil, localerr.Unauthorized("unauthorized", "ensure your authorization header is valid for the tenant")
				}

				matched, err := CheckApiKey(ctx, config.db, tenant, apiKey)
				if err != nil {
					return nil, err
				}

				if !matched {
					return nil, localerr.Unauthorized("unauthorized", "ensure your authorization header is valid for the tenant")
				}
			}

			body, err := decodeJSONBody[TRequest](r)
			if err != nil {
				return nil, err
			}

			return NewRequest(r, body, config.getQueryParams()), nil
		},

		func(_ context.Context, w http.ResponseWriter, response any) error {
			w.Header().Set("Content-Type", "application/json")
			return json.NewEncoder(w).Encode(response)
		},

		kithttp.ServerBefore(func(ctx context.Context, r *http.Request) context.Context {
			requestId := r.Header.Get("X-Request-ID")
			if strings.TrimSpace(requestId) == "" {
				requestId = uuid.New().String()
			}

			ctx = context.WithValue(ctx, localctx.RequestIDCtxKey{}, requestId)
			ctx = context.WithValue(ctx, localctx.RequestTimeKey{}, time.Now())

			if tenant := r.PathValue(Tenant); tenant != "" {
				ctx = context.WithValue(ctx, localctx.TenantCtxKey{}, tenant)
			}

			ctx = locallog.WithFmtLogger(ctx, config.logPretty, config.logLevels)

			return ctx
		}),

		kithttp.ServerErrorEncoder(func(_ context.Context, err error, w http.ResponseWriter) {
			WriteError(w, err)
		}),
	)
}

func decodeJSONBody[TRequest any](r *http.Request) (TRequest, error) {
	var body TRequest

	if !shouldDecodeBody(r.Method) {
		return body, nil
	}

	if r.Body == nil || r.Body == http.NoBody {
		return body, nil
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		if errors.Is(err, io.EOF) {
			return body, nil
		}

		return body, localerr.BadRequest("invalid JSON request body", "inspect request for syntax errors")
	}

	return body, nil
}

func shouldDecodeBody(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut:
		return true
	default:
		return false
	}
}
