package repo

import (
	"context"
	"simpleforge/domain/event"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localerr"
	"simpleforge/locallib/locallog"

	"github.com/google/uuid"
)

type statDb interface {
	GetStats(ctx context.Context) ([]metric.StatDto, error)
	GetStatByName(ctx context.Context, name string) (metric.StatDto, error)
}

type StatEventDb interface {
	InsertStatEvent(ctx context.Context, statEvent event.StatEventDto) error
	DeleteStatEvent(ctx context.Context, id uuid.UUID) (uuid.UUID, error)
	GetStatEventsByPlayer(ctx context.Context, playerId uuid.UUID, statName *string, limit int, offset int) ([]event.StatEventSearchDto, error)
}

type StatEventRepo struct {
	statDb      statDb
	statEventDb StatEventDb
}

func NewStatEventRepo(statDb statDb, statEventDb StatEventDb) StatEventRepo {
	return StatEventRepo{
		statDb:      statDb,
		statEventDb: statEventDb,
	}
}

func (r StatEventRepo) InsertStatEvent(ctx context.Context, statEvent event.StatEvent) (event.StatEvent, error) {
	logger := locallog.AppLogger(ctx, domain, "insert_stat_event")

	err := r.statEventDb.InsertStatEvent(ctx, statEvent.Dto())
	if localerr.IsUniqueViolation(err) {
		logger.Warn("insert stat event rejected by unique constraint", locallog.ErrorKey, err)
		return event.StatEvent{}, localerr.Conflict("event id has already been used", "try again later")
	}
	if err != nil {
		logger.Error("failed to insert stat event", locallog.ErrorKey, err)
		return event.StatEvent{}, err
	}

	return statEvent, nil
}

func (r StatEventRepo) DeleteStatEvent(ctx context.Context, id event.StatEventId) (event.StatEventId, error) {
	logger := locallog.AppLogger(ctx, domain, "delete_stat_event")

	deletedId, err := r.statEventDb.DeleteStatEvent(ctx, id.UUID())
	if err != nil {
		if localerr.IsNoRows(err) || localerr.Is(err, localerr.KindNotFound) {
			logger.Warn("failed to delete stat event because stat event was not found", "stat_event_id", id.UUID(), locallog.ErrorKey, err)
		} else {
			logger.Error("failed to delete stat event", "stat_event_id", id.UUID(), locallog.ErrorKey, err)
		}
		return event.StatEventId{}, err
	}

	return event.StatEventId(deletedId), nil
}

func (r StatEventRepo) GetStatEventsByPlayer(ctx context.Context, playerId uuid.UUID, statName *string, limit int, offset int) ([]event.StatEventSearchDto, error) {
	logger := locallog.AppLogger(ctx, domain, "get_stat_events_by_player")

	statEvents, err := r.statEventDb.GetStatEventsByPlayer(ctx, playerId, statName, limit, offset)
	if err != nil {
		logger.Error("failed to get stat events by player", locallog.ErrorKey, err)
		return nil, err
	}

	return statEvents, nil
}
