package metric

import (
	"testing"

	"github.com/google/uuid"
)

func TestNewAttribute(t *testing.T) {
	tests := []struct {
		name          string
		attributeId   AttributeId
		attributeName string
		attributes    []AttributeOptionDto
		wantErr       bool
	}{
		{
			name:          "valid_attribute",
			attributeId:   AttributeId(uuid.New()),
			attributeName: "valid ranks",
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
			name:          "invalid_empty_attribute",
			attributeId:   AttributeId(uuid.New()),
			attributeName: "empty attribute",
			attributes:    nil,
			wantErr:       true,
		},
		{
			name:          "invalid_duplicate_attributes_in_attribute",
			attributeId:   AttributeId(uuid.New()),
			attributeName: "invalid ranks",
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
					Name:    tt.attributeName,
					Options: tt.attributes,
				},
			)

			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
