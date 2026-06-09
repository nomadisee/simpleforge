package db

import (
	"simpleforge/domain/ranking"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
)

type LeaderboardRankService struct {
	dialect goqu.DialectWrapper
}

func NewLeaderboardRankService() LeaderboardRankService {
	dialect := goqu.Dialect("postgres")
	return LeaderboardRankService{dialect: dialect}
}

func (s LeaderboardRankService) BuildFactorLiteral(factor ranking.Factor) exp.LiteralExpression {
	stat := goqu.L(
		"COALESCE(SUM(CASE WHEN s.name = ? THEN pse.value END), 0)",
		factor.Stat(),
	)

	return goqu.L(
		"? * POWER(?, ?)",
		factor.Coefficient(),
		stat,
		factor.Exponent(),
	)
}

func (s LeaderboardRankService) BuildTermLiteral(term ranking.Term) exp.LiteralExpression {
	factors := make([]exp.LiteralExpression, 0, len(term.Factors()))

	for _, factor := range term.Factors() {
		factors = append(factors, s.BuildFactorLiteral(factor))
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

func (s LeaderboardRankService) BuildFormulaLiteral(formula ranking.Formula) exp.LiteralExpression {
	terms := make([]exp.LiteralExpression, 0, len(formula.Terms()))

	for _, term := range formula.Terms() {
		terms = append(terms, s.BuildTermLiteral(term))
	}

	if len(terms) == 1 {
		return terms[0]
	}

	add := "?"
	for i := 1; i < len(terms); i++ {
		add += " + ?"
	}

	args := make([]any, 0, len(terms))
	for _, factor := range terms {
		args = append(args, factor)
	}

	return goqu.L(add, args...)
}
