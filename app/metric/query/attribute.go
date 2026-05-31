package query

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type AttributeRepo interface {
	GetAttributeById(ctx context.Context, id metric.AttributeId) (metric.Attribute, error)
}

type GetAttributeByIdInput struct {
	Id uuid.UUID
}

type GetAttributeOptionOutput struct {
	Id        uuid.UUID
	Name      string
	Ordering  int
	IsDefault bool
}

type GetAttributeByIdOutput struct {
	Id      uuid.UUID
	Name    string
	Options []GetAttributeOptionOutput
}

type AttributeQuery struct {
	attributeRepo AttributeRepo
}

func NewAttributeQuery(attributeRepo AttributeRepo) AttributeQuery {
	return AttributeQuery{
		attributeRepo: attributeRepo,
	}
}

func (c AttributeQuery) Execute(ctx context.Context, input GetAttributeByIdInput) (GetAttributeByIdOutput, error) {
	attribute, err := c.attributeRepo.GetAttributeById(ctx, metric.AttributeId(input.Id))
	if err != nil {
		return GetAttributeByIdOutput{}, err
	}

	return GetAttributeByIdOutput{
		Id:   attribute.Id().UUID(),
		Name: attribute.Name().String(),
		Options: localslice.Map(
			attribute.Options(),
			func(a metric.AttributeOption) GetAttributeOptionOutput {
				return GetAttributeOptionOutput{
					Id:        a.Id().UUID(),
					Name:      a.Name().String(),
					Ordering:  a.Ordering(),
					IsDefault: a.IsDefault(),
				}
			},
		),
	}, nil
}
