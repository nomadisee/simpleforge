package cmd

import (
	"context"
	"errors"
	"testing"

	"simpleforge/domain/metric"
)

type fakeStatInsertRepo struct {
	inserted []metric.Stat
	err      error
}

func (r *fakeStatInsertRepo) InsertStat(_ context.Context, stat metric.Stat) (metric.Stat, error) {
	r.inserted = append(r.inserted, stat)
	if r.err != nil {
		return metric.Stat{}, r.err
	}
	return stat, nil
}

func TestCreateStatCmdExecute(t *testing.T) {
	min := 0.0
	max := 100.0

	tests := []struct {
		name    string
		input   CreateStatInput
		repoErr error
		wantErr bool
	}{
		{
			name: "valid input calls repo and returns created stat",
			input: CreateStatInput{
				Name: "damage",
				Min:  &min,
				Max:  &max,
			},
		},
		{
			name: "repo error is propagated",
			input: CreateStatInput{
				Name: "damage",
				Min:  &min,
				Max:  &max,
			},
			repoErr: errors.New("insert failed"),
			wantErr: true,
		},
		{
			name: "invalid input does not call repo",
			input: CreateStatInput{
				Name: "",
				Min:  &min,
				Max:  &max,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeStatInsertRepo{err: tt.repoErr}
			command := NewCreateStatCmd(repo)

			output, err := command.Execute(context.Background(), tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Execute() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.repoErr != nil && !errors.Is(err, tt.repoErr) {
				t.Fatalf("Execute() error = %v, want %v", err, tt.repoErr)
			}

			if tt.input.Name == "" {
				if len(repo.inserted) != 0 {
					t.Fatalf("repo insert count = %d, want 0", len(repo.inserted))
				}
				return
			}

			if len(repo.inserted) != 1 {
				t.Fatalf("repo insert count = %d, want 1", len(repo.inserted))
			}

			if tt.wantErr {
				return
			}

			if output.Id != repo.inserted[0].Id().UUID() {
				t.Fatalf("output.Id = %v, want inserted id %v", output.Id, repo.inserted[0].Id().UUID())
			}

			if output.Name != tt.input.Name || output.Min != min || output.Max != max {
				t.Fatalf("output = %+v, want name/min/max from input", output)
			}
		})
	}
}
