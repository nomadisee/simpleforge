package query

import (
	"context"
	"errors"
	"testing"

	"simpleforge/domain/metric"
)

type fakeStatsRepo struct {
	stats []metric.Stat
	err   error
}

func (r *fakeStatsRepo) GetStats(_ context.Context) ([]metric.Stat, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.stats, nil
}

func TestStatsQueryExecute(t *testing.T) {
	tests := []struct {
		name    string
		stats   []metric.Stat
		repoErr error
		wantErr bool
	}{
		{name: "returns empty list"},
		{name: "returns multiple stats", stats: []metric.Stat{mustQueryStat(t, "damage"), mustQueryStat(t, "kills")}},
		{name: "repo error propagates", repoErr: errors.New("list failed"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeStatsRepo{stats: tt.stats, err: tt.repoErr}
			q := NewStatsQuery(repo)

			output, err := q.Execute(context.Background())
			if (err != nil) != tt.wantErr {
				t.Fatalf("Execute() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.repoErr != nil && !errors.Is(err, tt.repoErr) {
				t.Fatalf("Execute() error = %v, want %v", err, tt.repoErr)
			}

			if tt.wantErr {
				return
			}

			if len(output.Stats) != len(tt.stats) {
				t.Fatalf("len(output.Stats) = %d, want %d", len(output.Stats), len(tt.stats))
			}

			for i, stat := range tt.stats {
				if output.Stats[i].Id != stat.Id().UUID() || output.Stats[i].Name != stat.Name().String() {
					t.Fatalf("output.Stats[%d] = %+v, want stat %+v", i, output.Stats[i], stat.Dto())
				}
			}
		})
	}
}
