package db

import (
	"context"
	"fmt"
	"simpleforge/domain/filter"
	"simpleforge/domain/leaderboard"
	"simpleforge/domain/ranking"
	"simpleforge/locallib/localdb"
	"strconv"
	"strings"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	rankingStatTotalsCTE    = "stat_totals"
	rankingScoredPlayersCTE = "scored_players"
	rankingRankedPlayersCTE = "ranked_players"
)

type RankingDb struct {
	db      *localdb.DB
	dialect goqu.DialectWrapper
}

func NewRankingDb(
	db *localdb.DB,
) RankingDb {
	return RankingDb{
		db:      db,
		dialect: goqu.Dialect("postgres"),
	}
}

func (d RankingDb) GetRankings(ctx context.Context, board leaderboard.Board, filter *filter.Filter) ([]leaderboard.RankingDto, error) {
	sql, args, err := d.BuildSelect(board, filter).ToSQL()
	if err != nil {
		return nil, err
	}

	sql = d.useTenantTokens(sql)

	return localdb.Query(ctx, d.db, sql, scanRankingDto(board.Columns()), args...)
}

func (s RankingDb) BuildSelect(board leaderboard.Board, filter *filter.Filter) *goqu.SelectDataset {
	columns := board.Columns()
	statNames := s.statNamesForBoardAndFilter(board, filter)

	selects := []any{
		goqu.I("rp.player_id"),
		goqu.I("rp.player_name"),
		goqu.I("rp.leaderboard_rank"),
		goqu.I("rp.player_count"),
		goqu.I("rp.rank_score"),
	}

	for i := range columns {
		selects = append(selects, goqu.I(fmt.Sprintf("rp.column_%d", i)))
	}

	ds := s.dialect.
		From(goqu.T(rankingRankedPlayersCTE).As("rp")).
		With(rankingStatTotalsCTE, s.buildStatTotalsCTE(board, statNames)).
		With(rankingScoredPlayersCTE, s.buildScoredPlayersSelect(board, filter)).
		With(rankingRankedPlayersCTE, s.buildRankedPlayersSelect(board)).
		Select(selects...)

	if filter != nil && filter.Percentile != nil {
		ds = ds.Where(goqu.L(
			"rp.leaderboard_rank <= CEIL(rp.player_count * ? / 100.0)",
			filter.Percentile.Value(),
		))
	}

	if filter != nil && filter.Pagination != nil {
		ds = ds.
			Limit(uint(filter.Pagination.Limit())).
			Offset(uint(filter.Pagination.Offset()))
	}

	if board.LowestWins() {
		ds = ds.Order(goqu.I("rp.rank_score").Asc(), goqu.I("rp.player_id").Asc())
	} else {
		ds = ds.Order(goqu.I("rp.rank_score").Desc(), goqu.I("rp.player_id").Asc())
	}

	return ds
}

