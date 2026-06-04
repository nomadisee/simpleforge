package ranking

import (
	"simpleforge/locallib/localerr"
	"testing"
)

func TestNewOrder(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    Order
		wantErr bool
	}{
		{name: "accepts highest wins", value: "highest_wins", want: HighestWins},
		{name: "accepts lowest wins", value: "lowest_wins", want: LowestWins},
		{name: "rejects unsupported order", value: "ASC", wantErr: true},
		{name: "rejects empty order", value: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewOrder(tt.value)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewOrder() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr && !localerr.Is(err, localerr.KindValidation) {
				t.Fatalf("NewOrder() error kind = %v, want validation", err)
			}

			if got != tt.want {
				t.Fatalf("NewOrder() = %q, want %q", got, tt.want)
			}
		})
	}
}
