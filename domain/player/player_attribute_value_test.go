package player

import (
	"simpleforge/locallib/localerr"
	"testing"

	"simpleforge/domain/metric"

	"github.com/google/uuid"
)

func mustTestAttribute(t *testing.T) metric.Attribute {
	t.Helper()

	attribute, err := metric.NewAttribute(metric.AttributeDto{
		Name: "region",
		Options: []metric.AttributeOptionDto{
			{Name: "US", Ordering: 1, IsDefault: true},
			{Name: "UK", Ordering: 2},
		},
	})
	if err != nil {
		t.Fatalf("metric.NewAttribute() error = %v", err)
	}

	return attribute
}

func TestNewPlayerAttributeValue(t *testing.T) {
	attribute := mustTestAttribute(t)
	validOptionID := attribute.Options()[1].Id()
	unknownOptionID := metric.AttributeOptionId(uuid.New())

	tests := []struct {
		name     string
		optionID *metric.AttributeOptionId
		wantErr  bool
	}{
		{
			name:     "nil option uses default",
			optionID: nil,
		},
		{
			name:     "valid explicit option",
			optionID: &validOptionID,
		},
		{
			name:     "rejects option not contained by attribute",
			optionID: &unknownOptionID,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewPlayerAttributeValue(PlayerAttributeValueDto{
				Attributes: attribute,
				OptionId:   tt.optionID,
			})
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewPlayerAttributeValue() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && !localerr.Is(err, localerr.KindValidation) {
				t.Fatalf("NewAttribute() error kind = %v, want validation", err)
			}
		})
	}
}

func TestReconstitutePlayerAttributeValue(t *testing.T) {
	attribute := mustTestAttribute(t)
	optionID := attribute.Options()[0].Id()

	value := ReconstitutePlayerAttributeValue(PlayerAttributeValueDto{
		Attributes: attribute,
		OptionId:   &optionID,
	})

	if !value.attribute.Equals(&attribute) {
		t.Fatal("ReconstitutePlayerAttributeValue() did not preserve attribute")
	}

	if value.optionId == nil || *value.optionId != optionID {
		t.Fatal("ReconstitutePlayerAttributeValue() did not preserve option id")
	}
}
