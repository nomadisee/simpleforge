package metric

import (
	"simpleforge/locallib/localendpoint"
)

func Endpoints(
	createAttributeCommand CreateAttributeCommand,
	getAttributeQuery GetAttributeQuery,
	getAttributesQuery GetAttributesQuery,
) []localendpoint.Config {
	return localendpoint.Endpoints(
		NewPostAttribute(createAttributeCommand),
		NewGetAttribute(getAttributeQuery),
		NewGetAttributes(getAttributesQuery),
	)
}
