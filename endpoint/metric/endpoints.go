package metric

import (
	"simpleforge/locallib/localendpoint"
)

func Endpoints(
	createAttributeGroupCommand CreateAttributeGroupCommand,
	getAttributeGroupQuery GetAttributeGroupQuery,
	getAttributeGroupsQuery GetAttributeGroupsQuery,
) []localendpoint.Config {
	return localendpoint.Endpoints(
		NewPostAttribute(createAttributeGroupCommand),
		NewGetAttributeGroup(getAttributeGroupQuery),
		NewGetAttributeGroups(getAttributeGroupsQuery),
	)
}
