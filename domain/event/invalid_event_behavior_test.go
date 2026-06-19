package event

import (
	"simpleforge/locallib/localerr"
	"testing"
)

func TestNewInvalidEventBehaviorDefaultsAndValidatesPolicy(t *testing.T) {
	tests := []struct {
		name, value string
		want        InvalidEventBehavior
		wantErr     bool
	}{
		{name: "defaults blank to reject", value: "", want: InvalidEventBehaviorReject},
		{name: "defaults whitespace to reject", value: "   ", want: InvalidEventBehaviorReject},
		{name: "accepts reject", value: "reject", want: InvalidEventBehaviorReject},
		{name: "accepts clamp", value: "clamp", want: InvalidEventBehaviorClamp},
		{name: "accepts retire", value: "retire", want: InvalidEventBehaviorRetire},
		{name: "rejects unknown", value: "ignore", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewInvalidEventBehavior(tt.value)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewInvalidEventBehavior() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				if !localerr.Is(err, localerr.KindValidation) {
					t.Fatalf("error kind = %v, want validation", err)
				}
				return
			}
			if got != tt.want || got.String() != string(tt.want) {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
