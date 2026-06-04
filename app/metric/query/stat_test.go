package query

import (
	"context"
	"errors"
	"testing"

	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
)

type fakeStatByNameRepo struct {
	gotName generic.Name
	stat    metric.Stat
	err     error
}

func (r *fakeStatByNameRepo) GetStatByName(_ context.Context, name generic.Name) (metric.Stat, error) {
	r.gotName = name
	if r.err != nil {
		return metric.Stat{}, r.err
	}
	return r.stat, nil
}

func mustQueryStat(t *testing.T, name string) metric.Stat {
	t.Helper()

	min := 0.0
	max := 100.0
	stat, err := metric.NewStat(metric.NewStatDto{Name: name, MinValue: &min, MaxValue: &max})
	if err != nil {
		t.Fatalf("metric.NewStat() error = %v", err)
	}

	return stat
}

func TestGetStatByNameQueryExecute(t *testing.T) {
	tests := []struct {
		name    string
		input   GetStatByNameInput
		repoErr error
		wantErr bool
	}{
		{name: "valid name returns stat output", input: GetStatByNameInput{Name: "damage"}},
		{name: "repo error propagates", input: GetStatByNameInput{Name: "damage"}, repoErr: errors.New("lookup failed"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stat := mustQueryStat(t, "damage")
			repo := &fakeStatByNameRepo{stat: stat, err: tt.repoErr}
			q := NewGetStatByNameQuery(repo)

			output, err := q.Execute(context.Background(), tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Execute() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.repoErr != nil && !errors.Is(err, tt.repoErr) {
				t.Fatalf("Execute() error = %v, want %v", err, tt.repoErr)
			}

			if repo.gotName != generic.Name(tt.input.Name) {
				t.Fatalf("repo name = %q, want %q", repo.gotName, tt.input.Name)
			}

			if tt.wantErr {
				return
			}

			if output.Id != stat.Id().UUID() || output.Name != "damage" || output.Min != 0 || output.Max != 100 {
				t.Fatalf("output = %+v, want id/name/range from stat", output)
			}
		})
	}
}
