package ranking

import (
	"simpleforge/domain/metric"
	"testing"
)

func mustRankingStat(t *testing.T, name string) metric.Stat {
	t.Helper()

	min := 0.0
	max := 100.0
	stat, err := metric.NewStat(metric.NewStatDto{Name: name, MinValue: &min, MaxValue: &max})
	if err != nil {
		t.Fatalf("metric.NewStat() error = %v", err)
	}

	return stat
}

func TestNewFactor(t *testing.T) {
	stat := mustRankingStat(t, "damage")
	coefficient := 2.0
	exponent := 3.0

	tests := []struct {
		name            string
		dto             NewFactorDto
		wantCoefficient float64
		wantExponent    float64
	}{
		{
			name: "defaults coefficient and exponent",
			dto: NewFactorDto{
				Stat: stat,
			},
			wantCoefficient: 1,
			wantExponent:    1,
		},
		{
			name: "uses explicit coefficient and exponent",
			dto: NewFactorDto{
				Coefficient: &coefficient,
				Stat:        stat,
				Exponent:    &exponent,
			},
			wantCoefficient: coefficient,
			wantExponent:    exponent,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			factor := NewFactor(tt.dto)
			dto := factor.Dto()

			if dto.Coefficient != tt.wantCoefficient {
				t.Fatalf("Coefficient = %v, want %v", dto.Coefficient, tt.wantCoefficient)
			}

			if dto.Exponent != tt.wantExponent {
				t.Fatalf("Exponent = %v, want %v", dto.Exponent, tt.wantExponent)
			}

			if dto.Stat.Id() != stat.Id() {
				t.Fatalf("Stat.Id() = %v, want %v", dto.Stat.Id(), stat.Id())
			}
		})
	}
}

func TestFormulaStatsRemovesDuplicates(t *testing.T) {
	damage := mustRankingStat(t, "damage")
	kills := mustRankingStat(t, "kills")

	formula := NewFormula(NewFormulaDto{Terms: []NewTermDto{
		{Factors: []NewFactorDto{{Stat: damage}, {Stat: kills}}},
		{Factors: []NewFactorDto{{Stat: damage}}},
	}})

	stats := formula.Stats()
	if len(stats) != 2 {
		t.Fatalf("len(Stats()) = %d, want 2", len(stats))
	}

	if stats[0].Id() != damage.Id() || stats[1].Id() != kills.Id() {
		t.Fatalf("Stats() = %+v, want damage then kills", stats)
	}
}

func TestReconstituteFormula(t *testing.T) {
	damage := mustRankingStat(t, "damage")
	factorDto := FactorDto{Coefficient: 2, Stat: damage, Exponent: 3}

	formula := ReconstituteFormula(FormulaDto{Terms: []TermDto{{Factors: []FactorDto{factorDto}}}})
	dto := formula.Dto()

	if len(dto.Terms) != 1 || len(dto.Terms[0].Factors) != 1 {
		t.Fatalf("formula.Dto() = %+v, want one term with one factor", dto)
	}

	got := dto.Terms[0].Factors[0]
	if got.Coefficient != factorDto.Coefficient || got.Exponent != factorDto.Exponent || got.Stat.Id() != damage.Id() {
		t.Fatalf("factor = %+v, want %+v", got, factorDto)
	}
}
