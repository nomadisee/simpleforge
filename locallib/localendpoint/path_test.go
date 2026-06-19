package localendpoint

import "testing"

func TestPathValidateRequiresNonEmptyPath(t *testing.T) {
	if err := Path("").Validate(); err == nil {
		t.Fatalf("Validate() error = nil, want error")
	}
	if err := Path("/tenant/{tenant}/player").Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
}

func TestPathStringReturnsRawPath(t *testing.T) {
	path := Path("/tenant/{tenant}")
	if got := path.String(); got != string(path) {
		t.Fatalf("String() = %q, want %q", got, string(path))
	}
}
