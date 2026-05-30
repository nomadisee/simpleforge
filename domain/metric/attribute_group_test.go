package metric

import (
	"simpleforge/domain/generic"
	"testing"

	"github.com/google/uuid"
)

func TestNewGroup(t *testing.T) {
	tests := []struct {
		name           string
		groupId        GroupId
		groupName      generic.Name
		attributeNames []generic.Name
		wantErr        bool
	}{
		{
			name:           "valid_group",
			groupId:        GroupId(uuid.New()),
			groupName:      generic.Name("valid ranks"),
			attributeNames: []generic.Name{"gold", "silver", "bronze"},
			wantErr:        false,
		},
		{
			name:           "invalid_empty_group",
			groupId:        GroupId(uuid.New()),
			groupName:      generic.Name("empty group"),
			attributeNames: []generic.Name{},
			wantErr:        true,
		},
		{
			name:           "invalid_duplicate_attributes_in_group",
			groupId:        GroupId(uuid.New()),
			groupName:      generic.Name("invalid ranks"),
			attributeNames: []generic.Name{"gold", "silver", "bronze", "gold"},
			wantErr:        true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewGroup(tt.groupName, tt.attributeNames)

			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
