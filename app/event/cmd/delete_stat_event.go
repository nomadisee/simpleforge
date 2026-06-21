package cmd

import (
	"context"
	"simpleforge/locallib/llog"

	"simpleforge/domain/event"

	"github.com/google/uuid"
)

type deleteStatEventRepo interface {
	DeleteStatEvent(ctx context.Context, id event.StatEventId) (event.StatEventId, error)
}

type DeleteStatEventInput struct {
	Id uuid.UUID
}

type DeleteStatEventOutput struct {
	Id uuid.UUID
}

type DeleteStatEventCommand struct {
	Repo deleteStatEventRepo
}

func NewDeleteStatEventCommand(
	repo deleteStatEventRepo,
) DeleteStatEventCommand {
	return DeleteStatEventCommand{
		Repo: repo,
	}
}

func (c DeleteStatEventCommand) Execute(
	ctx context.Context,
	input DeleteStatEventInput,
) (DeleteStatEventOutput, error) {
	logger := llog.AppLogger(ctx, domain, "delete_stat_event")
	logger.Info("delete stat event started")
	logger.Debug("input", llog.StructKey, input)

	id, err := c.Repo.DeleteStatEvent(
		ctx,
		event.StatEventId(input.Id),
	)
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
