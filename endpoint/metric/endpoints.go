package metric

import (
	"simpleforge/locallib/localendpoint"
)

func Endpoints(
	createAttributeCommand CreateAttributeCommand,
	getAttributeQuery GetAttributeByIdQuery,
	getAttributesQuery GetAttributesQuery,
) []localendpoint.Config {
	return localendpoint.Endpoints(
		NewPostAttribute(createAttributeCommand),
		NewGetAttributeById(getAttributeQuery),
		NewGetAttributes(getAttributesQuery),
	)
}
