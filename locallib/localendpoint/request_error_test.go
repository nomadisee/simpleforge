package localendpoint

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"simpleforge/locallib/localerr"
)

func TestWriteErrorWritesNormalizedJSONError(t *testing.T) {
	rr := httptest.NewRecorder()

	WriteError(rr, localerr.NotFound("player not found", ""))

	if rr.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusNotFound)
	}
	if got := rr.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", got)
	}

	var body map[string]map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("response was not JSON: %v", err)
	}
	if body["error"]["kind"] != string(localerr.KindNotFound) {
		t.Fatalf("kind = %#v, want not_found", body["error"]["kind"])
	}
	if body["error"]["message"] != "player not found" {
		t.Fatalf("message = %#v, want player not found", body["error"]["message"])
	}
}

func TestRequestErrorMiddlewareConvertsErrorPanicsToResponses(t *testing.T) {
	handler := requestErrorMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic(localerr.BadRequest("bad input", ""))
	}))

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusBadRequest)
	}
}

func TestRequestErrorMiddlewareRethrowsNonErrorPanics(t *testing.T) {
	handler := requestErrorMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	}))

	defer func() {
		recovered := recover()
		if recovered != "boom" {
			t.Fatalf("recovered = %#v, want boom", recovered)
		}
	}()

	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
}

func TestPanicBadRequestWrapsOriginalError(t *testing.T) {
	root := errors.New("bad")
	defer func() {
		recovered := recover()
		if recovered == nil {
			t.Fatalf("panicBadRequest did not panic")
		}
		err, ok := recovered.(error)
		if !ok {
			t.Fatalf("panic = %#v, want error", recovered)
		}
		if !localerr.Is(err, localerr.KindBadRequest) {
			t.Fatalf("panic error = %v, want bad request", err)
		}
		if !errors.Is(err, root) {
			t.Fatalf("panic error does not wrap root")
		}
	}()

	panicBadRequest(root)
}
