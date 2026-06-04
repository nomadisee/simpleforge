package query

import (
	"context"
	"errors"
	"testing"

	"simpleforge/domain/generic"
	"simpleforge/domain/player"

	"github.com/google/uuid"
)

type fakeStatValueRepo struct {
	gotPlayerId player.PlayerId
	gotStatName generic.Name
	statValue   player.StatValueDto
	err         error
}

func (r *fakeStatValueRepo) GetStatValue(_ context.Context, playerId player.PlayerId, statName generic.Name) (player.StatValueDto, error) {
	r.gotPlayerId = playerId
	r.gotStatName = statName
	if r.err != nil {
		return player.StatValueDto{}, r.err
	}
	return r.statValue, nil
}

type fakeStatValuesRepo struct {
	gotPlayerId player.PlayerId
	statValues  []player.StatValueDto
	err         error
}

func (r *fakeStatValuesRepo) GetStatValues(_ context.Context, playerId player.PlayerId) ([]player.StatValueDto, error) {
	r.gotPlayerId = playerId
	if r.err != nil {
		return nil, r.err
	}
	return r.statValues, nil
}

func TestGetStatValueQueryExecute(t *testing.T) {
	playerId := uuid.New()
	statValue := player.StatValueDto{PlayerId: playerId, Name: "damage", Value: 42}

	tests := []struct {
		name    string
		input   GetStatValueInput
		repoErr error
		wantErr bool
	}{
		{name: "valid input returns stat value", input: GetStatValueInput{PlayerId: playerId, StatName: "damage"}},
		{name: "repo error propagates", input: GetStatValueInput{PlayerId: playerId, StatName: "damage"}, repoErr: errors.New("lookup failed"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeStatValueRepo{statValue: statValue, err: tt.repoErr}
			q := NewGetStatValueQuery(repo)

			output, err := q.Execute(context.Background(), tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Execute() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.repoErr != nil && !errors.Is(err, tt.repoErr) {
				t.Fatalf("Execute() error = %v, want %v", err, tt.repoErr)
			}

			if repo.gotPlayerId.UUID() != playerId || repo.gotStatName != "damage" {
				t.Fatalf("repo args = (%v, %q), want (%v, damage)", repo.gotPlayerId.UUID(), repo.gotStatName, playerId)
			}

			if tt.wantErr {
				return
			}

			if output.PlayerId != playerId || output.StatName != "damage" || output.Value != 42 {
				t.Fatalf("output = %+v, want stat value", output)
			}
		})
	}
}

func TestGetStatValuesQueryExecute(t *testing.T) {
	playerId := uuid.New()
	values := []player.StatValueDto{
		{PlayerId: playerId, Name: "damage", Value: 42},
		{PlayerId: playerId, Name: "kills", Value: 7},
	}

	tests := []struct {
		name    string
		values  []player.StatValueDto
		repoErr error
		wantErr bool
	}{
		{name: "returns empty list"},
		{name: "returns multiple values", values: values},
		{name: "repo error propagates", repoErr: errors.New("list failed"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeStatValuesRepo{statValues: tt.values, err: tt.repoErr}
			q := NewGetStatValuesQuery(repo)

			output, err := q.Execute(context.Background(), GetStatValuesInput{PlayerId: playerId})
			if (err != nil) != tt.wantErr {
				t.Fatalf("Execute() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.repoErr != nil && !errors.Is(err, tt.repoErr) {
				t.Fatalf("Execute() error = %v, want %v", err, tt.repoErr)
			}

			if repo.gotPlayerId.UUID() != playerId {
				t.Fatalf("repo player id = %v, want %v", repo.gotPlayerId.UUID(), playerId)
			}

			if tt.wantErr {
				return
			}

			if output.PlayerId != playerId || len(output.Values) != len(tt.values) {
				t.Fatalf("output = %+v, want player id and %d values", output, len(tt.values))
			}

			for i, value := range tt.values {
				if output.Values[i].Name != value.Name || output.Values[i].Value != value.Value {
					t.Fatalf("output.Values[%d] = %+v, want %+v", i, output.Values[i], value)
				}
			}
		})
	}
}
