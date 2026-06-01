package cmd

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/domain/player"
	"simpleforge/locallib/localctx"

	"github.com/google/uuid"
)

type StatRepo interface {
	GetStatByName(ctx context.Context, name generic.Name) (metric.Stat, error)
}

type PlayerStatEventRepo interface {
	InsertPlayerStatEvent(ctx context.Context, playerStatEvent player.PlayerStatEvent) (player.PlayerStatEvent, error)
}

type CreatePlayerStatEventInput struct {
	PlayerId uuid.UUID
	StatName string
	Value    float64
}

type CreatePlayerStatEventOutput struct {
	Id       uuid.UUID
	PlayerId uuid.UUID
	StatName string
	Value    float64
}

type CreatePlayerStatEventCmd struct {
	statRepo            StatRepo
	playerStatEventRepo PlayerStatEventRepo
}

func NewCreatePlayerStatEventCmd(statRepo StatRepo, playerStatEventRepo PlayerStatEventRepo) CreatePlayerStatEventCmd {
	return CreatePlayerStatEventCmd{
		statRepo:            statRepo,
		playerStatEventRepo: playerStatEventRepo,
	}
}

func (c CreatePlayerStatEventCmd) Execute(ctx context.Context, input CreatePlayerStatEventInput) (CreatePlayerStatEventOutput, error) {
	var playerStatEvent player.PlayerStatEvent
	var stat metric.Stat
	var err error

	err = localctx.WithinTx(ctx, func(ctx context.Context) error {
		stat, err = c.statRepo.GetStatByName(ctx, generic.Name(input.StatName))
		if err != nil {
			return err
		}

		playerStatEvent, err = player.NewPlayerStatEvent(player.NewPlayerStatEventDto{
			PlayerId: input.PlayerId,
			Stat:     stat,
			Value:    input.Value,
		})
		if err != nil {
			return err
		}

		playerStatEvent, err = c.playerStatEventRepo.InsertPlayerStatEvent(ctx, playerStatEvent)
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return CreatePlayerStatEventOutput{}, err
	}

	return CreatePlayerStatEventOutput{
		Id:       playerStatEvent.Id().UUID(),
		PlayerId: playerStatEvent.PlayerId().UUID(),
		StatName: playerStatEvent.Stat().Name().String(),
		Value:    playerStatEvent.Value().Ordinal(),
	}, nil
}
