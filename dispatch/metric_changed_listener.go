package dispatch

import (
	"context"
	"simpleforge/domain/leaderboard"
	"simpleforge/domain/metric"
	"simpleforge/domain/ranking"
	"simpleforge/locallib/localctx"
	"simpleforge/locallib/localdispatch"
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

	localdispatch.Register(registry, MetricChangedEvent{}.EventName(), listener.Execute)
}

func (l MetricChangedLeaderboardListener) Execute(ctx context.Context, event MetricChangedEvent) error {
	err := localctx.WithinTx(ctx, func(ctx context.Context) error {
		boards, err := l.boardRepo.GetBoards(ctx)
		if err != nil {
			return err
		}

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

				validatedBoard.SetId(board.Id())

				if err != nil {
					board.Disable()
					validatedBoards = append(validatedBoards, board)
				} else {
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

	return nil
}

func (l MetricChangedLeaderboardListener) tryUpdateBoard(board leaderboard.Board, event MetricChangedEvent) (leaderboard.Board, bool) {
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

func (l MetricChangedLeaderboardListener) updateBoardAttribute(board leaderboard.Board, event MetricChangedEvent) (leaderboard.Board, bool) {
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
		m, err := metric.NewMetric(metric.MetricDto{
			MetricType: metric.AttributeMetric.String(),
			Name:       event.OldMetric.Name().String(),
		})
		if err != nil {
			board.Disable()
			return board, true
		}

		board.RemoveColumn(m)
		return board, true
	}

	if event.OldMetric.Name().String() != event.Attribute.Name().String() {
		board.RenameColumn(event.OldMetric.Name(), event.Attribute.Name())
	}

	return board, true
}

func (l MetricChangedLeaderboardListener) updateBoardStat(board leaderboard.Board, event MetricChangedEvent) (leaderboard.Board, bool) {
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
				return board, true
			}
		}

		for _, column := range columns {
			if column.Name().String() == event.OldMetric.Name().String() {
				m, err := metric.NewMetric(metric.MetricDto{
					MetricType: metric.StatMetric.String(),
					Name:       event.OldMetric.Name().String(),
				})
				if err != nil {
					board.Disable()
					return board, true
				}

				board.RemoveColumn(m)
			}
		}

		return board, true
	}

	if event.OldMetric.Name().String() != event.Stat.Name().String() {
		board.RenameColumn(event.OldMetric.Name(), event.Attribute.Name())
		board.RenameFormulaStat(event.OldMetric.Name(), event.Attribute.Name())
	}

	return board, true
}

func (l MetricChangedLeaderboardListener) boardDtoToNewBoardDto(dto leaderboard.BoardDto) leaderboard.NewBoardDto {
	return leaderboard.NewBoardDto{
		Name:    dto.Name,
		Columns: dto.Columns,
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
		Stat:     dto.Stat,
		Constant: dto.Constant,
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
