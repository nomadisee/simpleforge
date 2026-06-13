package cmd

import (
	"context"
	"simpleforge/domain/event"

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
	id, err := c.deleteStatEventRepo.DeleteStatEvent(ctx, event.StatEventId(input.Id))
	if err != nil {
		return DeleteStatEventOutput{}, err
	}

	return DeleteStatEventOutput{
		Id: id.UUID(),
	}, nil
}
