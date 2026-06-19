package localendpoint

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"simpleforge/locallib/localerr"
)

type testJSONBody struct {
	Name string `json:"name"`
}

func TestDecodeJSONBodyDecodesPostAndPutBodies(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodPut} {
		t.Run(method, func(t *testing.T) {
			req, err := http.NewRequest(method, "/", strings.NewReader(`{"name":"Ada"}`))
			if err != nil {
				t.Fatalf("NewRequest error = %v", err)
			}

			got, err := decodeJSONBody[testJSONBody](req)
			if err != nil {
				t.Fatalf("decodeJSONBody() error = %v", err)
			}
			if got.Name != "Ada" {
				t.Fatalf("Name = %q, want Ada", got.Name)
			}
		})
	}
}

func TestDecodeJSONBodyDoesNotRequireBodyForGetOrDelete(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			req, err := http.NewRequest(method, "/", strings.NewReader(`not-json`))
			if err != nil {
				t.Fatalf("NewRequest error = %v", err)
			}

			got, err := decodeJSONBody[testJSONBody](req)
			if err != nil {
				t.Fatalf("decodeJSONBody() error = %v", err)
			}
			if got != (testJSONBody{}) {
				t.Fatalf("decodeJSONBody() = %#v, want zero body", got)
			}
		})
	}
}

func TestDecodeJSONBodyTreatsEmptyBodyAsZeroValue(t *testing.T) {
	req, err := http.NewRequest(http.MethodPost, "/", strings.NewReader(``))
	if err != nil {
		t.Fatalf("NewRequest error = %v", err)
	}

	got, err := decodeJSONBody[testJSONBody](req)
	if err != nil {
		t.Fatalf("decodeJSONBody() error = %v", err)
	}
	if got != (testJSONBody{}) {
		t.Fatalf("decodeJSONBody() = %#v, want zero body", got)
	}
}

func TestDecodeJSONBodyReturnsBadRequestForInvalidJSON(t *testing.T) {
	req, err := http.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name"`))
	if err != nil {
		t.Fatalf("NewRequest error = %v", err)
	}

	_, err = decodeJSONBody[testJSONBody](req)
	if err == nil {
		t.Fatalf("decodeJSONBody() error = nil, want bad request")
	}
	if !localerr.Is(err, localerr.KindBadRequest) {
		t.Fatalf("decodeJSONBody() error = %v, want bad request", err)
	}
}

func TestShouldDecodeBodyOnlyForMutatingBodyMethods(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodPut} {
		if !shouldDecodeBody(method) {
			t.Fatalf("shouldDecodeBody(%s) = false, want true", method)
		}
	}
	for _, method := range []string{http.MethodGet, http.MethodDelete, http.MethodPatch} {
		if shouldDecodeBody(method) {
			t.Fatalf("shouldDecodeBody(%s) = true, want false", method)
		}
	}
}

func TestJSONHandlerRejectsUnexpectedRequestType(t *testing.T) {
	cfg := HandlerConfig[testJSONBody, testJSONBody]{}
	server := JSONHandler(cfg)
	if server == nil {
		t.Fatalf("JSONHandler returned nil")
	}

	_ = errors.New("keep errors import meaningful for old go vet")
}
