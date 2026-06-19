package query

import (
	"context"
	"simpleforge/domain/event"
	"simpleforge/locallib/locallog"
	"simpleforge/locallib/localslice"
	"time"

	"github.com/google/uuid"
)

type StatEventsRepo interface {
	GetStatEventsByPlayer(ctx context.Context, playerId uuid.UUID, statName *string, limit int, offset int) ([]event.StatEventSearchDto, error)
}

type GetStatEventsInput struct {
	PlayerId uuid.UUID
	StatName *string
	Limit    int
	Offset   int
}

type GetStatEventOutput struct {
	Id        uuid.UUID
	StatName  string
	Value     float64
	CreatedAt time.Time
}

type GetStatEventsOutput struct {
	PlayerId   uuid.UUID
	StatEvents []GetStatEventOutput
}

type StatEventsQuery struct {
	statEventsRepo StatEventsRepo
}

func NewStatEventsQuery(statsRepo StatEventsRepo) StatEventsQuery {
	return StatEventsQuery{
		statEventsRepo: statsRepo,
	}
}

func (q StatEventsQuery) Execute(ctx context.Context, input GetStatEventsInput) (GetStatEventsOutput, error) {
	logger := locallog.AppLogger(ctx, domain, "stat_events")
	logger.Info("stat events started")
	logger.Debug("input", locallog.StructKey, input)

	stats, err := q.statEventsRepo.GetStatEventsByPlayer(ctx, input.PlayerId, input.StatName, input.Limit, input.Offset)
	if err != nil {
		return GetStatEventsOutput{}, err
	}

	output := GetStatEventsOutput{
		PlayerId:   input.PlayerId,
		StatEvents: localslice.Map(stats, q.statToGetStatEventsByNameOutput),
	}

	logger.Info(
		"stat events completed",
		"player_id", output.PlayerId,
		"stat_name", input.StatName,
		"limit", input.Limit,
		"offset", input.Offset,
		"result_count", len(output.StatEvents),
		locallog.DurationMsKey, locallog.RequestDurationMs(ctx),
	)
	logger.Debug("output", locallog.StructKey, output)

	return output, nil
}

func (q StatEventsQuery) statToGetStatEventsByNameOutput(stat event.StatEventSearchDto) GetStatEventOutput {
	return GetStatEventOutput{
		Id:        stat.Id,
		StatName:  stat.StatName,
		Value:     stat.Value,
		CreatedAt: stat.CreatedAt,
	}
}
