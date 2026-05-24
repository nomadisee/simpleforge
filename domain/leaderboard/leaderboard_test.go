package leaderboard

import (
	"simpleforge/domain/generic"
	"simpleforge/domain/query"
	"testing"
)

func TestNewBoard(t *testing.T) {
	validStat := generic.Name("score")

	tests := []struct {
		name            string
		boardName       string
		stat            generic.Name
		whereAttributes map[generic.Name]string
		wantErr         bool
	}{
		{
			name:      "valid board",
			boardName: "Top Players",
			stat:      validStat,
			whereAttributes: map[generic.Name]string{
				"rank": "platinum",
			},
			wantErr: false,
		},
		{
			name:      "empty where attribute value",
			boardName: "Top Players",
			stat:      validStat,
			whereAttributes: map[generic.Name]string{
				"rank": "   ",
			},
			wantErr: true,
		},
		{
			name:      "empty where attribute name",
			boardName: "Top Players",
			stat:      validStat,
			whereAttributes: map[generic.Name]string{
				"   ": " platinum ",
			},
			wantErr: true,
		},
		{
			name:            "empty name",
			boardName:       "   ",
			stat:            validStat,
			whereAttributes: map[generic.Name]string{},
			wantErr:         true,
		},
		{
			name:            "empty stat",
			boardName:       "Board",
			stat:            generic.Name(""),
			whereAttributes: map[generic.Name]string{},
			wantErr:         true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewBoard(
				tt.boardName,
				tt.stat,
				query.NewDescOrder(),
				tt.whereAttributes,
				nil,
			)

			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
