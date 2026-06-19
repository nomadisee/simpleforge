package cmd

import (
	"context"
	"simpleforge/domain/event"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localctx"
	"simpleforge/locallib/locallog"

	"github.com/google/uuid"
)

type StatRepo interface {
	GetStatByName(ctx context.Context, name generic.Name) (metric.Stat, error)
}

type StatEventRepo interface {
	InsertStatEvent(ctx context.Context, statEvent event.StatEvent) (event.StatEvent, error)
}

type CreateStatEventInput struct {
	PlayerId uuid.UUID
	StatName string
	Value    float64
}

type CreateStatEventOutput struct {
	Id       uuid.UUID
	PlayerId uuid.UUID
	StatName string
	Value    float64
}

type CreateStatEventCmd struct {
	statRepo      StatRepo
	statEventRepo StatEventRepo
}

func NewCreateStatEventCmd(statRepo StatRepo, statEventRepo StatEventRepo) CreateStatEventCmd {
	return CreateStatEventCmd{
		statRepo:      statRepo,
		statEventRepo: statEventRepo,
	}
}

func (c CreateStatEventCmd) Execute(ctx context.Context, input CreateStatEventInput) (CreateStatEventOutput, error) {
	logger := locallog.AppLogger(ctx, domain, "create_stat_event")
	logger.Info("create stat event started")
	logger.Debug("input", locallog.StructKey, input)

	var statEvent event.StatEvent
	var stat metric.Stat
	var err error

	err = localctx.WithinTx(ctx, func(ctx context.Context) error {
		stat, err = c.statRepo.GetStatByName(ctx, generic.Name(input.StatName))
		if err != nil {
			return err
		}

		statEvent, err = event.NewStatEvent(event.NewStatEventDto{
			PlayerId: input.PlayerId,
			Stat:     stat,
			Value:    input.Value,
		})
		if err != nil {
			return err
		}

		statEvent, err = c.statEventRepo.InsertStatEvent(ctx, statEvent)
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return CreateStatEventOutput{}, err
	}

	logger.Info("create stat event completed", locallog.DurationMsKey, locallog.RequestDurationMs(ctx))

	return CreateStatEventOutput{
		Id:       statEvent.Id().UUID(),
		PlayerId: statEvent.PlayerId().UUID(),
		StatName: statEvent.Stat().Name().String(),
		Value:    statEvent.Value().Ordinal(),
	}, nil
}
