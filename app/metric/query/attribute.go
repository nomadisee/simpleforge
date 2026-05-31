package query

import (
	"context"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type AttributeRepo interface {
	GetAttributeByName(ctx context.Context, name generic.Name) (metric.Attribute, error)
}

type GetAttributeByNameInput struct {
	Name string
}

type GetAttributeByNameOptionOutput struct {
	Id        uuid.UUID
	Name      string
	Ordering  int
	IsDefault bool
}

type GetAttributeByNameOutput struct {
	Id      uuid.UUID
	Name    string
	Options []GetAttributeByNameOptionOutput
}

type AttributeQuery struct {
	attributeRepo AttributeRepo
}

func NewAttributeQuery(attributeRepo AttributeRepo) AttributeQuery {
	return AttributeQuery{
		attributeRepo: attributeRepo,
	}
}

func (c AttributeQuery) Execute(ctx context.Context, input GetAttributeByNameInput) (GetAttributeByNameOutput, error) {
	attribute, err := c.attributeRepo.GetAttributeByName(ctx, generic.Name(input.Name))
	if err != nil {
		return GetAttributeByNameOutput{}, err
	}

	return GetAttributeByNameOutput{
		Id:   attribute.Id().UUID(),
		Name: attribute.Name().String(),
		Options: localslice.Map(
			attribute.Options(),
			func(a metric.AttributeOption) GetAttributeByNameOptionOutput {
				return GetAttributeByNameOptionOutput{
					Id:        a.Id().UUID(),
					Name:      a.Name().String(),
					Ordering:  a.Ordering(),
					IsDefault: a.IsDefault(),
				}
			},
		),
	}, nil
}
