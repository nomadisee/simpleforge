package metric

import (
	"simpleforge/locallib/localendpoint"
)

func Endpoints(
	createAttributeGroupCommand CreateAttributeGroupCommand,
	getAttributeGroupQuery GetAttributeGroupQuery,
) []localendpoint.Config {
	return localendpoint.Endpoints(
		NewPostAttributeGroup(createAttributeGroupCommand),
		NewGetAttributeGroup(getAttributeGroupQuery),
	)
}
