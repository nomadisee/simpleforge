package localendpoint

import (
	"encoding/json"
	"net/http"
)

type RequestError struct {
	Status  int
	Message string
	Err     error
}

func (e RequestError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return http.StatusText(e.Status)
}

func BadRequest(err error) RequestError {
	return RequestError{
		Status:  http.StatusBadRequest,
		Message: err.Error(),
		Err:     err,
	}
}

func requestErrorMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			recovered := recover()
			if recovered == nil {
				return
			}

			err, ok := recovered.(RequestError)
			if !ok {
				panic(recovered)
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(err.Status)

			_ = json.NewEncoder(w).Encode(map[string]any{
				"error": err.Error(),
			})
		}()

		next.ServeHTTP(w, r)
	})
}

func panicBadRequest(err error) {
	panic(BadRequest(err))
}
