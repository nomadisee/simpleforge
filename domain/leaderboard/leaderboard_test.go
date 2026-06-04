package leaderboard

import (
	"simpleforge/domain/filter"
	"simpleforge/domain/generic"
	"simpleforge/locallib/localerr"
	"testing"
)

func TestNewBoard(t *testing.T) {
	validStat := generic.Name("score")

	tests := []struct {
		name            string
		boardName       string
		metric          generic.Name
		whereAttributes map[generic.Name]string
		wantErr         bool
	}{
		{
			name:      "valid board",
			boardName: "Top Players",
			metric:    validStat,
			whereAttributes: map[generic.Name]string{
				"rank": "platinum",
			},
			wantErr: false,
		},
		{
			name:      "empty where attribute value",
			boardName: "Top Players",
			metric:    validStat,
			whereAttributes: map[generic.Name]string{
				"rank": "   ",
			},
			wantErr: true,
		},
		{
			name:      "empty where attribute name",
			boardName: "Top Players",
			metric:    validStat,
			whereAttributes: map[generic.Name]string{
				"   ": " platinum ",
			},
			wantErr: true,
		},
		{
			name:            "empty name",
			boardName:       "   ",
			metric:          validStat,
			whereAttributes: map[generic.Name]string{},
			wantErr:         true,
		},
		{
			name:            "empty metric",
			boardName:       "Board",
			metric:          generic.Name(""),
			whereAttributes: map[generic.Name]string{},
			wantErr:         true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewBoard(
				tt.boardName,
				tt.metric,
				filter.NewDescOrder(),
				tt.whereAttributes,
				nil,
			)

			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr && !localerr.Is(err, localerr.KindValidation) {
				t.Fatalf("NewAttribute() error kind = %v, want validation", err)
			}
		})
	}
}
