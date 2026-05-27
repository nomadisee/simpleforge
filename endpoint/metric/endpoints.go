package metric

import (
	"simpleforge/libz/endpoint"
)

func Endpoints(createAttributeGroupCommand CreateAttributeGroupCommand) []endpoint.Endpoint {
	return endpoint.Endpoints(
		NewPostAttributeGroup(createAttributeGroupCommand),
	)
}
