package repo

import (
	"context"
	"simpleforge/domain/event"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localctx"
	"simpleforge/locallib/localerr"
	"simpleforge/locallib/locallog"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type statDb interface {
	GetStats(ctx context.Context) ([]metric.StatDto, error)
	GetStatByName(ctx context.Context, name string) (metric.StatDto, error)
	GetActiveStatByNameForUpdate(ctx context.Context, name string) (metric.StatDto, bool, error)
	InsertStat(ctx context.Context, dto metric.StatDto) (metric.StatDto, error)
	CountInvalidStatEvents(ctx context.Context, statId uuid.UUID, min float64, max float64) (int64, error)
	UpdateStatRange(ctx context.Context, id uuid.UUID, min float64, max float64) (metric.StatDto, error)
	ClampInvalidStatEvents(ctx context.Context, statId uuid.UUID, min float64, max float64) error
	RetireInvalidStatEvents(ctx context.Context, statId uuid.UUID, min float64, max float64) error
	DeleteStat(ctx context.Context, name string) (uuid.UUID, error)
}

type StatRepo struct {
	statDb statDb
}

func NewStatRepo(statDb statDb) StatRepo {
	return StatRepo{
		statDb: statDb,
	}
}

func (c StatRepo) GetStatByName(ctx context.Context, name generic.Name) (metric.Stat, error) {
	logger := locallog.AppLogger(ctx, domain, "get_stat_by_name")

	statDto, err := c.statDb.GetStatByName(ctx, name.String())
	if err != nil {
		if localerr.IsNoRows(err) || localerr.Is(err, localerr.KindNotFound) {
			logger.Warn("failed to get stat by name because stat was not found", "stat_name", name.String(), locallog.ErrorKey, err)
		} else {
			logger.Error("failed to get stat by name", "stat_name", name.String(), locallog.ErrorKey, err)
		}
		return metric.Stat{}, err
	}

	return metric.ReconstituteStat(statDto), nil
}

func (c StatRepo) GetStats(ctx context.Context) ([]metric.Stat, error) {
	logger := locallog.AppLogger(ctx, domain, "get_stats")

	statDtos, err := c.statDb.GetStats(ctx)
	if err != nil {
		logger.Error("failed to get stats", locallog.ErrorKey, err)
		return nil, err
	}

	return localslice.Map(statDtos, metric.ReconstituteStat), nil
}

func (r StatRepo) UpsertStat(
	ctx context.Context,
	stat metric.Stat,
	invalidEventBehavior event.InvalidEventBehavior,
) (metric.Stat, error) {
	var statDto metric.StatDto

	logger := locallog.AppLogger(ctx, domain, "upsert_stat")

	err := localctx.WithinTx(ctx, func(ctx context.Context) error {
		dto := stat.Dto()

		existing, found, err := r.statDb.GetActiveStatByNameForUpdate(ctx, dto.Name)
		if err != nil {
			logger.Error("failed to upsert stat", locallog.ErrorKey, err)
			return err
		}

		if !found {
			inserted, err := r.statDb.InsertStat(ctx, dto)
			if err != nil {
				logger.Error("failed to upsert stat", locallog.ErrorKey, err)
				return err
			}

			statDto = inserted
			return nil
		}

		switch invalidEventBehavior {
		case "", event.InvalidEventBehaviorReject:
			invalidCount, err := r.statDb.CountInvalidStatEvents(ctx, existing.Id, dto.MinValue, dto.MaxValue)
			if err != nil {
				logger.Error("failed to upsert stat", locallog.ErrorKey, err)
				return err
			}

			if invalidCount > 0 {
				err = localerr.Conflictf(
					"%d existing stat events would fall outside the new range",
					"consider new range or, if you wish to keep the existing events, use the clamp or retire invalid_event_behavior",
					invalidCount,
				)
				logger.Warn("upsert stat rejected because existing stat events would become invalid", "invalid_event_count", invalidCount, locallog.ErrorKey, err)
				return err
			}

			updated, err := r.statDb.UpdateStatRange(ctx, existing.Id, dto.MinValue, dto.MaxValue)
			if err != nil {
				logger.Error("failed to upsert stat", locallog.ErrorKey, err)
				return err
			}

			statDto = updated
			return nil

		case event.InvalidEventBehaviorClamp:
			// For clamp, update stat first.
			// Otherwise disjoint range changes like 0-100 -> 100-200
			// would fail the player_stat_event validation trigger.
			updated, err := r.statDb.UpdateStatRange(ctx, existing.Id, dto.MinValue, dto.MaxValue)
			if err != nil {
				logger.Error("failed to upsert stat", locallog.ErrorKey, err)
				return err
			}

			if err := r.statDb.ClampInvalidStatEvents(ctx, existing.Id, dto.MinValue, dto.MaxValue); err != nil {
				logger.Error("failed to upsert stat", locallog.ErrorKey, err)
				return err
			}

			statDto = updated
			return nil

		case event.InvalidEventBehaviorRetire:
			// For retire, update events first.
			// Otherwise the trigger sees invalid event values under the new range.
			if err := r.statDb.RetireInvalidStatEvents(ctx, existing.Id, dto.MinValue, dto.MaxValue); err != nil {
				logger.Error("failed to upsert stat", locallog.ErrorKey, err)
				return err
			}

			updated, err := r.statDb.UpdateStatRange(ctx, existing.Id, dto.MinValue, dto.MaxValue)
			if err != nil {
				logger.Error("failed to upsert stat", locallog.ErrorKey, err)
				return err
			}

			statDto = updated
			return nil

		default:
			err = localerr.Validation("invalid invalid_event_behavior", "use expected reject, clamp, or retire")
			logger.Warn("invalid invalid_event_behavior", locallog.ErrorKey, err)
			return err
		}
	})
	if err != nil {
		return metric.Stat{}, err
	}

	return metric.ReconstituteStat(statDto), nil
}

func (r StatRepo) DeleteStat(ctx context.Context, name generic.Name) (metric.StatId, error) {
	logger := locallog.AppLogger(ctx, domain, "delete_stat")

	id, err := r.statDb.DeleteStat(ctx, name.String())
	if err != nil {
		if localerr.IsNoRows(err) || localerr.Is(err, localerr.KindNotFound) {
			logger.Warn("failed to delete stat because stat was not found", "stat_name", name.String(), locallog.ErrorKey, err)
		} else {
			logger.Error("failed to delete stat", "stat_name", name.String(), locallog.ErrorKey, err)
		}
		return metric.StatId{}, err
	}

	return metric.StatId(id), nil
}
