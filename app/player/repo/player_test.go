package repo

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"simpleforge/domain/player"
	"testing"
)

type playerDbFake struct {
	dto     player.PlayerDto
	deleted uuid.UUID
	err     error
	got     player.PlayerDto
	gotId   uuid.UUID
	calls   map[string]int
}

func (f *playerDbFake) inc(k string) {
	if f.calls == nil {
		f.calls = map[string]int{}
	}
	f.calls[k]++
}
func (f *playerDbFake) GetPlayerById(ctx context.Context, id uuid.UUID) (player.PlayerDto, error) {
	f.inc("GetPlayerById")
	f.gotId = id
	return f.dto, f.err
}
func (f *playerDbFake) InsertPlayer(ctx context.Context, dto player.PlayerDto) error {
	f.inc("InsertPlayer")
	f.got = dto
	return f.err
}
func (f *playerDbFake) UpdatePlayer(ctx context.Context, dto player.PlayerDto) error {
	f.inc("UpdatePlayer")
	f.got = dto
	return f.err
}
func (f *playerDbFake) DeletePlayer(ctx context.Context, id uuid.UUID) (uuid.UUID, error) {
	f.inc("DeletePlayer")
	f.gotId = id
	return f.deleted, f.err
}
func TestPlayerRepoGetPlayerByIdReconstitutesPlayer(t *testing.T) {
	id := uuid.New()
	db := &playerDbFake{dto: player.PlayerDto{Id: id, Name: "Ada"}}
	got, err := NewPlayerRepo(db).GetPlayerById(context.Background(), player.PlayerId(id))
	if err != nil {
		t.Fatal(err)
	}
	if db.gotId != id || got.Id().UUID() != id || got.Name().String() != "Ada" {
		t.Fatalf("got=%+v", got.Dto())
	}
}
func TestPlayerRepoCreatePlayerPersistsDtoAndReturnsSamePlayer(t *testing.T) {
	p := player.ReconstitutePlayer(player.PlayerDto{Id: uuid.New(), Name: "Ada"})
	db := &playerDbFake{}
	got, err := NewPlayerRepo(db).CreatePlayer(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	if db.calls["InsertPlayer"] != 1 || db.got.Id != p.Id().UUID() {
		t.Fatalf("db got=%+v", db.got)
	}
	if got.Id() != p.Id() {
		t.Fatalf("got=%+v", got.Dto())
	}
}
func TestPlayerRepoUpdatePlayerPersistsDtoAndReturnsSamePlayer(t *testing.T) {
	p := player.ReconstitutePlayer(player.PlayerDto{Id: uuid.New(), Name: "Grace"})
	db := &playerDbFake{}
	got, err := NewPlayerRepo(db).UpdatePlayer(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	if db.calls["UpdatePlayer"] != 1 || db.got.Name != "Grace" {
		t.Fatalf("db got=%+v", db.got)
	}
	if got.Name() != p.Name() {
		t.Fatalf("got=%+v", got.Dto())
	}
}
func TestPlayerRepoDeletePlayerReturnsDeletedId(t *testing.T) {
	id := uuid.New()
	db := &playerDbFake{deleted: id}
	got, err := NewPlayerRepo(db).DeletePlayer(context.Background(), player.PlayerId(id))
	if err != nil {
		t.Fatal(err)
	}
	if db.gotId != id || got.UUID() != id {
		t.Fatalf("got=%s", got.UUID())
	}
}
func TestPlayerRepoPropagatesDbError(t *testing.T) {
	want := errors.New("db failed")
	db := &playerDbFake{err: want}
	_, err := NewPlayerRepo(db).GetPlayerById(context.Background(), player.PlayerId(uuid.New()))
	if !errors.Is(err, want) {
		t.Fatalf("got %v want %v", err, want)
	}
}
