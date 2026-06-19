package localendpoint

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"
)

func TestDecoderSupportsStringIntAndUUID(t *testing.T) {
	str, err := Decoder[string]()("Ada")
	if err != nil || str != "Ada" {
		t.Fatalf("string decoder = (%q,%v), want Ada nil", str, err)
	}

	integer, err := Decoder[int]()("42")
	if err != nil || integer != 42 {
		t.Fatalf("int decoder = (%d,%v), want 42 nil", integer, err)
	}

	id := uuid.New()
	parsed, err := Decoder[uuid.UUID]()(id.String())
	if err != nil || parsed != id {
		t.Fatalf("uuid decoder = (%v,%v), want %v nil", parsed, err, id)
	}
}

func TestDecoderRejectsInvalidValues(t *testing.T) {
	if _, err := Decoder[int]()("not-int"); err == nil {
		t.Fatalf("int decoder error = nil, want error")
	}
	if _, err := Decoder[uuid.UUID]()("not-uuid"); err == nil {
		t.Fatalf("uuid decoder error = nil, want error")
	}
}

func TestDecoderPanicsForUnsupportedType(t *testing.T) {
	assertBadRequestPanic(t, func() {
		_, _ = Decoder[bool]()("true")
	})
}

func TestNewRequestExposesBodyAndParams(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "/players?name=Ada", nil)
	if err != nil {
		t.Fatalf("NewRequest error = %v", err)
	}
	body := struct{ Name string }{Name: "Ada"}

	got := NewRequest(req, body, map[string]struct{}{"name": {}})
	if got.Body.Name != "Ada" {
		t.Fatalf("Body.Name = %q, want Ada", got.Body.Name)
	}
	if got.Params().HTTP != req {
		t.Fatalf("Params HTTP request was not preserved")
	}
}

func TestMustQueryParamReturnsAllowedPresentParam(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "/players?page=2", nil)
	if err != nil {
		t.Fatalf("NewRequest error = %v", err)
	}
	request := NewRequest(req, struct{}{}, map[string]struct{}{"page": {}})

	got := MustQueryParam[int](request.Params(), "page")
	if got != 2 {
		t.Fatalf("MustQueryParam() = %d, want 2", got)
	}
}

func TestOptionalQueryParamReturnsNilWhenAllowedParamAbsent(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "/players", nil)
	if err != nil {
		t.Fatalf("NewRequest error = %v", err)
	}
	request := NewRequest(req, struct{}{}, map[string]struct{}{"page": {}})

	got := OptionalQueryParam[int](request.Params(), "page")
	if got != nil {
		t.Fatalf("OptionalQueryParam() = %v, want nil", *got)
	}
}

func TestQueryParamPanicsWhenParamWasNotDeclared(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "/players?page=2", nil)
	if err != nil {
		t.Fatalf("NewRequest error = %v", err)
	}
	request := NewRequest(req, struct{}{}, map[string]struct{}{"name": {}})

	assertBadRequestPanic(t, func() {
		_ = OptionalQueryParam[int](request.Params(), "page")
	})
}

func TestMustQueryParamPanicsWhenAllowedParamIsMissing(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "/players", nil)
	if err != nil {
		t.Fatalf("NewRequest error = %v", err)
	}
	request := NewRequest(req, struct{}{}, map[string]struct{}{"page": {}})

	assertBadRequestPanic(t, func() {
		_ = MustQueryParam[int](request.Params(), "page")
	})
}

func TestMustPathVariableReturnsPathValue(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "/tenant/simpleforge", nil)
	if err != nil {
		t.Fatalf("NewRequest error = %v", err)
	}
	req.SetPathValue("tenant", "simpleforge")
	request := NewRequest(req, struct{}{}, nil)

	got := MustPathVariable[string](request.Params(), "tenant")
	if got != "simpleforge" {
		t.Fatalf("MustPathVariable() = %q, want simpleforge", got)
	}
}

func TestMustPathVariablePanicsWhenMissingOrInvalid(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "/players", nil)
	if err != nil {
		t.Fatalf("NewRequest error = %v", err)
	}
	request := NewRequest(req, struct{}{}, nil)

	assertBadRequestPanic(t, func() {
		_ = MustPathVariable[string](request.Params(), "player")
	})

	req.SetPathValue("page", "not-int")
	request = NewRequest(req, struct{}{}, nil)
	assertBadRequestPanic(t, func() {
		_ = MustPathVariable[int](request.Params(), "page")
	})
}

func assertBadRequestPanic(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		recovered := recover()
		if recovered == nil {
			t.Fatalf("function did not panic")
		}
		if fmt.Sprint(recovered) == "" {
			t.Fatalf("panic had empty message")
		}
	}()
	fn()
}