func (s RankingDb) buildScoredPlayersSelect(board leaderboard.Board, filter *filter.Filter) *goqu.SelectDataset {
	columns := board.Columns()

	selects := []any{
		goqu.I("p.id").As("player_id"),
		goqu.I("p.name").As("player_name"),
		s.BuildFormulaLiteral(board.Formula()).As("rank_score"),
	}

	for i, column := range columns {
		alias := fmt.Sprintf("column_%d", i)

		if column.IsStat() {
			selects = append(
				selects,
				s.BuildAggregatedStatValueLiteral(
					column.Name().String(),
					column.Aggregator().String(),
				).As(alias),
			)
			continue
		}

		if column.IsAttribute() {
			selects = append(selects, s.BuildAttributeValueLiteral(column.Name().String()).As(alias))
		}
	}

	ds := s.dialect.
		From(goqu.T("player").As("p")).
		LeftJoin(
			goqu.T(rankingStatTotalsCTE).As("st"),
			goqu.On(goqu.Ex{
				"st.player_id": goqu.I("p.id"),
			}),
		).
		LeftJoin(
			goqu.T("player_attribute_value").As("pav"),
			goqu.On(goqu.Ex{
				"pav.player_id": goqu.I("p.id"),
				"pav.deleted":   false,
			}),
		).
		LeftJoin(
			goqu.T("attribute").As("a"),
			goqu.On(goqu.Ex{
				"a.id":      goqu.I("pav.attribute_id"),
				"a.deleted": false,
			}),
		).
		LeftJoin(
			goqu.T("attribute_option").As("ao"),
			goqu.On(goqu.Ex{
				"ao.id":      goqu.I("pav.attribute_option_id"),
				"ao.deleted": false,
			}),
		).
		Where(goqu.Ex{
			"p.deleted": false,
		}).
		Select(selects...).
		GroupBy(
			goqu.I("p.id"),
			goqu.I("p.name"),
		)

	if filter == nil {
		return ds
	}

	if attributeFilters := s.buildAttributeFiltersExpression(filter.AttributeFilters); attributeFilters != nil {
		ds = ds.Where(attributeFilters)
	}

	statFilters := s.buildStatFilterExpressions(filter.StatFilters)
	if len(statFilters) > 0 {
		ds = ds.Having(statFilters...)
	}

	return ds
}

func (s RankingDb) buildRankedPlayersSelect(board leaderboard.Board) *goqu.SelectDataset {
	orderDirection := "DESC"
	if board.LowestWins() {
		orderDirection = "ASC"
	}

	return s.dialect.
		From(goqu.T(rankingScoredPlayersCTE).As("sp")).
		Select(
			goqu.I("sp.*"),
			goqu.L(
				"ROW_NUMBER() OVER (ORDER BY sp.rank_score "+orderDirection+", sp.player_id ASC)",
			).As("leaderboard_rank"),
			goqu.L("COUNT(*) OVER ()").As("player_count"),
		)
}

func (s RankingDb) buildStatTotalsCTE(board leaderboard.Board, statNames []string) *goqu.SelectDataset {
	ds := s.dialect.
		From(goqu.T("player_stat_event").As("pse")).
		Join(
			goqu.T("stat").As("s"),
			goqu.On(goqu.Ex{
				"s.id":      goqu.I("pse.stat_id"),
				"s.deleted": false,
			}),
		).
		Where(goqu.Ex{
			"pse.deleted": false,
		}).
		Select(
			goqu.I("pse.player_id"),
			goqu.I("s.name").As("stat_name"),
			goqu.SUM(goqu.I("pse.value")).As("sum_value"),
			goqu.AVG(goqu.I("pse.value")).As("avg_value"),
			goqu.MIN(goqu.I("pse.value")).As("min_value"),
			goqu.MAX(goqu.I("pse.value")).As("max_value"),
		).
		GroupBy(
			goqu.I("pse.player_id"),
			goqu.I("s.name"),
		)

	ds = ds.Where(goqu.I("pse.created_at").Gte(board.TimeRange().StartTime()))

	if board.TimeRange().EndTime() != nil {
		ds = ds.Where(goqu.I("pse.created_at").Lte(*board.TimeRange().EndTime()))
	}

	if len(statNames) > 0 {
		ds = ds.Where(goqu.Ex{
			"s.name": statNames,
		})
	}

	return ds
}

func (s RankingDb) BuildStatColumnLiteral(column leaderboard.Column) exp.AliasedExpression {
	return s.BuildAggregatedStatValueLiteral(
		column.Name().String(),
		column.Aggregator().String(),
	).As(column.Name().String())
}

func (s RankingDb) BuildAttributeColumnLiteral(column leaderboard.Column) exp.AliasedExpression {
	return s.BuildAttributeValueLiteral(column.Name().String()).As(column.Name().String())
}

func (s RankingDb) BuildAttributeValueLiteral(attributeName string) exp.LiteralExpression {
	return goqu.L(
		"MAX(CASE WHEN a.name = ? THEN ao.name END)",
		attributeName,
	)
}

