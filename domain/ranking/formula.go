package ranking

import (
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/locallib/localerr"
)

const (
	maxFormulaDepth = 12
	maxFormulaNodes = 100
)

type NewFormulaDto struct {
	Root NewExpressionDto
}

type FormulaDto struct {
	Root ExpressionDto
}

func (dto NewFormulaDto) StatNames() []string {
	expression, err := newExpression(dto.Root)
	if err != nil {
		return nil
	}

	return expression.StatNames()
}

type Formula struct {
	root Expression
}

func NewFormula(dto NewFormulaDto, statsByName map[string]metric.Stat) (Formula, error) {
	if statsByName == nil {
		return Formula{}, localerr.Validation("ranking formula requires stat name", "use a name that is neither spaces nor \"\"")
	}

	root, err := newExpression(dto.Root)
	if err != nil {
		return Formula{}, err
	}

	formula := Formula{root: root}
	if err := formula.Validate(statsByName); err != nil {
		return Formula{}, err
	}

	return formula, nil
}

func (f *Formula) RenameStat(oldName generic.Name, newName generic.Name) {
	f.root.ReplaceStat(Stat(oldName), Stat(newName))
}

func (f *Formula) Root() Expression {
	return f.root
}

func (f *Formula) Stats() []Stat {
	return f.root.Stats()
}

func (f *Formula) StatNames() []string {
	return f.root.StatNames()
}

func (f *Formula) Validate(statsByName map[string]metric.Stat) error {
	if statsByName == nil {
		return localerr.Validation("ranking formula requires stat name", "use a stat name that is neither spaces nor \"\"")
	}

	if f.root.nodeCount() > maxFormulaNodes {
		return localerr.Validationf("ranking formula cannot exceed %d expressions", "do some algebra to simplify your formula", maxFormulaNodes)
	}

	return f.root.validate(statsByName)
}

func (f *Formula) Dto() FormulaDto {
	return FormulaDto{
		Root: f.root.Dto(),
	}
}

func ReconstituteFormula(dto FormulaDto) Formula {
	return Formula{
		root: ReconstituteExpression(dto.Root),
	}
}
