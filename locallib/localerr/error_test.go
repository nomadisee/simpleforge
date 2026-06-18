package localerr

import (
	"errors"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestNormalizePreservesLocalError(t *testing.T) {
	err := NotFound("attribute not found", "")

	got := Normalize(err)

	if got.Kind != KindNotFound {
		t.Fatalf("Kind = %v, want %v", got.Kind, KindNotFound)
	}

	if got.Message != "attribute not found" {
		t.Fatalf("Message = %q, want attribute not found", got.Message)
	}
}

func TestNormalizeNoRows(t *testing.T) {
	got := Normalize(pgx.ErrNoRows)

	if got.Kind != KindNotFound {
		t.Fatalf("Kind = %v, want %v", got.Kind, KindNotFound)
	}

	if got.Message != "resource not found" {
		t.Fatalf("Message = %q, want resource not found", got.Message)
	}
}

func TestNormalizeUnknownError(t *testing.T) {
	err := errors.New("boom")

	got := Normalize(err)

	if got.Kind != KindInternal {
		t.Fatalf("Kind = %v, want %v", got.Kind, KindInternal)
	}

	if got.Message != "something went wrong" {
		t.Fatalf("Message = %q, want something went wrong", got.Message)
	}

	if !errors.Is(got, err) {
		t.Fatalf("Normalize() did not wrap original error")
	}
}

func TestKindStatus(t *testing.T) {
	tests := []struct {
		name string
		kind Kind
		want int
	}{
		{"bad request", KindBadRequest, http.StatusBadRequest},
		{"validation", KindValidation, http.StatusBadRequest},
		{"not found", KindNotFound, http.StatusNotFound},
		{"conflict", KindConflict, http.StatusConflict},
		{"method not allowed", KindMethodNotAllowed, http.StatusMethodNotAllowed},
		{"internal", KindInternal, http.StatusInternalServerError},
		{"unknown", Kind("unknown"), http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.kind.Status(); got != tt.want {
				t.Fatalf("Status() = %d, want %d", got, tt.want)
			}
		})
	}
}
