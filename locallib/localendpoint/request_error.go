package localendpoint

import (
	"encoding/json"
	"log"
	"net/http"

	"simpleforge/locallib/localerr"
)

func WriteError(w http.ResponseWriter, err error) {
	localErr := localerr.Normalize(err)
	status := localErr.Kind.Status()

	if status >= http.StatusInternalServerError {
		log.Printf("internal error: %+v", localErr.Err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]any{
			"status":     localErr.Kind.Status(),
			"kind":       localErr.Kind,
			"message":    localErr.Message,
			"suggestion": localErr.Suggestion,
		},
	})
}

func requestErrorMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			recovered := recover()
			if recovered == nil {
				return
			}

			err, ok := recovered.(error)
			if !ok {
				panic(recovered)
			}

			WriteError(w, err)
		}()

		next.ServeHTTP(w, r)
	})
}

func panicBadRequest(err error) {
	panic(localerr.Wrap(localerr.KindBadRequest, err.Error(), "inspect your request", err))
}
