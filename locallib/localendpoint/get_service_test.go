package localendpoint

import (
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
)

func TestPathVariable(t *testing.T) {
	t.Run("string success", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/tenant/acme", nil)
		r.SetPathValue(Tenant, "acme")

		got, err := PathVariable(r, Tenant, StringDecoder)
		if err != nil {
			t.Fatalf("PathVariable() error = %v", err)
		}

		if got != "acme" {
			t.Fatalf("PathVariable() = %q, want acme", got)
		}
	})

	t.Run("int success", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/page/42", nil)
		r.SetPathValue("page", "42")

		got, err := PathVariable(r, "page", IntDecoder)
		if err != nil {
			t.Fatalf("PathVariable() error = %v", err)
		}

		if got != 42 {
			t.Fatalf("PathVariable() = %d, want 42", got)
		}
	})

	t.Run("uuid success", func(t *testing.T) {
		id := uuid.New()
		r := httptest.NewRequest("GET", "/attribute/"+id.String(), nil)
		r.SetPathValue(AttributeId, id.String())

		got, err := PathVariable(r, AttributeId, UuidDecoder)
		if err != nil {
			t.Fatalf("PathVariable() error = %v", err)
		}

		if got != id {
			t.Fatalf("PathVariable() = %v, want %v", got, id)
		}
	})

	t.Run("missing variable returns error", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/attribute", nil)

		_, err := PathVariable(r, AttributeId, UuidDecoder)
		if err == nil {
			t.Fatal("PathVariable() error = nil, want error")
		}
	})

	t.Run("bad int returns error", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/page/nope", nil)
		r.SetPathValue("page", "nope")

		_, err := PathVariable(r, "page", IntDecoder)
		if err == nil {
			t.Fatal("PathVariable() error = nil, want error")
		}
	})

	t.Run("bad uuid returns error", func(t *testing.T) {
		r := httptest.NewRequest("GET", "/attribute/nope", nil)
		r.SetPathValue(AttributeId, "nope")

		_, err := PathVariable(r, AttributeId, UuidDecoder)
		if err == nil {
			t.Fatal("PathVariable() error = nil, want error")
		}
	})
}
