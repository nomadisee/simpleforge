package filter

import (
	"simpleforge/locallib/localerr"
	"testing"
)

func TestNewPaginationRequiresExplicitPositiveLimitAndNonNegativeOffset(t *testing.T) {
	tests := []struct {
		name          string
		limit, offset int
		wantErr       bool
	}{
		{name: "accepts first page", limit: 100, offset: 0},
		{name: "accepts later page", limit: 100, offset: 200},
		{name: "rejects omitted limit", limit: 0, offset: 0, wantErr: true},
		{name: "rejects negative offset", limit: 100, offset: -1, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pagination, err := NewPagination(tt.limit, tt.offset)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewPagination() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				if !localerr.Is(err, localerr.KindValidation) {
					t.Fatalf("error kind = %v, want validation", err)
				}
				return
			}
			if pagination.Limit() != tt.limit || pagination.Offset() != tt.offset {
				t.Fatalf("pagination = (%d,%d), want (%d,%d)", pagination.Limit(), pagination.Offset(), tt.limit, tt.offset)
			}
		})
	}
}
