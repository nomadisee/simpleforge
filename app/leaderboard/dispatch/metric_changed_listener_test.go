package dispatch

import (
	"context"
	"errors"
	"simpleforge/event"
	"testing"
	"time"

	"simpleforge/domain/leaderboard"
	"simpleforge/domain/metric"
	"simpleforge/domain/ranking"
	"simpleforge/locallib/ltest"
)

type fakeStatsRepo struct {
	stats []metric.Stat
	err   error
	calls int
}

func (f *fakeStatsRepo) GetStats(ctx context.Context) ([]metric.Stat, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return f.stats, nil
}

type fakeAttributesRepo struct {
	attributes []metric.Attribute
	err        error
	calls      int
}

func (f *fakeAttributesRepo) GetAttributes(ctx context.Context) ([]metric.Attribute, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return f.attributes, nil
}

type fakeBoardRepo struct {
	boards         []leaderboard.Board
	getErr         error
	upsertErr      error
	getCalls       int
	upsertCalls    int
	upsertedBoards []leaderboard.Board
}

func (f *fakeBoardRepo) GetBoards(ctx context.Context) ([]leaderboard.Board, error) {
	f.getCalls++
	if f.getErr != nil {
		return nil, f.getErr
	}
	return f.boards, nil
}

func (f *fakeBoardRepo) UpsertBoards(ctx context.Context, boards []leaderboard.Board) error {
	f.upsertCalls++
	f.upsertedBoards = append([]leaderboard.Board{}, boards...)
	return f.upsertErr
}

func TestMetricChangedLeaderboardListenerExecute_DoesNotPersistWhenNoBoardReferencesChangedMetric(t *testing.T) {
	kills := mustStat(t, "kills", nil, nil)
	deaths := mustStat(t, "deaths", nil, nil)
	region := mustAttribute(t, "region", "NA", "EU")
	platform := mustAttribute(t, "platform", "PC", "Console")
	board := mustBoard(t, "kills board", []leaderboard.NewColumnDto{statColumn("kills", "Kills", ranking.SumAggregator.String()), attributeColumn("region", ranking.SumAggregator.String())}, statFormula("kills"), []metric.Stat{kills, deaths}, []metric.Attribute{region, platform})

	boards := &fakeBoardRepo{boards: []leaderboard.Board{board}}
	stats := &fakeStatsRepo{stats: []metric.Stat{kills, deaths}}
	attributes := &fakeAttributesRepo{attributes: []metric.Attribute{region, platform}}
	listener := MetricChangedLeaderboardListener{statsRepo: stats, attributesRepo: attributes, boardRepo: boards}

	err := listener.Execute(ltest.TxContext(t), event.MetricChangedEvent{OldMetric: mustMetric(t, metric.StatMetric, "assists"), Stat: statPtr(deaths)})
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if boards.upsertCalls != 0 {
		t.Fatalf("UpsertBoards called %d times, want 0", boards.upsertCalls)
	}
}

func TestMetricChangedLeaderboardListenerExecute_RenamesStatColumnsAndFormulaReferences(t *testing.T) {
	kills := mustStat(t, "kills", nil, nil)
	eliminations := mustStat(t, "eliminations", nil, nil)
	region := mustAttribute(t, "region", "NA", "EU")
	board := mustBoard(t, "score board", []leaderboard.NewColumnDto{statColumn("kills", "Kills", ranking.SumAggregator.String()), attributeColumn("region", ranking.SumAggregator.String())}, statFormula("kills"), []metric.Stat{kills}, []metric.Attribute{region})

	boards := &fakeBoardRepo{boards: []leaderboard.Board{board}}
	stats := &fakeStatsRepo{stats: []metric.Stat{eliminations}}
	attributes := &fakeAttributesRepo{attributes: []metric.Attribute{region}}
	listener := MetricChangedLeaderboardListener{statsRepo: stats, attributesRepo: attributes, boardRepo: boards}

	err := listener.Execute(ltest.TxContext(t), event.MetricChangedEvent{OldMetric: mustMetric(t, metric.StatMetric, "kills"), Stat: statPtr(eliminations)})
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	updated := singleUpsertedBoard(t, boards)
	assertColumnNames(t, updated, []string{"eliminations", "region"})
	assertFormulaStatNames(t, updated, []string{"eliminations"})
	if updated.Disabled() {
		t.Fatalf("updated board was disabled, want enabled")
	}
	if updated.Id() != board.Id() {
		t.Fatalf("updated board id changed")
	}
}

