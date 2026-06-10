package db

import (
	"context"
	"fmt"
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

const rankingStatTotalsCTE = "stat_totals"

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

func (d RankingDb) GetRankings(ctx context.Context, board leaderboard.Board) ([]leaderboard.RankingDto, error) {
	sql, args, err := d.BuildSelect(board).ToSQL()
	if err != nil {
		return nil, err
	}

	sql, err = d.qualifyRankingSQL(ctx, sql)
	if err != nil {
		return nil, err
	}

	return localdb.Query(ctx, d.db, sql, scanRankingDto(board.Columns()), args...)
}

func (s RankingDb) BuildWithStatCTE(formula ranking.Formula) *goqu.SelectDataset {
	return s.buildStatTotalsCTE(s.statNamesForFormula(formula))
}

func (s RankingDb) BuildSelect(board leaderboard.Board) *goqu.SelectDataset {
	columns := board.Columns()
	statNames := s.statNamesForBoard(board)

	selects := []any{
		goqu.I("p.id").As("player_id"),
		goqu.I("p.name").As("player_name"),
		s.BuildFormulaLiteral(board.Formula()).As("rank_score"),
	}

	for _, column := range columns {
		if column.IsStat() {
			selects = append(selects, s.BuildStatColumnLiteral(column))
			continue
		}

		if column.IsAttribute() {
			selects = append(selects, s.BuildAttributeColumnLiteral(column))
		}
	}

	ds := s.dialect.
		From(goqu.T("player").As("p")).
		With(rankingStatTotalsCTE, s.buildStatTotalsCTE(statNames)).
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
			}),
		).
		LeftJoin(
			goqu.T("attribute").As("a"),
			goqu.On(goqu.Ex{
				"a.id": goqu.I("pav.attribute_id"),
			}),
		).
		LeftJoin(
			goqu.T("attribute_option").As("ao"),
			goqu.On(goqu.Ex{
				"ao.id": goqu.I("pav.attribute_option_id"),
			}),
		).
		Select(selects...).
		GroupBy(
			goqu.I("p.id"),
			goqu.I("p.name"),
		)

	if board.LowestWins() {
		ds = ds.Order(goqu.I("rank_score").Asc())
	} else {
		ds = ds.Order(goqu.I("rank_score").Desc())
	}

	return ds
}

func (s RankingDb) buildStatTotalsCTE(statNames []string) *goqu.SelectDataset {
	ds := s.dialect.
		From(goqu.T("player_stat_event").As("pse")).
		Join(
			goqu.T("stat").As("s"),
			goqu.On(goqu.Ex{
				"s.id": goqu.I("pse.stat_id"),
			}),
		).
		Select(
			goqu.I("pse.player_id"),
			goqu.I("s.name").As("stat_name"),
			goqu.SUM(goqu.I("pse.value")).As("value"),
		).
		GroupBy(
			goqu.I("pse.player_id"),
			goqu.I("s.name"),
		)

	if len(statNames) == 0 {
		return ds
	}

	return ds.Where(goqu.Ex{
		"s.name": statNames,
	})
}

func (s RankingDb) BuildStatColumnLiteral(column leaderboard.Column) exp.AliasedExpression {
	return s.BuildStatValueLiteral(column.Name().String()).As(column.Name().String())
}

func (s RankingDb) BuildAttributeColumnLiteral(column leaderboard.Column) exp.AliasedExpression {
	return goqu.L(
		"MAX(CASE WHEN a.name = ? THEN ao.name END)",
		column.Name().String(),
	).As(column.Name().String())
}

func (s RankingDb) BuildFormulaLiteral(formula ranking.Formula) exp.LiteralExpression {
	return s.BuildExpressionLiteral(formula.Root())
}

func (s RankingDb) BuildExpressionLiteral(expression ranking.Expression) exp.LiteralExpression {
	if expression.IsStat() {
		return s.BuildStatValueLiteral(expression.Stat().String())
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

func (s RankingDb) BuildStatValueLiteral(statName string) exp.LiteralExpression {
	return goqu.L(
		"COALESCE(MAX(CASE WHEN st.stat_name = ? THEN st.value END), 0)",
		statName,
	)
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
	seen := map[string]bool{}
	names := make([]string, 0)

	for _, name := range board.Formula().StatNames() {
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}

	for _, column := range board.Columns() {
		if !column.IsStat() {
			continue
		}

		name := column.Name().String()
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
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
			case "rank_score":
				dto.RankScore, err = float64FromDbValue(value)
				if err != nil {
					return leaderboard.RankingDto{}, err
				}
			default:
				column := columns[columnIndex]
				columnIndex++

				dto.Columns = append(dto.Columns, leaderboard.RankingColumnDto{
					ColumnType: column.ColumnType().String(),
					Name:       column.Name().String(),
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
		return uuid.Nil, fmt.Errorf("cannot scan uuid from %T", value)
	}
}

func stringFromDbValue(value any) (string, error) {
	switch v := value.(type) {
	case string:
		return v, nil
	case []byte:
		return string(v), nil
	default:
		return "", fmt.Errorf("cannot scan string from %T", value)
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

func (d RankingDb) qualifyRankingSQL(ctx context.Context, sql string) (string, error) {
	schema := localdb.GetTenantSchema(ctx)
	if schema == "" {
		return "", localdb.ErrMissingTenantSchema
	}

	qualified := func(table string) string {
		return pgx.Identifier{schema, table}.Sanitize()
	}

	replacer := strings.NewReplacer(
		`"player_stat_event"`, qualified("player_stat_event"),
		`"player_attribute_value"`, qualified("player_attribute_value"),
		`"attribute_option"`, qualified("attribute_option"),
		`"attribute"`, qualified("attribute"),
		`"player"`, qualified("player"),
		`"stat"`, qualified("stat"),
	)

	return replacer.Replace(sql), nil
}
