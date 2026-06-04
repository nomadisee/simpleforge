package query

import (
	"context"
	"errors"
	"testing"

	"simpleforge/domain/generic"
	"simpleforge/domain/metric"

	"github.com/google/uuid"
)

type fakeAttributeByNameRepo struct {
	gotName   generic.Name
	attribute metric.Attribute
	err       error
}

func (r *fakeAttributeByNameRepo) GetAttributeByName(_ context.Context, name generic.Name) (metric.Attribute, error) {
	r.gotName = name
	if r.err != nil {
		return metric.Attribute{}, r.err
	}
	return r.attribute, nil
}

func mustQueryAttribute(t *testing.T) metric.Attribute {
	t.Helper()

	attribute, err := metric.NewAttribute(metric.AttributeDto{
		Name: "region",
		Options: []metric.AttributeOptionDto{
			{Name: "US", Ordering: 1, IsDefault: true},
			{Name: "UK", Ordering: 2},
		},
	})
	if err != nil {
		t.Fatalf("metric.NewAttribute() error = %v", err)
	}

	return attribute
}

func TestGetAttributeQueryExecute(t *testing.T) {
	t.Run("valid name returns attribute output", func(t *testing.T) {
		attribute := mustQueryAttribute(t)
		repo := &fakeAttributeByNameRepo{attribute: attribute}
		q := NewAttributeQuery(repo)

		output, err := q.Execute(context.Background(), GetAttributeByNameInput{Name: "region"})
		if err != nil {
			t.Fatalf("Execute() error = %v", err)
		}

		if repo.gotName != "region" {
			t.Fatalf("repo name = %q, want region", repo.gotName)
		}

		if output.Id != attribute.Id().UUID() || output.Name != attribute.Name().String() {
			t.Fatalf("output = %+v, want id/name from attribute", output)
		}

		if len(output.Options) != 2 {
			t.Fatalf("len(output.Options) = %d, want 2", len(output.Options))
		}

		if output.Options[0].Name != "US" || !output.Options[0].IsDefault {
			t.Fatalf("output.Options[0] = %+v, want default US", output.Options[0])
		}
	})

	t.Run("repo error propagates", func(t *testing.T) {
		wantErr := errors.New("filter failed")
		repo := &fakeAttributeByNameRepo{err: wantErr}
		q := NewAttributeQuery(repo)

		_, err := q.Execute(context.Background(), GetAttributeByNameInput{Name: "region"})
		if !errors.Is(err, wantErr) {
			t.Fatalf("Execute() error = %v, want %v", err, wantErr)
		}
	})

	_ = uuid.Nil
}
