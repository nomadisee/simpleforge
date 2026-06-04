package cmd

import (
	"context"
	"errors"
	"testing"

	player_domain "simpleforge/domain/player"
)

type fakeCreatePlayerRepo struct {
	created []player_domain.Player
	err     error
}

func (r *fakeCreatePlayerRepo) CreatePlayer(_ context.Context, player player_domain.Player) (player_domain.Player, error) {
	r.created = append(r.created, player)
	if r.err != nil {
		return player_domain.Player{}, r.err
	}
	return player, nil
}

func TestCreatePlayerCmdExecute(t *testing.T) {
	tests := []struct {
		name    string
		input   CreatePlayerInput
		repoErr error
		wantErr bool
	}{
		{name: "valid input calls repo and returns created player", input: CreatePlayerInput{Name: "gandalf"}},
		{name: "repo error is propagated", input: CreatePlayerInput{Name: "gandalf"}, repoErr: errors.New("insert failed"), wantErr: true},
		{name: "invalid input does not call repo", input: CreatePlayerInput{Name: ""}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeCreatePlayerRepo{err: tt.repoErr}
			command := NewCreatePlayerCmd(repo)

			output, err := command.Execute(context.Background(), tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Execute() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.repoErr != nil && !errors.Is(err, tt.repoErr) {
				t.Fatalf("Execute() error = %v, want %v", err, tt.repoErr)
			}

			if tt.input.Name == "" {
				if len(repo.created) != 0 {
					t.Fatalf("repo create count = %d, want 0", len(repo.created))
				}
				return
			}

			if len(repo.created) != 1 {
				t.Fatalf("repo create count = %d, want 1", len(repo.created))
			}

			if tt.wantErr {
				return
			}

			if output.Id != repo.created[0].Id().UUID() || output.Name != tt.input.Name {
				t.Fatalf("output = %+v, want id/name from created player", output)
			}
		})
	}
}
