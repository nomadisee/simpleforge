package query

import (
	"context"
	"errors"
	"testing"

	"simpleforge/domain/player"

	"github.com/google/uuid"
)

type fakePlayerByIdRepo struct {
	gotId  player.PlayerId
	player player.Player
	err    error
}

func (r *fakePlayerByIdRepo) GetPlayerById(_ context.Context, playerId player.PlayerId) (player.Player, error) {
	r.gotId = playerId
	if r.err != nil {
		return player.Player{}, r.err
	}
	return r.player, nil
}

func mustQueryPlayer(t *testing.T) player.Player {
	t.Helper()

	p, err := player.NewPlayer(player.PlayerDto{Name: "gandalf"})
	if err != nil {
		t.Fatalf("player.NewPlayer() error = %v", err)
	}

	return p
}

func TestGetPlayerByIdQueryExecute(t *testing.T) {
	inputId := uuid.New()

	tests := []struct {
		name    string
		input   GetPlayerByIdInput
		repoErr error
		wantErr bool
	}{
		{name: "valid id returns player output", input: GetPlayerByIdInput{Id: inputId}},
		{name: "repo error propagates", input: GetPlayerByIdInput{Id: inputId}, repoErr: errors.New("lookup failed"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := mustQueryPlayer(t)
			repo := &fakePlayerByIdRepo{player: p, err: tt.repoErr}
			q := NewGetPlayerByIdQuery(repo)

			output, err := q.Execute(context.Background(), tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Execute() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.repoErr != nil && !errors.Is(err, tt.repoErr) {
				t.Fatalf("Execute() error = %v, want %v", err, tt.repoErr)
			}

			if repo.gotId.UUID() != tt.input.Id {
				t.Fatalf("repo id = %v, want %v", repo.gotId.UUID(), tt.input.Id)
			}

			if tt.wantErr {
				return
			}

			if output.Id != p.Id().UUID() || output.Name != p.Name().String() {
				t.Fatalf("output = %+v, want id/name from player", output)
			}
		})
	}
}
