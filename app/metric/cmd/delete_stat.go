package cmd

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"

	"github.com/google/uuid"
)

type DeleteStatRepo interface {
	DeleteStat(ctx context.Context, name generic.Name) (metric.StatId, error)
}

type DeleteStatInput struct {
	Name string
}

type DeleteStatOutput struct {
	Id   uuid.UUID
	Name string
}

type DeleteStatCmd struct {
	deleteStatRepo DeleteStatRepo
}

func NewDeleteStatCmd(deleteStatRepo DeleteStatRepo) DeleteStatCmd {
	return DeleteStatCmd{
		deleteStatRepo: deleteStatRepo,
	}
}

func (c DeleteStatCmd) Execute(ctx context.Context, input DeleteStatInput) (DeleteStatOutput, error) {
	id, err := c.deleteStatRepo.DeleteStat(ctx, generic.Name(input.Name))
	if err != nil {
		return DeleteStatOutput{}, err
	}

	return DeleteStatOutput{
		Id:   id.UUID(),
		Name: input.Name,
	}, nil
}
