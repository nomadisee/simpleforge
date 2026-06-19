package localendpoint

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEndpointsPreservesConfigs(t *testing.T) {
	one := HandlerConfig[struct{}, struct{}]{Path: "/one", Method: GET, Codec: JSON}
	two := HandlerConfig[struct{}, struct{}]{Path: "/two", Method: POST, Codec: JSON}

	got := Endpoints(one, two)
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
}

func TestMethodHandlerAllowsConfiguredMethod(t *testing.T) {
	called := false
	handler := methodHandler(GET, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

func TestMethodHandlerRejectsWrongMethodWithAllowHeader(t *testing.T) {
	called := false
	handler := methodHandler(POST, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))

	if called {
		t.Fatalf("next handler was called for wrong method")
	}
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusMethodNotAllowed)
	}
	if got := rr.Header().Get("Allow"); got != http.MethodPost {
		t.Fatalf("Allow = %q, want POST", got)
	}
}