func TestMetricChangedLeaderboardListenerExecute_RenamesAttributeColumns(t *testing.T) {
	kills := mustStat(t, "kills", nil, nil)
	region := mustAttribute(t, "region", "NA", "EU")
	shard := mustAttribute(t, "shard", "NA", "EU")
	board := mustBoard(t, "regional board", []leaderboard.NewColumnDto{attributeColumn("region", ranking.SumAggregator.String()), statColumn("kills", "Kills", ranking.SumAggregator.String())}, statFormula("kills"), []metric.Stat{kills}, []metric.Attribute{region})

	boards := &fakeBoardRepo{boards: []leaderboard.Board{board}}
	stats := &fakeStatsRepo{stats: []metric.Stat{kills}}
	attributes := &fakeAttributesRepo{attributes: []metric.Attribute{shard}}
	listener := MetricChangedLeaderboardListener{statsRepo: stats, attributesRepo: attributes, boardRepo: boards}

	err := listener.Execute(ltest.TxContext(t), event.MetricChangedEvent{OldMetric: mustMetric(t, metric.AttributeMetric, "region"), Attribute: attributePtr(shard)})
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	updated := singleUpsertedBoard(t, boards)
	assertColumnNames(t, updated, []string{"shard", "kills"})
	if updated.Disabled() {
		t.Fatalf("updated board was disabled, want enabled")
	}
}

func TestMetricChangedLeaderboardListenerExecute_RemovesDeletedAttributeColumn(t *testing.T) {
	kills := mustStat(t, "kills", nil, nil)
	region := mustAttribute(t, "region", "NA", "EU")
	board := mustBoard(t, "regional board", []leaderboard.NewColumnDto{attributeColumn("region", ranking.SumAggregator.String()), statColumn("kills", "Kills", ranking.SumAggregator.String())}, statFormula("kills"), []metric.Stat{kills}, []metric.Attribute{region})

	boards := &fakeBoardRepo{boards: []leaderboard.Board{board}}
	stats := &fakeStatsRepo{stats: []metric.Stat{kills}}
	attributes := &fakeAttributesRepo{attributes: nil}
	listener := MetricChangedLeaderboardListener{statsRepo: stats, attributesRepo: attributes, boardRepo: boards}

	err := listener.Execute(ltest.TxContext(t), event.MetricChangedEvent{OldMetric: mustMetric(t, metric.AttributeMetric, "region")})
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	updated := singleUpsertedBoard(t, boards)
	assertColumnNames(t, updated, []string{"kills"})
	if updated.Disabled() {
		t.Fatalf("updated board was disabled, want enabled")
	}
}

func TestMetricChangedLeaderboardListenerExecute_DisablesBoardWhenDeletedStatIsUsedByFormula(t *testing.T) {
	kills := mustStat(t, "kills", nil, nil)
	assists := mustStat(t, "assists", nil, nil)
	board := mustBoard(t, "score board", []leaderboard.NewColumnDto{statColumn("kills", "Kills", ranking.SumAggregator.String()), statColumn("assists", "Assists", ranking.SumAggregator.String())}, addFormula("kills", "assists"), []metric.Stat{kills, assists}, nil)

	boards := &fakeBoardRepo{boards: []leaderboard.Board{board}}
	stats := &fakeStatsRepo{stats: []metric.Stat{assists}}
	attributes := &fakeAttributesRepo{}
	listener := MetricChangedLeaderboardListener{statsRepo: stats, attributesRepo: attributes, boardRepo: boards}

	err := listener.Execute(ltest.TxContext(t), event.MetricChangedEvent{OldMetric: mustMetric(t, metric.StatMetric, "kills")})
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	updated := singleUpsertedBoard(t, boards)
	if !updated.Disabled() {
		t.Fatalf("updated board was enabled, want disabled because formula references a deleted stat")
	}
	assertColumnNames(t, updated, []string{"assists"})
	assertFormulaStatNames(t, updated, []string{"kills", "assists"})
}