func (s RankingDb) BuildFormulaLiteral(formula ranking.Formula) exp.LiteralExpression {
	return s.BuildExpressionLiteral(formula.Root())
}

func (s RankingDb) BuildExpressionLiteral(expression ranking.Expression) exp.LiteralExpression {
	if expression.IsStat() {
		return s.BuildAggregatedStatValueLiteral(expression.Stat().String(), expression.Aggregator().String())
	}

	if expression.IsConstant() {
		return goqu.L("?", expression.Constant())
	}

	args := expression.Args()

	switch expression.Operator() {
	case ranking.AddOperator:
		return s.buildVariadicOperatorLiteral(" + ", args)
	case ranking.SubtractOperator:
		return s.buildBinaryOperatorLiteral("(? - ?)", args)
	case ranking.MultiplyOperator:
		return s.buildVariadicOperatorLiteral(" * ", args)
	case ranking.DivideOperator:
		return s.buildDivideLiteral(args)
	case ranking.PowerOperator:
		return s.buildPowerLiteral(args)
	case ranking.MinOperator:
		return s.buildFunctionLiteral("LEAST", args)
	case ranking.MaxOperator:
		return s.buildFunctionLiteral("GREATEST", args)
	default:
		return goqu.L("0")
	}
}

func (s RankingDb) BuildSummedStatValueLiteral(statName string) exp.LiteralExpression {
	return s.buildStatValueLiteral(statName, "sum_value", true)
}

func (s RankingDb) BuildRawSummedStatValueLiteral(statName string) exp.LiteralExpression {
	return s.buildStatValueLiteral(statName, "sum_value", false)
}

func (s RankingDb) BuildAggregatedStatValueLiteral(statName string, aggregate string) exp.LiteralExpression {
	column := s.statAggregateColumn(aggregate)
	return s.buildStatValueLiteral(statName, column, true)
}

func (s RankingDb) buildStatValueLiteral(statName string, column string, coalesce bool) exp.LiteralExpression {
	literal := fmt.Sprintf("MAX(CASE WHEN st.stat_name = ? THEN st.%s END)", column)

	if coalesce {
		literal = fmt.Sprintf("COALESCE(%s, 0)", literal)
	}

	return goqu.L(literal, statName)
}

func (s RankingDb) statAggregateColumn(aggregate string) string {
	switch aggregate {
	case "sum":
		return "sum_value"
	case "avg":
		return "avg_value"
	case "min":
		return "min_value"
	case "max":
		return "max_value"
	default:
		return "sum_value"
	}
}

func (s RankingDb) buildStatFilterExpressions(filters []filter.StatFilter) []exp.Expression {
	expressions := make([]exp.Expression, 0)

	for _, statFilter := range filters {
		value := s.BuildRawSummedStatValueLiteral(statFilter.Name)

		expressions = append(expressions, goqu.L("? IS NOT NULL", value))

		if statFilter.Min != nil {
			expressions = append(expressions, goqu.L("? >= ?", value, *statFilter.Min))
		}

		if statFilter.Max != nil {
			expressions = append(expressions, goqu.L("? <= ?", value, *statFilter.Max))
		}
	}

	return expressions
}

func (s RankingDb) buildAttributeFiltersExpression(groups [][]filter.AttributeFilter) exp.Expression {
	if len(groups) == 0 {
		return nil
	}

	orGroups := make([]exp.Expression, 0, len(groups))

	for _, group := range groups {
		if len(group) == 0 {
			continue
		}

		andGroup := make([]exp.Expression, 0, len(group))

		for _, attributeFilter := range group {
			andGroup = append(andGroup, goqu.L(
				`EXISTS (
					SELECT 1
					FROM "player_attribute_value" filter_pav
					JOIN "attribute" filter_a
						ON filter_a.id = filter_pav.attribute_id
						AND filter_a.deleted = FALSE
					JOIN "attribute_option" filter_ao
						ON filter_ao.id = filter_pav.attribute_option_id
						AND filter_ao.deleted = FALSE
					WHERE filter_pav.player_id = p.id
						AND filter_pav.deleted = FALSE
						AND filter_a.name = ?
						AND filter_ao.name = ?
				)`,
				attributeFilter.Name,
				attributeFilter.OptionName,
			))
		}

		orGroups = append(orGroups, goqu.And(andGroup...))
	}

	if len(orGroups) == 0 {
		return nil
	}

	return goqu.Or(orGroups...)
}

