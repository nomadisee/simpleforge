package metric

import (
	"simpleforge/locallib/localerr"
	"testing"

	"github.com/google/uuid"
)

func attrOptionDto(name string, ordering int) AttributeOptionDto {
	return AttributeOptionDto{Name: name, Ordering: ordering}
}

func mustAttribute(t *testing.T, name string, options ...AttributeOptionDto) Attribute {
	t.Helper()
	attribute, err := NewAttribute(AttributeDto{Name: name, Options: options})
	if err != nil {
		t.Fatalf("NewAttribute() error = %v", err)
	}
	return attribute
}

func TestNewAttributeEnforcesAggregateInvariants(t *testing.T) {
	tests := []struct {
		name    string
		dto     AttributeDto
		wantErr bool
	}{
		{name: "accepts named attribute with ordered options", dto: AttributeDto{Name: "class", Options: []AttributeOptionDto{attrOptionDto("mage", 1), attrOptionDto("rogue", 2)}}},
		{name: "rejects blank attribute name", dto: AttributeDto{Name: "   ", Options: []AttributeOptionDto{attrOptionDto("mage", 1)}}, wantErr: true},
		{name: "rejects no options", dto: AttributeDto{Name: "class"}, wantErr: true},
		{name: "rejects duplicate option names", dto: AttributeDto{Name: "class", Options: []AttributeOptionDto{attrOptionDto("mage", 1), attrOptionDto("mage", 2)}}, wantErr: true},
		{name: "rejects duplicate option ordering", dto: AttributeDto{Name: "class", Options: []AttributeOptionDto{attrOptionDto("mage", 1), attrOptionDto("rogue", 1)}}, wantErr: true},
		{name: "rejects blank option name", dto: AttributeDto{Name: "class", Options: []AttributeOptionDto{attrOptionDto(" ", 1)}}, wantErr: true},
		{name: "rejects non-positive option ordering", dto: AttributeDto{Name: "class", Options: []AttributeOptionDto{attrOptionDto("mage", 0)}}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attribute, err := NewAttribute(tt.dto)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewAttribute() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				if !localerr.Is(err, localerr.KindValidation) {
					t.Fatalf("NewAttribute() error kind = %v, want validation", err)
				}
				return
			}
			if attribute.Name().String() != tt.dto.Name {
				t.Fatalf("Name() = %q, want %q", attribute.Name().String(), tt.dto.Name)
			}
			if len(attribute.Options()) != len(tt.dto.Options) {
				t.Fatalf("Options() len = %d, want %d", len(attribute.Options()), len(tt.dto.Options))
			}
		})
	}
}

func TestAttributeOptionLookupAndDefensiveCopy(t *testing.T) {
	attribute := mustAttribute(t, "class", attrOptionDto("mage", 1), attrOptionDto("rogue", 2))
	option := attribute.Options()[0]

	byID, ok := attribute.GetOptionById(option.Id())
	if !ok || byID.Name() != option.Name() {
		t.Fatalf("GetOptionById() = (%v, %v), want option", byID, ok)
	}

	byName, ok := attribute.GetOptionByName(option.Name())
	if !ok || byName.Id() != option.Id() {
		t.Fatalf("GetOptionByName() = (%v, %v), want option", byName, ok)
	}

	if _, ok := attribute.GetOptionByName("missing"); ok {
		t.Fatalf("GetOptionByName() found missing option")
	}

	options := attribute.Options()
	options[0] = AttributeOption{}
	if attribute.Options()[0].Id().IsEmpty() {
		t.Fatalf("Options() allowed caller mutation of aggregate options")
	}
}

func TestAttributeDtoRoundTripPreservesPersistenceShape(t *testing.T) {
	id := uuid.New()
	optionID := uuid.New()
	dto := AttributeDto{Id: id, Name: "class", Options: []AttributeOptionDto{{Id: optionID, Name: "mage", Ordering: 1}}}

	attribute := ReconstituteAttribute(dto)
	got := attribute.Dto()

	if got.Id != id || got.Name != dto.Name || len(got.Options) != 1 || got.Options[0].Id != optionID || got.Options[0].Name != "mage" || got.Options[0].Ordering != 1 {
		t.Fatalf("round trip dto = %#v, want %#v", got, dto)
	}
}
