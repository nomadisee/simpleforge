package endpoint

import (
	"context"
	"net/http"
)

type Endpoint struct {
	Path    Path
	Method  Method
	Codec   Codec
	Handler http.Handler
}

func Endpoints(endpoints ...Endpoint) []Endpoint {
	return endpoints
}

func NewEndpoint[TRequest, TResponse any](
	config Config,
	fn func(ctx context.Context, request TRequest) (response TResponse, err error),
) Endpoint {
	var handler http.Handler

	err := config.Validate()
	if err != nil {
		panic(err)
	}

	switch config.Codec {
	case JSON:
		fallthrough
	default:
		handler = JSONHandler(config, fn)
	}

	handler = methodHandler(config.Method, handler)

	return Endpoint{
		Path:    config.Path,
		Method:  config.Method,
		Codec:   config.Codec,
		Handler: handler,
	}
}

func methodHandler(method Method, next http.Handler) http.Handler {
	methodString := method.String()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != methodString {
			w.Header().Set("Allow", methodString)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		next.ServeHTTP(w, r)
	})
}
