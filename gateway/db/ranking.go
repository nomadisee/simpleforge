package db

import (
	"context"
	"fmt"
	"simpleforge/domain/leaderboard"
	"simpleforge/domain/ranking"
	"simpleforge/locallib/localdb"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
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

func (d RankingDb) GetRanking(ctx context.Context, board leaderboard.Board) error {
	ds := d.BuildSelect(board)
	sql, args, err := ds.Prepared(true).ToSQL()
	fmt.Println(sql, args)

	return err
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

	if board.Dto().LowestWins {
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
	return goqu.L(
		"COALESCE(MAX(CASE WHEN st.stat_name = ? THEN st.value END), 0)",
		column.Name().String(),
	).As(column.Name().String())
}

func (s RankingDb) BuildAttributeColumnLiteral(column leaderboard.Column) exp.AliasedExpression {
	return goqu.L(
		"MAX(CASE WHEN a.name = ? THEN ao.name END)",
		column.Name().String(),
	).As(column.Name().String())
}

func (s RankingDb) BuildFactorLiteral(factor ranking.Factor) exp.LiteralExpression {
	stat := goqu.L(
		"COALESCE(MAX(CASE WHEN st.stat_name = ? THEN st.value END), 0)",
		factor.Stat().String(),
	)

	return goqu.L(
		"? * POWER(?, ?)",
		factor.Coefficient(),
		stat,
		factor.Exponent(),
	)
}

func (s RankingDb) BuildTermLiteral(term ranking.Term) exp.LiteralExpression {
	factors := make([]exp.LiteralExpression, 0, len(term.Factors()))

	for _, factor := range term.Factors() {
		factors = append(factors, s.BuildFactorLiteral(factor))
	}

	if len(factors) == 0 {
		return goqu.L("0")
	}

	if len(factors) == 1 {
		return factors[0]
	}

	mul := "?"
	for i := 1; i < len(factors); i++ {
		mul += " * ?"
	}

	args := make([]any, 0, len(factors))
	for _, factor := range factors {
		args = append(args, factor)
	}

	return goqu.L(mul, args...)
}

func (s RankingDb) BuildFormulaLiteral(formula ranking.Formula) exp.LiteralExpression {
	terms := make([]exp.LiteralExpression, 0, len(formula.Terms()))

	for _, term := range formula.Terms() {
		terms = append(terms, s.BuildTermLiteral(term))
	}

	if len(terms) == 0 {
		return goqu.L("0")
	}

	if len(terms) == 1 {
		return terms[0]
	}

	add := "?"
	for i := 1; i < len(terms); i++ {
		add += " + ?"
	}

	args := make([]any, 0, len(terms))
	for _, term := range terms {
		args = append(args, term)
	}

	return goqu.L(add, args...)
}

func (s RankingDb) statNamesForFormula(formula ranking.Formula) []string {
	stats := formula.Stats()
	names := make([]string, 0, len(stats))

	for _, stat := range stats {
		names = append(names, stat.String())
	}

	return names
}

func (s RankingDb) statNamesForBoard(board leaderboard.Board) []string {
	seen := map[string]bool{}
	names := make([]string, 0)

	for _, stat := range board.Formula().Stats() {
		name := stat.String()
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
