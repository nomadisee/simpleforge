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
		Handler: func(_ context.Context, r Request[request]) (response, error) {
			return response{Name: r.Body.Name}, nil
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

func TestJSONHandlerPostInvalidJSON(t *testing.T) {
	type request struct {
		Name string `json:"name"`
	}

	handler := JSONHandler(HandlerConfig[request, struct{}]{
		Handler: func(_ context.Context, _ Request[request]) (struct{}, error) {
			t.Fatal("handler should not be called")
			return struct{}{}, nil
		},
	})

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{`))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body = %s", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
}

func TestJSONHandlerGet(t *testing.T) {
	t.Run("passes request wrapper to handler and sets tenant context", func(t *testing.T) {
		called := false

		handler := JSONHandler(HandlerConfig[any, map[string]string]{
			Handler: func(ctx context.Context, r Request[any]) (map[string]string, error) {
				called = true
				tenant, _ := ctx.Value(localctx.TenantCtxKey{}).(string)

				return map[string]string{
					"tenant": tenant,
					"q":      r.Params().HTTP.URL.Query().Get("q"),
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
}

func TestJSONHandlerDeleteDoesNotDecodeBodyAndKeepsQueryParams(t *testing.T) {
	type response struct {
		Name string `json:"name"`
	}

	handler := JSONHandler(
		HandlerConfig[any, response]{
			Handler: func(_ context.Context, r Request[any]) (response, error) {
				return response{
					Name: MustQueryParam[string](r.Params(), AttributeName),
				}, nil
			},
		}.WithQueryParams(AttributeName),
	)

	req := httptest.NewRequest(http.MethodDelete, "/attribute?attribute_name=region", nil)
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

func TestJSONHandlerDeleteIgnoresInvalidBody(t *testing.T) {
	type response struct {
		Name string `json:"name"`
	}

	handler := JSONHandler(
		HandlerConfig[any, response]{
			Handler: func(_ context.Context, r Request[any]) (response, error) {
				return response{
					Name: MustQueryParam[string](r.Params(), AttributeName),
				}, nil
			},
		}.WithQueryParams(AttributeName),
	)

	req := httptest.NewRequest(http.MethodDelete, "/attribute?attribute_name=region", strings.NewReader(`{`))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body = %s", rec.Code, http.StatusOK, rec.Body.String())
	}
}
