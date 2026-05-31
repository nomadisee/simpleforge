package player

import (
	"simpleforge/domain/generic"
	"simpleforge/locallib/localerr"
	"simpleforge/locallib/localslice"
	"strings"

	"github.com/google/uuid"
)

type PlayerDto struct {
	Id              uuid.UUID
	Name            string
	AttributeValues []PlayerAttributeValueDto
}

type Player struct {
	id               PlayerID
	name             generic.Name
	attributesValues []PlayerAttributeValue
}

func NewPlayer(dto PlayerDto) (Player, error) {
	if len(strings.TrimSpace(dto.Name)) == 0 {
		return Player{}, localerr.Validation("player name cannot be empty")
	}

	if localslice.HasDuplicate(
		localslice.Map(
			dto.AttributeValues,
			func(attributeValue PlayerAttributeValueDto) uuid.UUID {
				return attributeValue.Attributes.Id().UUID()
			},
		),
	) {
		return Player{}, localerr.Validation("player cannot use the same attribute more than once")
	}

	attributesValues := make([]PlayerAttributeValue, 0, len(dto.AttributeValues))
	for _, attributeValueDto := range dto.AttributeValues {
		attributesValue, err := NewPlayerAttributeValue(attributeValueDto)
		if err != nil {
			return Player{}, err
		}
		attributesValues = append(attributesValues, attributesValue)
	}

	return Player{
		id:               PlayerID(uuid.New()),
		name:             generic.Name(dto.Name),
		attributesValues: attributesValues,
	}, nil
}

func ReconstitutePlayer(dto PlayerDto) Player {
	return Player{
		id:               PlayerID(dto.Id),
		name:             generic.Name(dto.Name),
		attributesValues: localslice.Map(dto.AttributeValues, ReconstitutePlayerAttributeValue),
	}
}
