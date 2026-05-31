package metric

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"simpleforge/app/metric/query"
	"simpleforge/locallib/localendpoint"

	"github.com/google/uuid"
)

type fakeGetAttributeQuery struct {
	gotInput query.GetAttributeByIdInput
	output   query.GetAttributeByIdOutput
	err      error
}

func (q *fakeGetAttributeQuery) Execute(_ context.Context, input query.GetAttributeByIdInput) (query.GetAttributeByIdOutput, error) {
	q.gotInput = input
	if q.err != nil {
		return query.GetAttributeByIdOutput{}, q.err
	}
	return q.output, nil
}

func TestGetAttribute(t *testing.T) {
	t.Run("valid path variable calls query and maps response", func(t *testing.T) {
		attributeID := uuid.New()
		optionID := uuid.New()
		getQuery := &fakeGetAttributeQuery{
			output: query.GetAttributeByIdOutput{
				Id:   attributeID,
				Name: "region",
				Options: []query.GetAttributeOptionOutput{
					{Id: optionID, Name: "US", Ordering: 1, IsDefault: true},
				},
			},
		}

		config := NewGetAttributeById(getQuery).(localendpoint.HandlerConfig[*http.Request, GetAttributeByIdResponse])
		req := httptest.NewRequest(http.MethodGet, "/tenant/acme/attribute/"+attributeID.String(), nil)
		req.SetPathValue(localendpoint.AttributeId, attributeID.String())

		response, err := config.Handler(context.Background(), req)
		if err != nil {
			t.Fatalf("Handler() error = %v", err)
		}

		if getQuery.gotInput.Id != attributeID {
			t.Fatalf("query input id = %v, want %v", getQuery.gotInput.Id, attributeID)
		}

		if response.Id != attributeID || response.Name != "region" {
			t.Fatalf("response = %+v, want id %v name region", response, attributeID)
		}

		if len(response.Options) != 1 || response.Options[0].Id != optionID || !response.Options[0].IsDefault {
			t.Fatalf("response.Options = %+v, want default option %v", response.Options, optionID)
		}
	})

	t.Run("bad uuid path variable returns error before query", func(t *testing.T) {
		getQuery := &fakeGetAttributeQuery{}
		config := NewGetAttributeById(getQuery).(localendpoint.HandlerConfig[*http.Request, GetAttributeByIdResponse])
		req := httptest.NewRequest(http.MethodGet, "/tenant/acme/attribute/nope", nil)
		req.SetPathValue(localendpoint.AttributeId, "nope")

		_, err := config.Handler(context.Background(), req)
		if err == nil {
			t.Fatal("Handler() error = nil, want error")
		}

		if getQuery.gotInput.Id != uuid.Nil {
			t.Fatalf("query was called with id %v, want zero value", getQuery.gotInput.Id)
		}
	})

	t.Run("query error propagates", func(t *testing.T) {
		attributeID := uuid.New()
		wantErr := errors.New("query failed")
		getQuery := &fakeGetAttributeQuery{err: wantErr}
		config := NewGetAttributeById(getQuery).(localendpoint.HandlerConfig[*http.Request, GetAttributeByIdResponse])
		req := httptest.NewRequest(http.MethodGet, "/tenant/acme/attribute/"+attributeID.String(), nil)
		req.SetPathValue(localendpoint.AttributeId, attributeID.String())

		_, err := config.Handler(context.Background(), req)
		if !errors.Is(err, wantErr) {
			t.Fatalf("Handler() error = %v, want %v", err, wantErr)
		}
	})
}
