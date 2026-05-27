package endpoint

import (
	"context"
	"regexp"
	"simpleforge/libz/localctx"
)

var (
	clientRegex = regexp.MustCompile(`/client/([A-Za-z0-9_-]+)`)
	tenantRegex = regexp.MustCompile(`/tenant/([A-Za-z0-9_-]+)`)
)

func WithContextMiddleware(
	config Config,
	fn func(ctx context.Context, request any) (any, error),
) func(ctx context.Context, request any) (any, error) {
	clientSimpleName, tenantSchemaName := extractIDs(config.Path.String())

	return func(ctx context.Context, request any) (any, error) {
		if clientSimpleName != nil {
			ctx = context.WithValue(ctx, localctx.ClientCtxKey{}, *clientSimpleName)
		}

		if tenantSchemaName != nil {
			ctx = context.WithValue(ctx, localctx.TenantCtxKey{}, *tenantSchemaName)
		}

		return fn(ctx, request)
	}
}

func extractIDs(path string) (clientID *string, tenantID *string) {
	if matches := clientRegex.FindStringSubmatch(path); len(matches) > 1 {
		clientID = &matches[1]
	}

	if matches := tenantRegex.FindStringSubmatch(path); len(matches) > 1 {
		tenantID = &matches[1]
	}

	return
}