func (s RankingDb) buildBinaryOperatorLiteral(sql string, args []ranking.Expression) exp.LiteralExpression {
	return goqu.L(
		"("+sql+")",
		s.BuildExpressionLiteral(args[0]),
		s.BuildExpressionLiteral(args[1]),
	)
}

func (s RankingDb) buildVariadicOperatorLiteral(separator string, args []ranking.Expression) exp.LiteralExpression {
	expressions := s.buildExpressionLiterals(args)

	if len(expressions) == 0 {
		return goqu.L("0")
	}

	if len(expressions) == 1 {
		return expressions[0]
	}

	sql := "(?"
	for i := 1; i < len(expressions); i++ {
		sql += separator + "?"
	}
	sql += ")"

	return goqu.L(sql, expressionLiteralsToArgs(expressions)...)
}

func (s RankingDb) buildFunctionLiteral(functionName string, args []ranking.Expression) exp.LiteralExpression {
	expressions := s.buildExpressionLiterals(args)

	if len(expressions) == 0 {
		return goqu.L("0")
	}

	sql := "(" + functionName + "(?"
	for i := 1; i < len(expressions); i++ {
		sql += ", ?"
	}
	sql += "))"

	return goqu.L(sql, expressionLiteralsToArgs(expressions)...)
}

func (s RankingDb) buildDivideLiteral(args []ranking.Expression) exp.LiteralExpression {
	numerator := s.BuildExpressionLiteral(args[0])
	denominator := s.BuildExpressionLiteral(args[1])

	return goqu.L(
		"(COALESCE((? / NULLIF(?, 0)), 0))",
		numerator,
		denominator,
	)
}

func (s RankingDb) buildPowerLiteral(args []ranking.Expression) exp.LiteralExpression {
	base := s.BuildExpressionLiteral(args[0])
	exponent := s.BuildExpressionLiteral(args[1])

	return goqu.L(
		`(CASE
			WHEN ? = 0 AND ? < 0 THEN 0
			WHEN ? < 0 AND ? != FLOOR(?) THEN 0
			ELSE POWER(?, ?)
		END)`,
		base,
		exponent,
		base,
		exponent,
		exponent,
		base,
		exponent,
	)
}

func (s RankingDb) buildExpressionLiterals(args []ranking.Expression) []exp.LiteralExpression {
	expressions := make([]exp.LiteralExpression, 0, len(args))

	for _, arg := range args {
		expressions = append(expressions, s.BuildExpressionLiteral(arg))
	}

	return expressions
}

func expressionLiteralsToArgs(expressions []exp.LiteralExpression) []any {
	args := make([]any, 0, len(expressions))

	for _, expression := range expressions {
		args = append(args, expression)
	}

	return args
}

func (s RankingDb) statNamesForFormula(formula ranking.Formula) []string {
	return formula.StatNames()
}

func (s RankingDb) statNamesForBoard(board leaderboard.Board) []string {
	return s.statNamesForBoardAndFilter(board, nil)
}

func (s RankingDb) statNamesForBoardAndFilter(board leaderboard.Board, filter *filter.Filter) []string {
	seen := map[string]bool{}
	names := make([]string, 0)

	add := func(name string) {
		if seen[name] {
			return
		}

		seen[name] = true
		names = append(names, name)
	}

	formula := board.Formula()
	for _, name := range formula.StatNames() {
		add(name)
	}

	for _, column := range board.Columns() {
		if column.IsStat() {
			add(column.Name().String())
		}
	}

	if filter != nil {
		for _, statFilter := range filter.StatFilters {
			add(statFilter.Name)
		}
	}

	return names
}

