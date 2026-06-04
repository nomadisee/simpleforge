package filter

import (
	"simpleforge/locallib/localerr"
	"testing"
)

func TestNewSortOrder(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    SortOrder
		wantErr bool
	}{
		{name: "accepts asc", value: "ASC", want: Asc},
		{name: "accepts desc", value: "DESC", want: Desc},
		{name: "rejects lowercase asc", value: "asc", want: SortOrder("asc"), wantErr: true},
		{name: "rejects unsupported sort order", value: "highest_wins", want: SortOrder("highest_wins"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewSortOrder(tt.value)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewSortOrder() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr && !localerr.Is(err, localerr.KindValidation) {
				t.Fatalf("NewSortOrder() error kind = %v, want validation", err)
			}

			if got != tt.want {
				t.Fatalf("NewSortOrder() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSortOrderDirection(t *testing.T) {
	tests := []struct {
		name       string
		sortOrder  SortOrder
		wantIsAsc  bool
		wantIsDesc bool
	}{
		{name: "asc", sortOrder: Asc, wantIsAsc: true, wantIsDesc: false},
		{name: "desc", sortOrder: Desc, wantIsAsc: false, wantIsDesc: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.sortOrder.IsAsc(); got != tt.wantIsAsc {
				t.Fatalf("IsAsc() = %v, want %v", got, tt.wantIsAsc)
			}

			if got := tt.sortOrder.IsDesc(); got != tt.wantIsDesc {
				t.Fatalf("IsDesc() = %v, want %v", got, tt.wantIsDesc)
			}
		})
	}
}
