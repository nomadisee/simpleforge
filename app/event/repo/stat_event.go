package repo

import (
	"context"
	"simpleforge/domain/event"
	"simpleforge/domain/metric"
	"simpleforge/locallib/lerr"
	"simpleforge/locallib/llog"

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
	logger := llog.AppLogger(ctx, domain, "insert_stat_event")

	err := r.statEventDb.InsertStatEvent(ctx, statEvent.Dto())
	if lerr.IsUniqueViolation(err) {
		logger.Warn("insert stat event rejected by unique constraint", llog.ErrorKey, err)
		return event.StatEvent{}, lerr.Conflict("event id has already been used", "try again later")
	}
	if err != nil {
		logger.Error("failed to insert stat event", llog.ErrorKey, err)
		return event.StatEvent{}, err
	}

	return statEvent, nil
}

func (r StatEventRepo) DeleteStatEvent(ctx context.Context, id event.StatEventId) (event.StatEventId, error) {
	logger := llog.AppLogger(ctx, domain, "delete_stat_event")

	deletedId, err := r.statEventDb.DeleteStatEvent(ctx, id.UUID())
	if err != nil {
		if lerr.IsNoRows(err) || lerr.Is(err, lerr.KindNotFound) {
			logger.Warn("failed to delete stat event because stat event was not found", "stat_event_id", id.UUID(), llog.ErrorKey, err)
		} else {
			logger.Error("failed to delete stat event", "stat_event_id", id.UUID(), llog.ErrorKey, err)
		}
		return event.StatEventId{}, err
	}

	return event.StatEventId(deletedId), nil
}

func (r StatEventRepo) GetStatEventsByPlayer(ctx context.Context, playerId uuid.UUID, statName *string, limit int, offset int) ([]event.StatEventSearchDto, error) {
	logger := llog.AppLogger(ctx, domain, "get_stat_events_by_player")

	statEvents, err := r.statEventDb.GetStatEventsByPlayer(ctx, playerId, statName, limit, offset)
	if err != nil {
		if lerr.IsNotFound(err) {
			logger.Warn("failed to get stat events by player because player was not found", "player_id", playerId, llog.ErrorKey, err)
			return nil, lerr.NotFoundf("player not found", "ensure player %q is correct", playerId)
		}
		logger.Error("failed to get stat events by player", llog.ErrorKey, err)
		return nil, err
	}

	return statEvents, nil
}
