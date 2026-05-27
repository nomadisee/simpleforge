package metric

import (
	"simpleforge/locallib/localendpoint"
)

func Endpoints(createAttributeGroupCommand CreateAttributeGroupCommand) []localendpoint.Config {
	return localendpoint.Endpoints(
		NewPostAttributeGroup(createAttributeGroupCommand),
	)
}
