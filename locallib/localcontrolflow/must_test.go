package localcontrolflow

import (
	"errors"
	"testing"
)

func TestMustReturnsValueWhenFunctionSucceeds(t *testing.T) {
	got := Must(func(prefix string, value int) (string, error) {
		return prefix + "-ok", nil
	}, "job", 10, func(err error) error { return err })

	if got != "job-ok" {
		t.Fatalf("Must() = %q, want %q", got, "job-ok")
	}
}

func TestMustPanicsWithProvidedErrorWhenFunctionFails(t *testing.T) {
	root := errors.New("root")
	wrapped := errors.New("wrapped")

	defer func() {
		recovered := recover()
		if recovered == nil {
			t.Fatalf("Must did not panic")
		}
		if recovered != wrapped {
			t.Fatalf("panic = %v, want provided error %v", recovered, wrapped)
		}
	}()

	_ = Must(func(string, int) (string, error) {
		return "", root
	}, "job", 10, func(err error) error {
		if !errors.Is(err, root) {
			t.Fatalf("errorProvider received %v, want root", err)
		}
		return wrapped
	})
}
