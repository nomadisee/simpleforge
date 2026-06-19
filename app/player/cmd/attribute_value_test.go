package cmd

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

type upsertAttributeValueAttributeRepoFake struct {
	attribute metric.Attribute
	err       error
	got       generic.Name
	calls     int
}

func (f *upsertAttributeValueAttributeRepoFake) GetAttributeByName(ctx context.Context, name generic.Name) (metric.Attribute, error) {
	f.calls++
	f.got = name
	return f.attribute, f.err
}

type upsertAttributeValueRepoFake struct {
	got   player.AttributeValue
	err   error
	calls int
}

func (f *upsertAttributeValueRepoFake) UpsertAttributeValue(ctx context.Context, v player.AttributeValue) (player.AttributeValue, error) {
	f.calls++
	f.got = v
	return v, f.err
}
func testAttribute(t *testing.T) metric.Attribute {
	t.Helper()
	a, err := metric.NewAttribute(metric.AttributeDto{Name: "class", Options: []metric.AttributeOptionDto{{Name: "mage", Ordering: 1}, {Name: "rogue", Ordering: 2}}})
	if err != nil {
		t.Fatal(err)
	}
	return a
}
func TestUpsertAttributeValueCmdExecuteUsesSelectedOption(t *testing.T) {
	attr := testAttribute(t)
	attrRepo := &upsertAttributeValueAttributeRepoFake{attribute: attr}
	valueRepo := &upsertAttributeValueRepoFake{}
	playerId := uuid.New()
	out, err := NewUpsertAttributeValueCmd(attrRepo, valueRepo).Execute(localtest.TxContext(t), UpsertAttributeValueInput{PlayerId: playerId, AttributeName: "class", OptionName: "mage"})
	if err != nil {
		t.Fatal(err)
	}
	if attrRepo.calls != 1 || attrRepo.got.String() != "class" {
		t.Fatalf("attribute lookup wrong")
	}
	if valueRepo.calls != 1 || valueRepo.got.PlayerId().UUID() != playerId || valueRepo.got.Option().Name().String() != "mage" {
		t.Fatalf("value upsert wrong")
	}
	if out.PlayerId != playerId || out.AttributeName != "class" || out.OptionName != "mage" {
		t.Fatalf("out=%+v", out)
	}
}
func TestUpsertAttributeValueCmdExecuteRejectsOptionNotOnAttribute(t *testing.T) {
	attr := testAttribute(t)
	valueRepo := &upsertAttributeValueRepoFake{}
	_, err := NewUpsertAttributeValueCmd(&upsertAttributeValueAttributeRepoFake{attribute: attr}, valueRepo).Execute(localtest.TxContext(t), UpsertAttributeValueInput{PlayerId: uuid.New(), AttributeName: "class", OptionName: "warrior"})
	if err == nil {
		t.Fatal("want error")
	}
	if valueRepo.calls != 0 {
		t.Fatalf("value repo calls=%d", valueRepo.calls)
	}
}
func TestUpsertAttributeValueCmdExecutePropagatesAttributeLookupError(t *testing.T) {
	want := errors.New("lookup failed")
	valueRepo := &upsertAttributeValueRepoFake{}
	_, err := NewUpsertAttributeValueCmd(&upsertAttributeValueAttributeRepoFake{err: want}, valueRepo).Execute(localtest.TxContext(t), UpsertAttributeValueInput{PlayerId: uuid.New(), AttributeName: "class", OptionName: "mage"})
	if !errors.Is(err, want) {
		t.Fatalf("got %v want %v", err, want)
	}
	if valueRepo.calls != 0 {
		t.Fatalf("value repo calls=%d", valueRepo.calls)
	}
}
