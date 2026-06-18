package localendpoint

import (
	"net/http"
	"simpleforge/locallib/localerr"
)

type Endpoint struct {
	Path    Path
	Method  Method
	Codec   Codec
	Handler http.Handler
}

func Endpoints(endpoints ...Config) []Config {
	return endpoints
}

func NewEndpoint[TRequest, TResponse any](config HandlerConfig[TRequest, TResponse]) Endpoint {
	var handler http.Handler

	err := config.Validate()
	if err != nil {
		panic(err)
	}

	switch config.Codec {
	case JSON:
		fallthrough
	default:
		handler = JSONHandler(config)
	}

	handler = methodHandler(config.Method, handler)

	// middleware

	handler = requestErrorMiddleware(handler)
	handler = txRunnerMiddleware(config.db.RunTx, handler)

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
			WriteError(w, localerr.MethodNotAllowed("method not allowed", ""))
			return
		}

		next.ServeHTTP(w, r)
	})
}
