package query

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"simpleforge/domain/metric"
	"simpleforge/domain/player"
	"testing"
)

type getAttributeValuesRepoFake struct {
	got   player.PlayerId
	ret   []player.AttributeValue
	err   error
	calls int
}

func (f *getAttributeValuesRepoFake) GetAttributeValues(ctx context.Context, p player.PlayerId) ([]player.AttributeValue, error) {
	f.calls++
	f.got = p
	return f.ret, f.err
}
func TestGetAttributeValuesQueryExecuteMapsValues(t *testing.T) {
	attr, err := metric.NewAttribute(metric.AttributeDto{Name: "class", Options: []metric.AttributeOptionDto{{Name: "mage", Ordering: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	opt, _ := attr.GetOptionByName("mage")
	id := uuid.New()
	av, err := player.NewAttributeValue(player.NewAttributeValueDto{PlayerId: id, Attribute: attr, Option: opt})
	if err != nil {
		t.Fatal(err)
	}
	repo := &getAttributeValuesRepoFake{ret: []player.AttributeValue{av}}
	out, err := NewGetAttributeValuesQuery(repo).Execute(context.Background(), GetAttributeValuesInput{PlayerId: id})
	if err != nil {
		t.Fatal(err)
	}
	if repo.calls != 1 || repo.got.UUID() != id {
		t.Fatalf("repo args wrong")
	}
	if len(out.AttributeValues) != 1 || out.AttributeValues[0].AttributeName != "class" || out.AttributeValues[0].AttributeOptionName != "mage" {
		t.Fatalf("out=%+v", out)
	}
}
func TestGetAttributeValuesQueryExecutePropagatesError(t *testing.T) {
	want := errors.New("failed")
	repo := &getAttributeValuesRepoFake{err: want}
	_, err := NewGetAttributeValuesQuery(repo).Execute(context.Background(), GetAttributeValuesInput{PlayerId: uuid.New()})
	if !errors.Is(err, want) {
		t.Fatalf("got %v want %v", err, want)
	}
}
