package leaderboard

import (
	"maps"
	"simpleforge/domain/generic"
	"simpleforge/domain/query"
	"simpleforge/domain/time"
	"simpleforge/locallib/localerr"
	"strings"

	"github.com/google/uuid"
)

type BoardID uuid.UUID

type Board struct {
	ID              BoardID
	Name            string
	SelectedMetric  generic.Name
	SortOrder       query.SortOrder
	WhereAttributes map[generic.Name]string
	TimeRange       *time.TimeRange
}

func NewBoard(
	boardName string,
	selectedStat generic.Name,
	sortOrder query.SortOrder,
	preCloneWhereAttributes map[generic.Name]string,
	timeRange *time.TimeRange,
) (Board, error) {
	if selectedStat.IsEmpty() {
		return Board{}, localerr.Validation("leaderboard stat cannot be empty")
	}

	trimmedBoardName := strings.TrimSpace(boardName)
	if trimmedBoardName == "" {
		return Board{}, localerr.Validation("leaderboard name cannot be empty")
	}

	whereAttributes := maps.Clone(preCloneWhereAttributes)
	for name, v := range whereAttributes {
		if name.IsEmpty() {
			return Board{}, localerr.Validation("leaderboard filter name cannot be empty")
		}

		trimmedValue := strings.TrimSpace(v)
		if trimmedValue == "" {
			return Board{}, localerr.Validation("leaderboard filter value cannot be empty")
		}

		whereAttributes[name] = trimmedValue
	}

	return Board{
		ID:              BoardID(uuid.New()),
		Name:            trimmedBoardName,
		SelectedMetric:  selectedStat,
		SortOrder:       sortOrder,
		WhereAttributes: whereAttributes,
		TimeRange:       timeRange,
	}, nil
}
