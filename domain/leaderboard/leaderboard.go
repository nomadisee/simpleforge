package leaderboard

import (
	"simpleforge/domain/generic"
	"simpleforge/locallib/localerr"
	"strings"

	"github.com/google/uuid"
)

type BoardID uuid.UUID

type BoardDto struct {
	Id   BoardID
	Name string
}

type Board struct {
	id   BoardID
	name generic.Name
}

func NewBoard(dto BoardDto) (Board, error) {
	trimmedBoardName := strings.TrimSpace(dto.Name)
	if trimmedBoardName == "" {
		return Board{}, localerr.Validation("leaderboard name cannot be empty")
	}

	return Board{
		id:   BoardID(uuid.New()),
		name: generic.Name(trimmedBoardName),
	}, nil
}
