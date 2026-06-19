package repo

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"simpleforge/domain/generic"
	"simpleforge/domain/player"
	"testing"
)

type statValueDbFake struct {
	gotPlayer uuid.UUID
	gotName   string
	one       player.StatValueDto
	many      []player.StatValueDto
	err       error
}

func (f *statValueDbFake) GetStatValue(ctx context.Context, p uuid.UUID, name string) (player.StatValueDto, error) {
	f.gotPlayer = p
	f.gotName = name
	return f.one, f.err
}
func (f *statValueDbFake) GetStatValues(ctx context.Context, p uuid.UUID) ([]player.StatValueDto, error) {
	f.gotPlayer = p
	return f.many, f.err
}
func TestStatValueRepoGetStatValueConvertsDomainInputs(t *testing.T) {
	id := uuid.New()
	db := &statValueDbFake{one: player.StatValueDto{PlayerId: id, Name: "kills", Value: 5}}
	got, err := NewStatValueRepo(db).GetStatValue(context.Background(), player.PlayerId(id), generic.Name("kills"))
	if err != nil {
		t.Fatal(err)
	}
	if db.gotPlayer != id || db.gotName != "kills" {
		t.Fatalf("db args wrong")
	}
	if got.Name != "kills" || got.Value != 5 {
		t.Fatalf("got=%+v", got)
	}
}
func TestStatValueRepoGetStatValuesConvertsPlayerId(t *testing.T) {
	id := uuid.New()
	db := &statValueDbFake{many: []player.StatValueDto{{PlayerId: id, Name: "kills", Value: 5}}}
	got, err := NewStatValueRepo(db).GetStatValues(context.Background(), player.PlayerId(id))
	if err != nil {
		t.Fatal(err)
	}
	if db.gotPlayer != id || len(got) != 1 {
		t.Fatalf("got=%+v", got)
	}
}
func TestStatValueRepoPropagatesDbError(t *testing.T) {
	want := errors.New("db failed")
	db := &statValueDbFake{err: want}
	_, err := NewStatValueRepo(db).GetStatValues(context.Background(), player.PlayerId(uuid.New()))
	if !errors.Is(err, want) {
		t.Fatalf("got %v want %v", err, want)
	}
}
