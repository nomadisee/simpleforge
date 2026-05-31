package query

import (
	"context"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localslice"
)

type AttributesRepo interface {
	GetAttributes(ctx context.Context) ([]metric.Attribute, error)
}

type GetAttributesOutput struct {
	Attributes []GetAttributeByIdOutput
}

type AttributesQuery struct {
	attributeRepo AttributesRepo
}

func NewAttributesQuery(attributesRepo AttributesRepo) AttributesQuery {
	return AttributesQuery{
		attributeRepo: attributesRepo,
	}
}

func (c AttributesQuery) Execute(ctx context.Context) (GetAttributesOutput, error) {
	attributes, err := c.attributeRepo.GetAttributes(ctx)
	if err != nil {
		return GetAttributesOutput{}, err
	}

	return GetAttributesOutput{
		Attributes: localslice.Map(attributes, c.AttributeToGetAttributeOutput),
	}, nil
}

func (c AttributesQuery) AttributeToGetAttributeOutput(attribute metric.Attribute) GetAttributeByIdOutput {
	return GetAttributeByIdOutput{
		Id:   attribute.Id().UUID(),
		Name: attribute.Name().String(),
		Options: localslice.Map(
			attribute.Options(),
			func(o metric.AttributeOption) GetAttributeOptionOutput {
				return GetAttributeOptionOutput{
					Id:        o.Id().UUID(),
					Name:      o.Name().String(),
					Ordering:  o.Ordering(),
					IsDefault: o.IsDefault(),
				}
			},
		),
	}
}
