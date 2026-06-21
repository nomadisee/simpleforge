package cmd

import (
	"context"
	"simpleforge/domain/event"
	"simpleforge/locallib/llog"

	"github.com/google/uuid"
)

type DeleteStatEventRepo interface {
	DeleteStatEvent(ctx context.Context, statEventId event.StatEventId) (event.StatEventId, error)
}

type DeleteStatEventInput struct {
	Id uuid.UUID
}

type DeleteStatEventOutput struct {
	Id uuid.UUID
}

type DeleteStatEventCmd struct {
	deleteStatEventRepo DeleteStatEventRepo
}

func NewDeleteStatEventCmd(deleteStatEventRepo DeleteStatEventRepo) DeleteStatEventCmd {
	return DeleteStatEventCmd{
		deleteStatEventRepo: deleteStatEventRepo,
	}
}

func (c DeleteStatEventCmd) Execute(ctx context.Context, input DeleteStatEventInput) (DeleteStatEventOutput, error) {
	logger := llog.AppLogger(ctx, domain, "delete_stat_event")
	logger.Info("delete stat event started")
	logger.Debug("input", llog.StructKey, input)

	id, err := c.deleteStatEventRepo.DeleteStatEvent(ctx, event.StatEventId(input.Id))
	if err != nil {
		return DeleteStatEventOutput{}, err
	}

	output := DeleteStatEventOutput{
		Id: id.UUID(),
	}

	logger.Info(
		"delete stat event completed",
		"stat_event_id", output.Id,
		llog.DurationMsKey, llog.RequestDurationMs(ctx),
	)
	logger.Debug("output", llog.StructKey, output)

	return output, nil
}
