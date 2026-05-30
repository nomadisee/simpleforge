package query

import (
	"context"
	"errors"
	"testing"

	"simpleforge/domain/metric"
)

type fakeAttributesRepo struct {
	attributes []metric.Attribute
	err        error
}

func (r *fakeAttributesRepo) GetAttributes(_ context.Context) ([]metric.Attribute, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.attributes, nil
}

func TestGetAttributesQueryExecute(t *testing.T) {
	t.Run("returns empty list", func(t *testing.T) {
		repo := &fakeAttributesRepo{}
		q := NewAttributesQuery(repo)

		output, err := q.Execute(context.Background())
		if err != nil {
			t.Fatalf("Execute() error = %v", err)
		}

		if len(output.Attributes) != 0 {
			t.Fatalf("len(output.Attributes) = %d, want 0", len(output.Attributes))
		}
	})

	t.Run("returns multiple attributes with options", func(t *testing.T) {
		first := mustQueryAttribute(t)
		second, err := metric.NewAttribute(metric.AttributeDto{
			Name: "class",
			Options: []metric.AttributeOptionDto{
				{Name: "warrior", Ordering: 1, IsDefault: true},
			},
		})
		if err != nil {
			t.Fatalf("metric.NewAttribute() error = %v", err)
		}

		repo := &fakeAttributesRepo{attributes: []metric.Attribute{first, second}}
		q := NewAttributesQuery(repo)

		output, err := q.Execute(context.Background())
		if err != nil {
			t.Fatalf("Execute() error = %v", err)
		}

		if len(output.Attributes) != 2 {
			t.Fatalf("len(output.Attributes) = %d, want 2", len(output.Attributes))
		}

		if output.Attributes[0].Name != "region" || len(output.Attributes[0].Options) != 2 {
			t.Fatalf("output.Attributes[0] = %+v, want region with two options", output.Attributes[0])
		}

		if output.Attributes[1].Name != "class" || output.Attributes[1].Options[0].Name != "warrior" {
			t.Fatalf("output.Attributes[1] = %+v, want class/warrior", output.Attributes[1])
		}
	})

	t.Run("repo error propagates", func(t *testing.T) {
		wantErr := errors.New("list failed")
		repo := &fakeAttributesRepo{err: wantErr}
		q := NewAttributesQuery(repo)

		_, err := q.Execute(context.Background())
		if !errors.Is(err, wantErr) {
			t.Fatalf("Execute() error = %v, want %v", err, wantErr)
		}
	})
}
