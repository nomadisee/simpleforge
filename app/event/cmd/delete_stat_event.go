package cmd

import (
	"context"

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
	id, err := c.Repo.DeleteStatEvent(
		ctx,
		event.StatEventId(input.Id),
	)
	if err != nil {
		return DeleteStatEventOutput{}, err
	}

	return DeleteStatEventOutput{
		Id: id.UUID(),
	}, nil
}