func scanRankingDto(columns []leaderboard.Column) func(row pgx.CollectableRow) (leaderboard.RankingDto, error) {
	return func(row pgx.CollectableRow) (leaderboard.RankingDto, error) {
		fields := row.FieldDescriptions()

		values, err := row.Values()
		if err != nil {
			return leaderboard.RankingDto{}, err
		}

		dto := leaderboard.RankingDto{
			Columns: []leaderboard.RankingColumnDto{},
		}

		columnIndex := 0

		for i, field := range fields {
			name := field.Name
			value := values[i]

			switch name {
			case "player_id":
				dto.PlayerId, err = uuidFromDbValue(value)
				if err != nil {
					return leaderboard.RankingDto{}, err
				}
			case "player_name":
				dto.PlayerName, err = stringFromDbValue(value)
				if err != nil {
					return leaderboard.RankingDto{}, err
				}
			case "leaderboard_rank":
				dto.Rank, err = intFromDbValue(value)
				if err != nil {
					return leaderboard.RankingDto{}, err
				}
			case "player_count":
				dto.PlayerCount, err = intFromDbValue(value)
				if err != nil {
					return leaderboard.RankingDto{}, err
				}
			case "rank_score":
				dto.RankScore, err = float64FromDbValue(value)
				if err != nil {
					return leaderboard.RankingDto{}, err
				}
			default:
				column := columns[columnIndex]
				columnIndex++

				dto.Columns = append(dto.Columns, leaderboard.RankingColumnDto{
					ColumnType: column.MetricType().String(),
					Name:       column.Label().String(),
					Value:      value,
				})
			}
		}

		return dto, nil
	}
}

func uuidFromDbValue(value any) (uuid.UUID, error) {
	switch v := value.(type) {
	case uuid.UUID:
		return v, nil
	case [16]byte:
		return uuid.UUID(v), nil
	case string:
		return uuid.Parse(v)
	case []byte:
		return uuid.Parse(string(v))
	default:
		return uuid.Nil, fmt.Errorf("cannot scan uuid from type %T value %#v", value, value)
	}
}

func stringFromDbValue(value any) (string, error) {
	switch v := value.(type) {
	case string:
		return v, nil
	case []byte:
		return string(v), nil
	default:
		return "", fmt.Errorf("cannot scan string from type %T value %#v", value, value)
	}
}

func intFromDbValue(value any) (int, error) {
	switch v := value.(type) {
	case int:
		return v, nil
	case int32:
		return int(v), nil
	case int64:
		return int(v), nil
	case string:
		return strconv.Atoi(v)
	case []byte:
		return strconv.Atoi(string(v))
	default:
		return 0, fmt.Errorf("cannot scan int from type %T value %#v", value, value)
	}
}

func float64FromDbValue(value any) (float64, error) {
	switch v := value.(type) {
	case float64:
		return v, nil
	case float32:
		return float64(v), nil
	case int:
		return float64(v), nil
	case int32:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case pgtype.Numeric:
		f, err := v.Float64Value()
		if err != nil {
			return 0, err
		}

		return f.Float64, nil
	case string:
		return strconv.ParseFloat(v, 64)
	case []byte:
		return strconv.ParseFloat(string(v), 64)
	default:
		return 0, fmt.Errorf("cannot scan float64 from type %T value %#v", value, value)
	}
}

func (d RankingDb) useTenantTokens(sql string) string {
	replacer := strings.NewReplacer(
		`"player_stat_event"`, `{{player_stat_event}}`,
		`"player_attribute_value"`, `{{player_attribute_value}}`,
		`"attribute_option"`, `{{attribute_option}}`,
		`"attribute"`, `{{attribute}}`,
		`"player"`, `{{player}}`,
		`"stat"`, `{{stat}}`,
	)

	return replacer.Replace(sql)
}
