package leaderboard

import (
	"simpleforge/domain/metric"
	"simpleforge/domain/ranking"
	"simpleforge/locallib/localerr"
	"testing"
	"time"

	"github.com/google/uuid"
)

func lbPtrFloat(value float64) *float64 { return &value }
func lbPtrString(value string) *string  { return &value }

func lbStatExpr(name string) ranking.NewExpressionDto {
	return ranking.NewExpressionDto{Stat: lbPtrString(name)}
}
func lbConstExpr(value float64) ranking.NewExpressionDto {
	return ranking.NewExpressionDto{Constant: lbPtrFloat(value)}
}

func mustLbStat(t *testing.T, name string) metric.Stat {
	t.Helper()
	min, max := 0.0, 100.0
	stat, err := metric.NewStat(metric.NewStatDto{Name: name, MinValue: &min, MaxValue: &max})
	if err != nil {
		t.Fatalf("NewStat() error = %v", err)
	}
	return stat
}

func mustLbAttribute(t *testing.T, name string) metric.Attribute {
	t.Helper()
	attr, err := metric.NewAttribute(metric.AttributeDto{Name: name, Options: []metric.AttributeOptionDto{{Name: "one", Ordering: 1}}})
	if err != nil {
		t.Fatalf("NewAttribute() error = %v", err)
	}
	return attr
}

func lbStatsByName(stats ...metric.Stat) map[string]metric.Stat {
	out := map[string]metric.Stat{}
	for _, stat := range stats {
		out[stat.Name().String()] = stat
	}
	return out
}

func lbAttributesByName(attrs ...metric.Attribute) map[string]metric.Attribute {
	out := map[string]metric.Attribute{}
	for _, attr := range attrs {
		out[attr.Name().String()] = attr
	}
	return out
}

func validBoardDto() NewBoardDto {
	return NewBoardDto{
		Name:       "weekly kills",
		Columns:    []ColumnDto{{MetricType: "stat", Name: "kills"}, {MetricType: "attribute", Name: "class"}},
		Formula:    ranking.NewFormulaDto{Root: lbStatExpr("kills")},
		StartDate:  time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		LowestWins: false,
	}
}

func TestNewBoardBuildsValidLeaderboardConfiguration(t *testing.T) {
	board, err := NewBoard(validBoardDto(), lbStatsByName(mustLbStat(t, "kills")), lbAttributesByName(mustLbAttribute(t, "class")))
	if err != nil {
		t.Fatalf("NewBoard() error = %v", err)
	}
	if board.Id().UUID() == uuid.Nil {
		t.Fatalf("Id() is nil")
	}
	if board.Disabled() {
		t.Fatalf("new board should not be disabled")
	}
	if board.Name().String() != "weekly kills" {
		t.Fatalf("Name() = %q", board.Name().String())
	}
	if len(board.Columns()) != 2 {
		t.Fatalf("Columns() len = %d, want 2", len(board.Columns()))
	}
	if got := board.FormulaStatNames(); len(got) != 1 || got[0] != "kills" {
		t.Fatalf("FormulaStatNames() = %v, want [kills]", got)
	}
}

func TestNewBoardRejectsInvalidConfigurationReferences(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*NewBoardDto)
		stats  map[string]metric.Stat
		attrs  map[string]metric.Attribute
	}{
		{name: "blank name", mutate: func(dto *NewBoardDto) { dto.Name = "  " }, stats: lbStatsByName(mustLbStat(t, "kills")), attrs: lbAttributesByName(mustLbAttribute(t, "class"))},
		{name: "missing stat column", mutate: func(dto *NewBoardDto) { dto.Columns = []ColumnDto{{MetricType: "stat", Name: "damage"}} }, stats: lbStatsByName(mustLbStat(t, "kills")), attrs: lbAttributesByName(mustLbAttribute(t, "class"))},
		{name: "missing attribute column", mutate: func(dto *NewBoardDto) { dto.Columns = []ColumnDto{{MetricType: "attribute", Name: "region"}} }, stats: lbStatsByName(mustLbStat(t, "kills")), attrs: lbAttributesByName(mustLbAttribute(t, "class"))},
		{name: "missing formula stat", mutate: func(dto *NewBoardDto) { dto.Formula = ranking.NewFormulaDto{Root: lbStatExpr("damage")} }, stats: lbStatsByName(mustLbStat(t, "kills")), attrs: lbAttributesByName(mustLbAttribute(t, "class"))},
		{name: "end date before start date", mutate: func(dto *NewBoardDto) { end := dto.StartDate.Add(-time.Hour); dto.EndDate = &end }, stats: lbStatsByName(mustLbStat(t, "kills")), attrs: lbAttributesByName(mustLbAttribute(t, "class"))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dto := validBoardDto()
			tt.mutate(&dto)
			_, err := NewBoard(dto, tt.stats, tt.attrs)
			if !localerr.Is(err, localerr.KindValidation) {
				t.Fatalf("NewBoard() error = %v, want validation", err)
			}
		})
	}
}

func TestBoardDisableAndRemoveColumnRepresentMutableConfigurationState(t *testing.T) {
	board, err := NewBoard(validBoardDto(), lbStatsByName(mustLbStat(t, "kills")), lbAttributesByName(mustLbAttribute(t, "class")))
	if err != nil {
		t.Fatalf("NewBoard() error = %v", err)
	}
	board.Disable()
	if !board.Disabled() {
		t.Fatalf("Disabled() = false, want true")
	}
	column := board.Columns()[0]
	board.RemoveColumn(column)
	if len(board.Columns()) != 1 || board.Columns()[0].Name().String() != "class" {
		t.Fatalf("Columns() after remove = %#v", board.Dto().Columns)
	}
}

func TestBoardDtoRoundTripPreservesPersistenceShape(t *testing.T) {
	end := time.Date(2026, 1, 7, 0, 0, 0, 0, time.UTC)
	dto := BoardDto{
		Id: uuid.New(), Disabled: true, Name: "weekly kills",
		Columns:   []ColumnDto{{MetricType: "stat", Name: "kills"}},
		Formula:   ranking.FormulaDto{Root: ranking.ExpressionDto{Stat: lbPtrString("kills")}},
		StartDate: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), EndDate: &end, LowestWins: true,
	}
	board := ReconstituteBoard(dto)
	got := board.Dto()
	if got.Id != dto.Id || !got.Disabled || got.Name != dto.Name || !got.LowestWins || got.EndDate == nil || !got.EndDate.Equal(end) || len(got.Columns) != 1 || got.Columns[0].Name != "kills" {
		t.Fatalf("round trip dto = %#v, want %#v", got, dto)
	}
}
