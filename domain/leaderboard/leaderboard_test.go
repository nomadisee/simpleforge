package leaderboard

import (
	"simpleforge/domain/ranking"
	"simpleforge/locallib/localerr"
	"testing"
	"time"
)

func validBoardDto() BoardDto {
	return BoardDto{
		Name: "daily_damage",
		Columns: []ColumnDto{
			{ColumnType: string(AttributeColumn), Name: "class"},
			{ColumnType: string(StatColumn), Name: "kills"},
		},
		Formula: ranking.NewFormulaDto{},
	}
}

func TestNewColumnType(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    ColumnType
		wantErr bool
	}{
		{name: "accepts attribute", value: "attribute", want: AttributeColumn},
		{name: "accepts stat", value: "stat", want: StatColumn},
		{name: "rejects unsupported column type", value: "ranking", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewColumnType(tt.value)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewColumnType() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr && !localerr.Is(err, localerr.KindValidation) {
				t.Fatalf("NewColumnType() error kind = %v, want validation", err)
			}

			if got != tt.want {
				t.Fatalf("NewColumnType() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestColumnTypePredicates(t *testing.T) {
	tests := []struct {
		name                   string
		columnType             ColumnType
		wantIsRankingAttribute bool
		wantIsRankingStat      bool
	}{
		{name: "attribute column", columnType: AttributeColumn, wantIsRankingAttribute: true},
		{name: "stat column", columnType: StatColumn, wantIsRankingStat: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.columnType.IsRankingAttribute(); got != tt.wantIsRankingAttribute {
				t.Fatalf("IsRankingAttribute() = %v, want %v", got, tt.wantIsRankingAttribute)
			}

			if got := tt.columnType.IsRankingStat(); got != tt.wantIsRankingStat {
				t.Fatalf("IsRankingStat() = %v, want %v", got, tt.wantIsRankingStat)
			}
		})
	}
}

func TestNewColumn(t *testing.T) {
	tests := []struct {
		name                   string
		dto                    ColumnDto
		wantIsRankingAttribute bool
		wantIsRankingStat      bool
		wantErr                bool
	}{
		{name: "creates attribute column", dto: ColumnDto{ColumnType: "attribute", Name: "class"}, wantIsRankingAttribute: true},
		{name: "creates stat column", dto: ColumnDto{ColumnType: "stat", Name: "kills"}, wantIsRankingStat: true},
		{name: "rejects unsupported column type", dto: ColumnDto{ColumnType: "ranking", Name: "score"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			column, err := NewColumn(tt.dto)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewColumn() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr {
				return
			}

			if got := column.IsRankingAttribute(); got != tt.wantIsRankingAttribute {
				t.Fatalf("IsRankingAttribute() = %v, want %v", got, tt.wantIsRankingAttribute)
			}

			if got := column.IsRankingStat(); got != tt.wantIsRankingStat {
				t.Fatalf("IsRankingStat() = %v, want %v", got, tt.wantIsRankingStat)
			}
		})
	}
}

func TestNewBoard(t *testing.T) {
	start := time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(24 * time.Hour)
	lowestWins := ranking.LowestWins

	tests := []struct {
		name    string
		mutate  func(*BoardDto)
		wantErr bool
	}{
		{name: "valid board"},
		{
			name: "valid board with explicit dates and ranking order",
			mutate: func(dto *BoardDto) {
				dto.StartDate = &start
				dto.EndDate = &end
				dto.RankingOrder = &lowestWins
			},
		},
		{
			name: "rejects empty name",
			mutate: func(dto *BoardDto) {
				dto.Name = ""
			},
			wantErr: true,
		},
		{
			name: "rejects whitespace name",
			mutate: func(dto *BoardDto) {
				dto.Name = "   "
			},
			wantErr: true,
		},
		{
			name: "rejects unsupported column type",
			mutate: func(dto *BoardDto) {
				dto.Columns = []ColumnDto{{ColumnType: "ranking", Name: "score"}}
			},
			wantErr: true,
		},
		{
			name: "rejects duplicate attribute columns",
			mutate: func(dto *BoardDto) {
				dto.Columns = []ColumnDto{
					{ColumnType: string(AttributeColumn), Name: "class"},
					{ColumnType: string(AttributeColumn), Name: "class"},
				}
			},
			wantErr: true,
		},
		{
			name: "rejects duplicate stat columns",
			mutate: func(dto *BoardDto) {
				dto.Columns = []ColumnDto{
					{ColumnType: string(StatColumn), Name: "kills"},
					{ColumnType: string(StatColumn), Name: "kills"},
				}
			},
			wantErr: true,
		},
		{
			name: "rejects end date before start date",
			mutate: func(dto *BoardDto) {
				dto.StartDate = &end
				dto.EndDate = &start
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dto := validBoardDto()
			if tt.mutate != nil {
				tt.mutate(&dto)
			}

			_, err := NewBoard(dto)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewBoard() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr && !localerr.Is(err, localerr.KindValidation) {
				t.Fatalf("NewBoard() error kind = %v, want validation", err)
			}
		})
	}
}
