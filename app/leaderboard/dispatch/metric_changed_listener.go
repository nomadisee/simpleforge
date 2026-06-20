package dispatch

import (
	"context"
	"simpleforge/domain/leaderboard"
	"simpleforge/domain/metric"
	"simpleforge/domain/ranking"
	"simpleforge/event"
	"simpleforge/locallib/localctx"
	"simpleforge/locallib/localdispatch"
	"simpleforge/locallib/locallog"
	"simpleforge/locallib/localslice"
)

type StatsRepo interface {
	GetStats(ctx context.Context) ([]metric.Stat, error)
}

type AttributesRepo interface {
	GetAttributes(ctx context.Context) ([]metric.Attribute, error)
}

type BoardRepo interface {
	GetBoards(ctx context.Context) ([]leaderboard.Board, error)
	UpsertBoards(ctx context.Context, boards []leaderboard.Board) error
}

type MetricChangedLeaderboardListener struct {
	statsRepo      StatsRepo
	attributesRepo AttributesRepo
	boardRepo      BoardRepo
}

func RegisterMetricChangedLeaderboardListener(
	registry localdispatch.Dispatcher,
	statsRepo StatsRepo,
	attributesRepo AttributesRepo,
	boardRepo BoardRepo) {
	listener := MetricChangedLeaderboardListener{
		statsRepo:      statsRepo,
		attributesRepo: attributesRepo,
		boardRepo:      boardRepo,
	}

	localdispatch.Register(registry, event.MetricChangedEvent{}.EventName(), listener.Execute)
}

func (l MetricChangedLeaderboardListener) Execute(ctx context.Context, event event.MetricChangedEvent) error {
	logger := locallog.AppLogger(ctx, domain, "metric_changed_leaderboard_listener")

	logger.Info("leaderboard listener triggered for metric changed", "metric_name", event.OldMetric.Name().String())
	logger.Debug("input", locallog.StructKey, event)

	var boardsScanned int
	var boardsUpdated int
	var boardsDisabled int

	err := localctx.WithinTx(ctx, func(ctx context.Context) error {
		boards, err := l.boardRepo.GetBoards(ctx)
		if err != nil {
			return err
		}
		boardsScanned = len(boards)

		allStats, err := l.statsRepo.GetStats(ctx)
		if err != nil {
			return err
		}

		allAttributes, err := l.attributesRepo.GetAttributes(ctx)
		if err != nil {
			return err
		}

		statsByName := l.mapStatsByName(allStats)

		attributesByName := l.mapAttributesByName(allAttributes)

		var boardsToUpdate []leaderboard.Board
		for _, board := range boards {
			if board, shouldUpdate := l.tryUpdateBoard(board, event); shouldUpdate {
				boardsToUpdate = append(boardsToUpdate, board)
			}
		}

		if len(boardsToUpdate) > 0 {
			validatedBoards := make([]leaderboard.Board, 0, len(boardsToUpdate))

			for _, board := range boardsToUpdate {
				dto := board.Dto()

				validatedBoard, err := leaderboard.NewBoard(
					l.boardDtoToNewBoardDto(dto),
					statsByName,
					attributesByName,
				)

				if err != nil {
					boardsDisabled++
					logger.Warn("board disabled", "board_name", dto.Name, locallog.ErrorKey, err)
					board.Disable()
					validatedBoards = append(validatedBoards, board)
				} else {
					boardsUpdated++
					logger.Info("board updated", "board_name", dto.Name)
					validatedBoard.SetId(board.Id())
					validatedBoards = append(validatedBoards, validatedBoard)
				}

			}

			return l.boardRepo.UpsertBoards(ctx, validatedBoards)
		}

		return nil
	})
	if err != nil {
		return err
	}

	logger.Info(
		"metric changed listener completed",
		"boards_scanned", boardsScanned,
		"boards_affected", boardsUpdated,
		"boards_updated", boardsUpdated,
		"boards_disabled", boardsDisabled,
		locallog.DurationMsKey, locallog.RequestDurationMs(ctx),
	)

	return nil
}

