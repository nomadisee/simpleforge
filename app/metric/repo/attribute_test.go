package repo

import (
	"context"
	"errors"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localtest"
	"testing"

	"github.com/google/uuid"
)

type attributeDbFake struct {
	attributes     []metric.AttributeDto
	options        map[uuid.UUID][]metric.AttributeOptionDto
	byName         metric.AttributeDto
	upserted       metric.AttributeDto
	deleted        uuid.UUID
	err            error
	missingOptions bool
	gotName        string
	calls          map[string]int
}

func (f *attributeDbFake) inc(k string) {
	if f.calls == nil {
		f.calls = map[string]int{}
	}
	f.calls[k]++
}
func (f *attributeDbFake) GetAttributes(ctx context.Context) ([]metric.AttributeDto, error) {
	f.inc("GetAttributes")
	return f.attributes, f.err
}
func (f *attributeDbFake) GetAttributeByName(ctx context.Context, name string) (metric.AttributeDto, error) {
	f.inc("GetAttributeByName")
	f.gotName = name
	return f.byName, f.err
}
func (f *attributeDbFake) GetAttributeOptionsByAttributeId(ctx context.Context, id uuid.UUID) ([]metric.AttributeOptionDto, error) {
	f.inc("GetAttributeOptionsByAttributeId")
	return f.options[id], f.err
}
func (f *attributeDbFake) GetAttributeOptions(ctx context.Context) (map[uuid.UUID][]metric.AttributeOptionDto, error) {
	f.inc("GetAttributeOptions")
	if f.missingOptions {
		return map[uuid.UUID][]metric.AttributeOptionDto{}, f.err
	}
	return f.options, f.err
}
func (f *attributeDbFake) UpsertAttributeWithOptions(ctx context.Context, a metric.AttributeDto) (metric.AttributeDto, error) {
	f.inc("UpsertAttributeWithOptions")
	if f.upserted.Name != "" {
		return f.upserted, f.err
	}
	return a, f.err
}
func (f *attributeDbFake) DeleteAttribute(ctx context.Context, name string) (uuid.UUID, error) {
	f.inc("DeleteAttribute")
	f.gotName = name
	return f.deleted, f.err
}
func TestAttributeRepoGetAttributeByNameHydratesOptions(t *testing.T) {
	id := uuid.New()
	db := &attributeDbFake{byName: metric.AttributeDto{Id: id, Name: "class"}, options: map[uuid.UUID][]metric.AttributeOptionDto{id: {{Name: "mage", Ordering: 1}}}}
	got, err := NewAttributeRepo(db).GetAttributeByName(localtest.TxContext(t), generic.Name("class"))
	if err != nil {
		t.Fatal(err)
	}
	if db.gotName != "class" || got.Name().String() != "class" || len(got.Options()) != 1 || got.Options()[0].Name().String() != "mage" {
		t.Fatalf("got=%+v", got.Dto())
	}
}
func TestAttributeRepoGetAttributesFailsWhenOptionsMissingForAttribute(t *testing.T) {
	id := uuid.New()
	db := &attributeDbFake{attributes: []metric.AttributeDto{{Id: id, Name: "class"}}, missingOptions: true}
	_, err := NewAttributeRepo(db).GetAttributes(localtest.TxContext(t))
	if err == nil {
		t.Fatal("want error")
	}
}
func TestAttributeRepoUpsertAttributeReturnsPersistedShape(t *testing.T) {
	attr, err := metric.NewAttribute(metric.AttributeDto{Name: "class", Options: []metric.AttributeOptionDto{{Name: "mage", Ordering: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	persisted := attr.Dto()
	persisted.Name = "class_v2"
	db := &attributeDbFake{upserted: persisted}
	got, err := NewAttributeRepo(db).UpsertAttribute(localtest.TxContext(t), attr)
	if err != nil {
		t.Fatal(err)
	}
	if db.calls["UpsertAttributeWithOptions"] != 1 || got.Name().String() != "class_v2" {
		t.Fatalf("got=%+v calls=%v", got.Dto(), db.calls)
	}
}
func TestAttributeRepoDeleteAttributeReturnsDeletedId(t *testing.T) {
	id := uuid.New()
	db := &attributeDbFake{deleted: id}
	got, err := NewAttributeRepo(db).DeleteAttribute(context.Background(), generic.Name("class"))
	if err != nil {
		t.Fatal(err)
	}
	if db.gotName != "class" || got.UUID() != id {
		t.Fatalf("got %s", got.UUID())
	}
}
func TestAttributeRepoPropagatesDbError(t *testing.T) {
	want := errors.New("db failed")
	db := &attributeDbFake{err: want}
	_, err := NewAttributeRepo(db).DeleteAttribute(context.Background(), generic.Name("class"))
	if !errors.Is(err, want) {
		t.Fatalf("got %v want %v", err, want)
	}
}
