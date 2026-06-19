package localerr

import (
	"errors"
	"testing"
)

func TestHelperConstructorsSetExpectedKindsAndMessages(t *testing.T) {
	tests := []struct {
		name string
		err  Error
		kind Kind
		msg  string
	}{
		{"method not allowed", MethodNotAllowed("wrong method", "try POST"), KindMethodNotAllowed, "wrong method"},
		{"bad request", BadRequest("bad input", "fix it"), KindBadRequest, "bad input"},
		{"not found", NotFound("missing", "create it"), KindNotFound, "missing"},
		{"conflict", Conflict("duplicate", "rename it"), KindConflict, "duplicate"},
		{"validation", Validation("invalid", "fix it"), KindValidation, "invalid"},
		{"unauthorized", Unauthorized("no", "login"), KindUnauthorized, "no"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Kind != tt.kind {
				t.Fatalf("Kind = %v, want %v", tt.err.Kind, tt.kind)
			}
			if tt.err.Message != tt.msg {
				t.Fatalf("Message = %q, want %q", tt.err.Message, tt.msg)
			}
		})
	}
}

func TestFormattedHelpersFormatMessages(t *testing.T) {
	if got := NotFoundf("missing %s", "", "player").Message; got != "missing player" {
		t.Fatalf("NotFoundf message = %q", got)
	}
	if got := Conflictf("duplicate %s", "", "stat").Message; got != "duplicate stat" {
		t.Fatalf("Conflictf message = %q", got)
	}
	if got := Validationf("invalid %s", "", "name").Message; got != "invalid name" {
		t.Fatalf("Validationf message = %q", got)
	}
}

func TestInternalWrapsRootErrorWithSafeMessage(t *testing.T) {
	root := errors.New("database exploded")
	got := Internal(root)

	if got.Kind != KindInternal {
		t.Fatalf("Kind = %v, want internal", got.Kind)
	}
	if got.Message != "something went wrong" {
		t.Fatalf("Message = %q, want safe default", got.Message)
	}
	if !errors.Is(got, root) {
		t.Fatalf("Internal() did not wrap root error")
	}
}

func TestIsMatchesWrappedLocalErrorKind(t *testing.T) {
	root := errors.New("root")
	err := Wrap(KindConflict, "duplicate", "", root)

	if !Is(err, KindConflict) {
		t.Fatalf("Is(conflict) = false, want true")
	}
	if Is(err, KindNotFound) {
		t.Fatalf("Is(not_found) = true, want false")
	}
}
