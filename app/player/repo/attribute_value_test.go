package repo

import (
	"context"
	"errors"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/domain/player"
	"testing"

	"github.com/google/uuid"
)

type attributeValueDbFake struct {
	gotPlayer        uuid.UUID
	gotAttribute     uuid.UUID
	gotName          string
	dto              player.AttributeValueDto
	dtos             []player.AttributeValueDto
	deletedPlayer    uuid.UUID
	deletedAttribute string
	err              error
	upserted         player.AttributeValueDto
	calls            map[string]int
}

func (f *attributeValueDbFake) inc(k string) {
	if f.calls == nil {
		f.calls = map[string]int{}
	}
	f.calls[k]++
}
func (f *attributeValueDbFake) GetAttributeValue(ctx context.Context, p uuid.UUID, a uuid.UUID) (player.AttributeValueDto, error) {
	f.inc("GetAttributeValue")
	f.gotPlayer = p
	f.gotAttribute = a
	return f.dto, f.err
}
func (f *attributeValueDbFake) GetAttributeValues(ctx context.Context, p uuid.UUID) ([]player.AttributeValueDto, error) {
	f.inc("GetAttributeValues")
	f.gotPlayer = p
	return f.dtos, f.err
}
func (f *attributeValueDbFake) UpsertAttributeValue(ctx context.Context, v player.AttributeValueDto) error {
	f.inc("UpsertAttributeValue")
	f.upserted = v
	return f.err
}
func (f *attributeValueDbFake) DeleteAttributeValue(ctx context.Context, p uuid.UUID, name string) (uuid.UUID, string, error) {
	f.inc("DeleteAttributeValue")
	f.gotPlayer = p
	f.gotName = name
	return f.deletedPlayer, f.deletedAttribute, f.err
}
func attrValueDto(t *testing.T, playerId uuid.UUID) player.AttributeValueDto {
	t.Helper()
	attr, err := metric.NewAttribute(metric.AttributeDto{Name: "class", Options: []metric.AttributeOptionDto{{Name: "mage", Ordering: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	opt := attr.Options()[0]
	return player.AttributeValueDto{PlayerId: playerId, Attribute: attr.Dto(), Option: opt.Dto()}
}
func TestAttributeValueRepoGetAttributeValueReconstitutesDomainValue(t *testing.T) {
	id := uuid.New()
	dto := attrValueDto(t, id)
	db := &attributeValueDbFake{dto: dto}
	got, err := NewAttributeValueRepo(db).GetAttributeValue(context.Background(), player.PlayerId(id), metric.AttributeId(dto.Attribute.Id))
	if err != nil {
		t.Fatal(err)
	}
	if db.gotPlayer != id || db.gotAttribute != dto.Attribute.Id {
		t.Fatalf("db args wrong")
	}

	attribute := got.Attribute()
	if got.PlayerId().UUID() != id || attribute.Name().String() != "class" || got.Option().Name().String() != "mage" {
		t.Fatalf("got=%+v", got.Dto())
	}
}
func TestAttributeValueRepoGetAttributeValuesReconstitutesAllValues(t *testing.T) {
	id := uuid.New()
	db := &attributeValueDbFake{dtos: []player.AttributeValueDto{attrValueDto(t, id)}}
	got, err := NewAttributeValueRepo(db).GetAttributeValues(context.Background(), player.PlayerId(id))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Option().Name().String() != "mage" {
		t.Fatalf("got=%+v", got)
	}
}
func TestAttributeValueRepoUpsertAttributeValuePersistsDtoAndReturnsSameValue(t *testing.T) {
	id := uuid.New()
	dto := attrValueDto(t, id)
	value := player.ReconstituteAttributeValue(dto)
	db := &attributeValueDbFake{}
	got, err := NewAttributeValueRepo(db).UpsertAttributeValue(context.Background(), value)
	if err != nil {
		t.Fatal(err)
	}
	if db.calls["UpsertAttributeValue"] != 1 || db.upserted.PlayerId != id {
		t.Fatalf("db got=%+v", db.upserted)
	}
	if got.PlayerId() != value.PlayerId() {
		t.Fatalf("got=%+v", got.Dto())
	}
}
func TestAttributeValueRepoDeleteAttributeValueReturnsDeletedIdentity(t *testing.T) {
	id := uuid.New()
	db := &attributeValueDbFake{deletedPlayer: id, deletedAttribute: "class"}
	gotPlayer, gotAttr, err := NewAttributeValueRepo(db).DeleteAttributeValue(context.Background(), player.PlayerId(id), generic.Name("class"))
	if err != nil {
		t.Fatal(err)
	}
	if db.gotName != "class" || gotPlayer.UUID() != id || gotAttr.String() != "class" {
		t.Fatalf("got player=%s attr=%s", gotPlayer.UUID(), gotAttr)
	}
}
func TestAttributeValueRepoPropagatesDbError(t *testing.T) {
	want := errors.New("db failed")
	db := &attributeValueDbFake{err: want}
	_, err := NewAttributeValueRepo(db).GetAttributeValues(context.Background(), player.PlayerId(uuid.New()))
	if !errors.Is(err, want) {
		t.Fatalf("got %v want %v", err, want)
	}
}
