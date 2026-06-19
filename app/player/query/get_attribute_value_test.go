package query

import (
	"context"
	"errors"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/domain/player"
	"simpleforge/locallib/localtest"
	"testing"

	"github.com/google/uuid"
)

type getAttributeValueAttributeRepoFake struct {
	attr  metric.Attribute
	err   error
	got   generic.Name
	calls int
}

func (f *getAttributeValueAttributeRepoFake) GetAttributeByName(ctx context.Context, name generic.Name) (metric.Attribute, error) {
	f.calls++
	f.got = name
	return f.attr, f.err
}

type getAttributeValueRepoFake struct {
	value        player.AttributeValue
	err          error
	gotPlayer    player.PlayerId
	gotAttribute metric.AttributeId
	calls        int
}

func (f *getAttributeValueRepoFake) GetAttributeValue(ctx context.Context, p player.PlayerId, a metric.AttributeId) (player.AttributeValue, error) {
	f.calls++
	f.gotPlayer = p
	f.gotAttribute = a
	return f.value, f.err
}
func testQueryAttribute(t *testing.T) metric.Attribute {
	t.Helper()
	a, err := metric.NewAttribute(metric.AttributeDto{Name: "class", Options: []metric.AttributeOptionDto{{Name: "mage", Ordering: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	return a
}
func TestGetAttributeValueQueryExecuteMapsValueThroughOwningAttribute(t *testing.T) {
	attr := testQueryAttribute(t)
	opt, _ := attr.GetOptionByName("mage")
	playerId := uuid.New()
	av, err := player.NewAttributeValue(player.NewAttributeValueDto{PlayerId: playerId, Attribute: attr, Option: opt})
	if err != nil {
		t.Fatal(err)
	}
	attrRepo := &getAttributeValueAttributeRepoFake{attr: attr}
	valueRepo := &getAttributeValueRepoFake{value: av}
	out, err := NewGetAttributeValueQuery(attrRepo, valueRepo).Execute(localtest.TxContext(t), GetAttributeValueInput{PlayerId: playerId, AttributeName: "class"})
	if err != nil {
		t.Fatal(err)
	}
	if attrRepo.calls != 1 || valueRepo.calls != 1 || valueRepo.gotAttribute != attr.Id() {
		t.Fatalf("repo calls/args wrong")
	}
	if out.PlayerId != playerId || out.AttributeName != "class" || out.AttributeOptionName != "mage" {
		t.Fatalf("out=%+v", out)
	}
}
func TestGetAttributeValueQueryExecutePropagatesLookupError(t *testing.T) {
	want := errors.New("missing attribute")
	valueRepo := &getAttributeValueRepoFake{}
	_, err := NewGetAttributeValueQuery(&getAttributeValueAttributeRepoFake{err: want}, valueRepo).Execute(localtest.TxContext(t), GetAttributeValueInput{PlayerId: uuid.New(), AttributeName: "class"})
	if !errors.Is(err, want) {
		t.Fatalf("got %v want %v", err, want)
	}
	if valueRepo.calls != 0 {
		t.Fatalf("value repo calls=%d", valueRepo.calls)
	}
}
