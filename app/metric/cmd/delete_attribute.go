package cmd

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"

	"github.com/google/uuid"
)

type DeleteAttributeRepo interface {
	DeleteAttribute(ctx context.Context, name generic.Name) (metric.AttributeId, error)
}

type DeleteAttributeInput struct {
	Name string
}

type DeleteAttributeOutput struct {
	Id   uuid.UUID
	Name string
}

type DeleteAttributeCmd struct {
	deleteAttributeRepo DeleteAttributeRepo
}

func NewDeleteAttributeCmd(deleteAttributeRepo DeleteAttributeRepo) DeleteAttributeCmd {
	return DeleteAttributeCmd{
		deleteAttributeRepo: deleteAttributeRepo,
	}
}

func (c DeleteAttributeCmd) Execute(ctx context.Context, input DeleteAttributeInput) (DeleteAttributeOutput, error) {
	id, err := c.deleteAttributeRepo.DeleteAttribute(ctx, generic.Name(input.Name))
	if err != nil {
		return DeleteAttributeOutput{}, err
	}

	return DeleteAttributeOutput{
		Id:   id.UUID(),
		Name: input.Name,
	}, nil
}
