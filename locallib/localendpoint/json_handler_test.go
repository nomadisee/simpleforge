package localendpoint

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"simpleforge/locallib/localctx"
)

func TestJSONHandlerPost(t *testing.T) {
	type request struct {
		Name string `json:"name"`
	}
	type response struct {
		Name string `json:"name"`
	}

	handler := JSONHandler(HandlerConfig[request, response]{
		Handler: func(_ context.Context, r request) (response, error) {
			return response{Name: r.Name}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"region"}`))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body = %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	var got response
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if got.Name != "region" {
		t.Fatalf("response.Name = %q, want region", got.Name)
	}
}

func TestJSONHandlerGet(t *testing.T) {
	t.Run("passes http request to handler and sets tenant context", func(t *testing.T) {
		called := false
		handler := JSONHandler(HandlerConfig[*http.Request, map[string]string]{
			Handler: func(ctx context.Context, r *http.Request) (map[string]string, error) {
				called = true
				tenant, _ := ctx.Value(localctx.TenantCtxKey{}).(string)
				return map[string]string{
					"tenant": tenant,
					"q":      r.URL.Query().Get("q"),
				}, nil
			},
		})

		req := httptest.NewRequest(http.MethodGet, "/tenant/acme/attributes?q=region", nil)
		req.SetPathValue(Tenant, "acme")
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d, body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}

		if !called {
			t.Fatal("handler was not called")
		}

		var got map[string]string
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
			t.Fatalf("decode response: %v", err)
		}

		if got["tenant"] != "acme" || got["q"] != "region" {
			t.Fatalf("response = %#v, want tenant acme and q region", got)
		}
	})

	t.Run("GET with non request type returns error", func(t *testing.T) {
		handler := JSONHandler(HandlerConfig[struct{}, struct{}]{
			Handler: func(_ context.Context, _ struct{}) (struct{}, error) {
				return struct{}{}, nil
			},
		})

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code == http.StatusOK {
			t.Fatalf("status = %d, want non-200", rec.Code)
		}
	})
}
