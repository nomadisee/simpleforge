package localerr

import "testing"

func TestKindMessageUsesExplicitMessageBeforeDefault(t *testing.T) {
	if got := KindInternal.Message("custom"); got != "custom" {
		t.Fatalf("Message() = %q, want custom", got)
	}
	if got := KindInternal.Message(""); got != "something went wrong" {
		t.Fatalf("Message(empty) = %q, want default", got)
	}
	if got := Kind("unknown").Message(""); got != "something went wrong" {
		t.Fatalf("Message(unknown) = %q, want generic fallback", got)
	}
}

func TestKindSuggestionUsesExplicitSuggestion(t *testing.T) {
	if got := KindBadRequest.Suggestion("inspect it"); got != "inspect it" {
		t.Fatalf("Suggestion() = %q, want explicit suggestion", got)
	}
}