func TestMetricChangedLeaderboardListenerExecute_DisablesBoardWhenChangedBoardNoLongerValidates(t *testing.T) {
	kills := mustStat(t, "kills", nil, nil)
	deaths := mustStat(t, "deaths", ptrFloat(1), nil)
	board := mustBoard(t, "ratio board", []leaderboard.NewColumnDto{statColumn("kills", "Kills", ranking.SumAggregator.String())}, divideFormula("kills", "deaths"), []metric.Stat{kills, deaths}, nil)

	boards := &fakeBoardRepo{boards: []leaderboard.Board{board}}
	stats := &fakeStatsRepo{stats: []metric.Stat{kills, mustStat(t, "deaths", ptrFloat(0), nil)}}
	attributes := &fakeAttributesRepo{}
	listener := MetricChangedLeaderboardListener{statsRepo: stats, attributesRepo: attributes, boardRepo: boards}

	err := listener.Execute(ltest.TxContext(t), event.MetricChangedEvent{OldMetric: mustMetric(t, metric.StatMetric, "deaths"), Stat: statPtr(mustStat(t, "deaths", ptrFloat(0), nil))})
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	updated := singleUpsertedBoard(t, boards)
	if !updated.Disabled() {
		t.Fatalf("updated board was enabled, want disabled because changed stat made formula invalid")
	}
}

func TestMetricChangedLeaderboardListenerExecute_PropagatesRepositoryErrorsAndDoesNotUpsert(t *testing.T) {
	getBoardsErr := errors.New("get boards failed")
	boards := &fakeBoardRepo{getErr: getBoardsErr}
	stats := &fakeStatsRepo{}
	attributes := &fakeAttributesRepo{}
	listener := MetricChangedLeaderboardListener{statsRepo: stats, attributesRepo: attributes, boardRepo: boards}

	err := listener.Execute(ltest.TxContext(t), event.MetricChangedEvent{OldMetric: mustMetric(t, metric.StatMetric, "kills")})
	if !errors.Is(err, getBoardsErr) {
		t.Fatalf("Execute error = %v, want %v", err, getBoardsErr)
	}
	if stats.calls != 0 {
		t.Fatalf("GetStats called %d times, want 0", stats.calls)
	}
	if attributes.calls != 0 {
		t.Fatalf("GetAttributes called %d times, want 0", attributes.calls)
	}
	if boards.upsertCalls != 0 {
		t.Fatalf("UpsertBoards called %d times, want 0", boards.upsertCalls)
	}
}

func TestMetricChangedLeaderboardListenerExecute_PropagatesUpsertError(t *testing.T) {
	upsertErr := errors.New("upsert failed")
	kills := mustStat(t, "kills", nil, nil)
	eliminations := mustStat(t, "eliminations", nil, nil)
	board := mustBoard(t, "kills board", []leaderboard.NewColumnDto{statColumn("kills", "Kills", ranking.SumAggregator.String())}, statFormula("kills"), []metric.Stat{kills}, nil)

	boards := &fakeBoardRepo{boards: []leaderboard.Board{board}, upsertErr: upsertErr}
	stats := &fakeStatsRepo{stats: []metric.Stat{eliminations}}
	attributes := &fakeAttributesRepo{}
	listener := MetricChangedLeaderboardListener{statsRepo: stats, attributesRepo: attributes, boardRepo: boards}

	err := listener.Execute(ltest.TxContext(t), event.MetricChangedEvent{OldMetric: mustMetric(t, metric.StatMetric, "kills"), Stat: statPtr(eliminations)})
	if !errors.Is(err, upsertErr) {
		t.Fatalf("Execute error = %v, want %v", err, upsertErr)
	}
	if boards.upsertCalls != 1 {
		t.Fatalf("UpsertBoards called %d times, want 1", boards.upsertCalls)
	}
}

func singleUpsertedBoard(t *testing.T, repo *fakeBoardRepo) leaderboard.Board {
	t.Helper()
	if repo.upsertCalls != 1 {
		t.Fatalf("UpsertBoards called %d times, want 1", repo.upsertCalls)
	}
	if len(repo.upsertedBoards) != 1 {
		t.Fatalf("upserted %d boards, want 1", len(repo.upsertedBoards))
	}
	return repo.upsertedBoards[0]
}

func mustBoard(t *testing.T, name string, columns []leaderboard.NewColumnDto, formula ranking.NewFormulaDto, stats []metric.Stat, attributes []metric.Attribute) leaderboard.Board {
	t.Helper()
	statsByName := map[string]metric.Stat{}
	for _, stat := range stats {
		statsByName[stat.Name().String()] = stat
	}
	attributesByName := map[string]metric.Attribute{}
	for _, attribute := range attributes {
		attributesByName[attribute.Name().String()] = attribute
	}
	board, err := leaderboard.NewBoard(leaderboard.NewBoardDto{
		Name:      name,
		Columns:   columns,
		Formula:   formula,
		StartDate: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}, statsByName, attributesByName)
	if err != nil {
		t.Fatalf("NewBoard() error: %v", err)
	}
	return board
}

