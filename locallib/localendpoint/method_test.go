package localendpoint

import "testing"

func TestMethodValidateAcceptsSupportedMethods(t *testing.T) {
	for _, method := range []Method{POST, GET, PUT, DELETE} {
		t.Run(method.String(), func(t *testing.T) {
			if err := method.Validate(); err != nil {
				t.Fatalf("Validate() error = %v", err)
			}
		})
	}
}

func TestMethodValidateRejectsEmptyAndUnsupportedMethods(t *testing.T) {
	for _, method := range []Method{"", "PATCH"} {
		t.Run(method.String(), func(t *testing.T) {
			if err := method.Validate(); err == nil {
				t.Fatalf("Validate() error = nil, want error")
			}
		})
	}
}

func TestMethodStringReturnsHTTPVerb(t *testing.T) {
	if got := Method("POST").String(); got != "POST" {
		t.Fatalf("String() = %q, want POST", got)
	}
}
