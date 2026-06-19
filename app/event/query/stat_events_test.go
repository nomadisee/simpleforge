package query

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"simpleforge/domain/event"
	"testing"
	"time"
)

type statEventsRepoFake struct {
	gotPlayer           uuid.UUID
	gotName             *string
	gotLimit, gotOffset int
	rows                []event.StatEventSearchDto
	err                 error
}

func (f *statEventsRepoFake) GetStatEventsByPlayer(ctx context.Context, p uuid.UUID, name *string, limit, offset int) ([]event.StatEventSearchDto, error) {
	f.gotPlayer = p
	f.gotName = name
	f.gotLimit = limit
	f.gotOffset = offset
	return f.rows, f.err
}

func TestStatEventsQueryExecutePassesFilterAndMapsEvents(t *testing.T) {
	playerId := uuid.New()
	eventId := uuid.New()
	statName := "kills"
	createdAt := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	repo := &statEventsRepoFake{rows: []event.StatEventSearchDto{{Id: eventId, StatName: "kills", Value: 3, CreatedAt: createdAt}}}
	out, err := NewStatEventsQuery(repo).Execute(context.Background(), GetStatEventsInput{PlayerId: playerId, StatName: &statName, Limit: 25, Offset: 50})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if repo.gotPlayer != playerId || repo.gotName == nil || *repo.gotName != statName || repo.gotLimit != 25 || repo.gotOffset != 50 {
		t.Fatalf("repo args not preserved")
	}
	if out.PlayerId != playerId || len(out.StatEvents) != 1 {
		t.Fatalf("output = %+v", out)
	}
	got := out.StatEvents[0]
	if got.Id != eventId || got.StatName != "kills" || got.Value != 3 || !got.CreatedAt.Equal(createdAt) {
		t.Fatalf("event output = %+v", got)
	}
}
func TestStatEventsQueryExecutePropagatesRepoError(t *testing.T) {
	wantErr := errors.New("repo failed")
	repo := &statEventsRepoFake{err: wantErr}
	_, err := NewStatEventsQuery(repo).Execute(context.Background(), GetStatEventsInput{PlayerId: uuid.New()})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want %v", err, wantErr)
	}
}
