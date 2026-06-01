package player

import (
	"simpleforge/domain/generic"

	"github.com/google/uuid"
)

type PlayerStatValueDto struct {
	PlayerID uuid.UUID
	StatName string
	Value    float64
}
