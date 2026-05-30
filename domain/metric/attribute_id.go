package metric

import "github.com/google/uuid"

type AttributeId uuid.UUID

func (id AttributeId) IsEmpty() bool {
	return id == AttributeId(uuid.Nil)
}

func (id AttributeId) UUID() uuid.UUID {
	return uuid.UUID(id)
}

func (id AttributeId) String() string {
	return uuid.UUID(id).String()
}
