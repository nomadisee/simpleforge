package player

import (
	"github.com/google/uuid"
)

type StatValueDto struct {
	PlayerID uuid.UUID
	StatName string
	Value    float64
}
