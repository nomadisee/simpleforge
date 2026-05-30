package metric

import "github.com/google/uuid"

type AttributeOptionId uuid.UUID

func (id AttributeOptionId) IsEmpty() bool {
	return id == AttributeOptionId(uuid.Nil)
}

func (id AttributeOptionId) UUID() uuid.UUID {
	return uuid.UUID(id)
}

func (id AttributeOptionId) String() string {
	return uuid.UUID(id).String()
}
