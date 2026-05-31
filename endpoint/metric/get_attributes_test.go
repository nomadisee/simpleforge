package metric

import (
	"context"
	"errors"
	"testing"

	"simpleforge/app/metric/query"
	"simpleforge/locallib/localendpoint"

	"github.com/google/uuid"
)

type fakeGetAttributesQuery struct {
	called bool
	output query.GetAttributesOutput
	err    error
}

func (q *fakeGetAttributesQuery) Execute(_ context.Context) (query.GetAttributesOutput, error) {
	q.called = true
	if q.err != nil {
		return query.GetAttributesOutput{}, q.err
	}
	return q.output, nil
}

func TestGetAttributes(t *testing.T) {
	t.Run("calls query and maps response", func(t *testing.T) {
		attributeID := uuid.New()
		optionID := uuid.New()
		getQuery := &fakeGetAttributesQuery{
			output: query.GetAttributesOutput{
				Attributes: []query.GetAttributeByIdOutput{
					{
						Id:   attributeID,
						Name: "region",
						Options: []query.GetAttributeOptionOutput{
							{Id: optionID, Name: "US", Ordering: 1, IsDefault: true},
						},
					},
				},
			},
		}

		config := NewGetAttributes(getQuery).(localendpoint.HandlerConfig[any, GetAttributesResponse])

		response, err := config.Handler(context.Background(), nil)
		if err != nil {
			t.Fatalf("Handler() error = %v", err)
		}

		if !getQuery.called {
			t.Fatal("query was not called")
		}

		if len(response.Attributes) != 1 {
			t.Fatalf("len(response.Attributes) = %d, want 1", len(response.Attributes))
		}

		if response.Attributes[0].Id != attributeID || response.Attributes[0].Name != "region" {
			t.Fatalf("response.Attributes[0] = %+v, want region %v", response.Attributes[0], attributeID)
		}

		if len(response.Attributes[0].Options) != 1 || response.Attributes[0].Options[0].Id != optionID {
			t.Fatalf("response.Attributes[0].Options = %+v, want option %v", response.Attributes[0].Options, optionID)
		}
	})

	t.Run("query error propagates", func(t *testing.T) {
		wantErr := errors.New("query failed")
		getQuery := &fakeGetAttributesQuery{err: wantErr}
		config := NewGetAttributes(getQuery).(localendpoint.HandlerConfig[any, GetAttributesResponse])

		_, err := config.Handler(context.Background(), nil)
		if !errors.Is(err, wantErr) {
			t.Fatalf("Handler() error = %v, want %v", err, wantErr)
		}
	})
}