func (l MetricChangedLeaderboardListener) tryUpdateBoard(board leaderboard.Board, event event.MetricChangedEvent) (leaderboard.Board, bool) {
	if event.OldMetric.MetricType().IsAttribute() {
		if board, shouldUpdate := l.updateBoardAttribute(board, event); shouldUpdate {
			return board, true
		}
	} else if event.OldMetric.MetricType().IsStat() {
		if board, shouldUpdate := l.updateBoardStat(board, event); shouldUpdate {
			return board, true
		}
	}

	return board, false
}

func (l MetricChangedLeaderboardListener) updateBoardAttribute(board leaderboard.Board, event event.MetricChangedEvent) (leaderboard.Board, bool) {
	columns := board.Columns()
	found := false

	for _, column := range columns {
		if column.IsAttribute() && column.Name().String() == event.OldMetric.Name().String() {
			found = true
			break
		}
	}

	if !found {
		return board, false
	}

	if event.Attribute == nil {
		for _, column := range columns {
			if column.IsAttribute() && column.Name().String() == event.OldMetric.Name().String() {
				board.RemoveColumn(column)
			}
		}

		return board, true
	}

	if event.OldMetric.Name().String() != event.Attribute.Name().String() {
		board.RenameColumn(event.OldMetric.Name(), event.Attribute.Name())
	}

	return board, true
}

func (l MetricChangedLeaderboardListener) updateBoardStat(board leaderboard.Board, event event.MetricChangedEvent) (leaderboard.Board, bool) {
	columns := board.Columns()
	found := false

	for _, column := range columns {
		if column.IsStat() && column.Name().String() == event.OldMetric.Name().String() {
			found = true
			break
		}
	}

	if !found {
		for _, statName := range board.FormulaStatNames() {
			if statName == event.OldMetric.Name().String() {
				found = true
				break
			}
		}
	}

	if !found {
		return board, false
	}

	if event.Stat == nil {
		for _, statName := range board.FormulaStatNames() {
			if statName == event.OldMetric.Name().String() {
				board.Disable()
				break
			}
		}

		for _, column := range columns {
			if column.IsStat() && column.Name().String() == event.OldMetric.Name().String() {
				board.RemoveColumn(column)
			}
		}

		return board, true
	}

	if event.OldMetric.Name().String() != event.Stat.Name().String() {
		board.RenameColumn(event.OldMetric.Name(), event.Stat.Name())
		board.RenameFormulaStat(event.OldMetric.Name(), event.Stat.Name())
	}

	return board, true
}

func (l MetricChangedLeaderboardListener) boardDtoToNewBoardDto(dto leaderboard.BoardDto) leaderboard.NewBoardDto {
	return leaderboard.NewBoardDto{
		Name: dto.Name,
		Columns: localslice.Map(dto.Columns, func(column leaderboard.ColumnDto) leaderboard.NewColumnDto {
			return leaderboard.NewColumnDto{
				Metric:     column.Metric,
				Label:      &column.Label,
				Aggregator: column.Aggregator,
			}
		}),
		Formula: ranking.NewFormulaDto{
			Root: l.toRankingDto(dto.Formula.Root),
		},
		StartDate:  dto.StartDate,
		EndDate:    dto.EndDate,
		LowestWins: dto.LowestWins,
	}
}

func (l MetricChangedLeaderboardListener) toRankingDto(dto ranking.ExpressionDto) ranking.NewExpressionDto {
	var operator *ranking.OperatorDto
	if dto.Operator != nil {
		operatorDto := *dto.Operator
		operator = &operatorDto
	}

	return ranking.NewExpressionDto{
		Operator: operator,
		Args: localslice.Map(dto.Args, func(arg ranking.ExpressionDto) ranking.NewExpressionDto {
			return l.toRankingDto(arg)
		}),
		Stat:           dto.Stat,
		StatAggregator: dto.StatAggregator,
		Constant:       dto.Constant,
	}
}

func (l MetricChangedLeaderboardListener) mapStatsByName(stats []metric.Stat) map[string]metric.Stat {
	statsByName := make(map[string]metric.Stat, len(stats))
	for _, stat := range stats {
		statsByName[stat.Name().String()] = stat
	}

	return statsByName
}

func (l MetricChangedLeaderboardListener) mapAttributesByName(attributes []metric.Attribute) map[string]metric.Attribute {
	attributesByName := make(map[string]metric.Attribute, len(attributes))
	for _, attribute := range attributes {
		attributesByName[attribute.Name().String()] = attribute
	}

	return attributesByName
}
