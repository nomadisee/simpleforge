package player

import (
	"simpleforge/domain/metric"
	"simpleforge/locallib/localerr"
	"testing"

	"github.com/google/uuid"
)

func mustAttr(t *testing.T, name string, options ...metric.AttributeOptionDto) metric.Attribute {
	t.Helper()
	attr, err := metric.NewAttribute(metric.AttributeDto{Name: name, Options: options})
	if err != nil {
		t.Fatalf("NewAttribute() error = %v", err)
	}
	return attr
}

func TestNewAttributeValueRequiresOptionOwnedByAttribute(t *testing.T) {
	class := mustAttr(t, "class", metric.AttributeOptionDto{Name: "mage", Ordering: 1})
	region := mustAttr(t, "region", metric.AttributeOptionDto{Name: "na", Ordering: 1})
	playerID := uuid.New()

	value, err := NewAttributeValue(NewAttributeValueDto{PlayerId: playerID, Attribute: class, Option: class.Options()[0]})
	if err != nil {
		t.Fatalf("NewAttributeValue() error = %v", err)
	}
	attribute := value.Attribute()
	if value.PlayerId().UUID() != playerID || attribute.Dto().Name != "class" || value.Option().Name().String() != "mage" {
		t.Fatalf("attribute value = %#v", value.Dto())
	}

	_, err = NewAttributeValue(NewAttributeValueDto{PlayerId: playerID, Attribute: class, Option: region.Options()[0]})
	if !localerr.Is(err, localerr.KindValidation) {
		t.Fatalf("NewAttributeValue() error = %v, want validation", err)
	}
}

func TestAttributeValueDtoRoundTripPreservesPersistenceShape(t *testing.T) {
	attributeID := uuid.New()
	optionID := uuid.New()
	dto := AttributeValueDto{
		PlayerId:  uuid.New(),
		Attribute: metric.AttributeDto{Id: attributeID, Name: "class", Options: []metric.AttributeOptionDto{{Id: optionID, Name: "mage", Ordering: 1}}},
		Option:    metric.AttributeOptionDto{Id: optionID, Name: "mage", Ordering: 1},
	}
	value := ReconstituteAttributeValue(dto)
	got := value.Dto()
	if got.PlayerId != dto.PlayerId || got.Attribute.Id != attributeID || got.Option.Id != optionID || got.Option.Name != "mage" {
		t.Fatalf("round trip dto = %#v, want %#v", got, dto)
	}
}
