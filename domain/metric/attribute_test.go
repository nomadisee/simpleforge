package metric

import (
	"testing"

	"github.com/google/uuid"
)

func TestNewAttributeGroup(t *testing.T) {
	tests := []struct {
		name               string
		attributeGroupId   AttributeId
		attributeGroupName string
		attributes         []AttributeOptionDto
		wantErr            bool
	}{
		{
			name:               "valid_attribute_group",
			attributeGroupId:   AttributeId(uuid.New()),
			attributeGroupName: "valid ranks",
			attributes: []AttributeOptionDto{
				{
					Name: "gold",
				},
				{
					Name: "silver",
				},
				{
					Name: "bronze",
				},
			},
			wantErr: false,
		},
		{
			name:               "invalid_empty_attribute_group",
			attributeGroupId:   AttributeId(uuid.New()),
			attributeGroupName: "empty attribute group",
			attributes:         nil,
			wantErr:            true,
		},
		{
			name:               "invalid_duplicate_attributes_in_attribute_group",
			attributeGroupId:   AttributeId(uuid.New()),
			attributeGroupName: "invalid ranks",
			attributes: []AttributeOptionDto{
				{
					Name: "gold",
				},
				{
					Name: "silver",
				},
				{
					Name: "silver",
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewAttribute(
				AttributeDto{
					Name:    tt.attributeGroupName,
					Options: tt.attributes,
				},
			)

			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