func mustStat(t *testing.T, name string, minValue *float64, maxValue *float64) metric.Stat {
	t.Helper()
	stat, err := metric.NewStat(metric.NewStatDto{Name: name, MinValue: minValue, MaxValue: maxValue})
	if err != nil {
		t.Fatalf("NewStat(%q) error: %v", name, err)
	}
	return stat
}

func mustAttribute(t *testing.T, name string, options ...string) metric.Attribute {
	t.Helper()
	optionDtos := make([]metric.AttributeOptionDto, 0, len(options))
	for i, option := range options {
		optionDtos = append(optionDtos, metric.AttributeOptionDto{Name: option, Ordering: i + 1})
	}
	attribute, err := metric.NewAttribute(metric.AttributeDto{Name: name, Options: optionDtos})
	if err != nil {
		t.Fatalf("NewAttribute(%q) error: %v", name, err)
	}
	return attribute
}

func mustMetric(t *testing.T, metricType metric.MetricType, name string) metric.Metric {
	t.Helper()
	m, err := metric.NewMetric(metric.MetricDto{MetricType: metricType.String(), Name: name})
	if err != nil {
		t.Fatalf("NewMetric(%q, %q) error: %v", metricType.String(), name, err)
	}
	return m
}

func statColumn(name, label, aggregator string) leaderboard.NewColumnDto {
	return leaderboard.NewColumnDto{
		Metric: metric.MetricDto{
			MetricType: metric.StatMetric.String(),
			Name:       name,
		},
	}
}

func attributeColumn(name, aggregator string) leaderboard.NewColumnDto {
	return leaderboard.NewColumnDto{
		Metric: metric.MetricDto{
			MetricType: metric.AttributeMetric.String(),
			Name:       name,
		},
		Aggregator: &aggregator,
	}
}

func statFormula(name string) ranking.NewFormulaDto {
	return ranking.NewFormulaDto{Root: ranking.NewExpressionDto{Stat: ptrString(name)}}
}

func addFormula(left string, right string) ranking.NewFormulaDto {
	operator := ranking.OperatorDto(ranking.AddOperator.String())
	return ranking.NewFormulaDto{Root: ranking.NewExpressionDto{
		Operator: &operator,
		Args: []ranking.NewExpressionDto{
			{Stat: ptrString(left)},
			{Stat: ptrString(right)},
		},
	}}
}

func divideFormula(numerator string, denominator string) ranking.NewFormulaDto {
	operator := ranking.OperatorDto(ranking.DivideOperator.String())
	return ranking.NewFormulaDto{Root: ranking.NewExpressionDto{
		Operator: &operator,
		Args: []ranking.NewExpressionDto{
			{Stat: ptrString(numerator)},
			{Stat: ptrString(denominator)},
		},
	}}
}

func assertColumnNames(t *testing.T, board leaderboard.Board, want []string) {
	t.Helper()
	columns := board.Columns()
	if len(columns) != len(want) {
		t.Fatalf("column count = %d, want %d; columns = %v", len(columns), len(want), columnNames(columns))
	}
	for i, column := range columns {
		if got := column.Name().String(); got != want[i] {
			t.Fatalf("column[%d] name = %q, want %q; columns = %v", i, got, want[i], columnNames(columns))
		}
	}
}

func assertFormulaStatNames(t *testing.T, board leaderboard.Board, want []string) {
	t.Helper()
	got := board.FormulaStatNames()
	if len(got) != len(want) {
		t.Fatalf("formula stat count = %d, want %d; got = %v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("formula stat[%d] = %q, want %q; got = %v", i, got[i], want[i], got)
		}
	}
}

func columnNames(columns []leaderboard.Column) []string {
	names := make([]string, 0, len(columns))
	for _, column := range columns {
		names = append(names, column.Name().String())
	}
	return names
}

func statPtr(stat metric.Stat) *metric.Stat                     { return &stat }
func attributePtr(attribute metric.Attribute) *metric.Attribute { return &attribute }
func ptrString(value string) *string                            { return &value }
func ptrFloat(value float64) *float64                           { return &value }
