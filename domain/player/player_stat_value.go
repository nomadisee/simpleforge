package player

import (
	"simpleforge/domain/generic"

	"github.com/google/uuid"
)

type PlayerStatValueDto struct {
	PlayerID uuid.UUID
	StatName generic.Name
	Value    float64
}
