package query

import (
	"context"
	"errors"
	"testing"

	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"simpleforge/domain/player"
	"simpleforge/locallib/localctx"
	"simpleforge/locallib/localerr"

	"github.com/google/uuid"
)

type fakeQueryAttributeByNameRepo struct {
	gotName   generic.Name
	attribute metric.Attribute
	err       error
}

func (r *fakeQueryAttributeByNameRepo) GetAttributeByName(_ context.Context, name generic.Name) (metric.Attribute, error) {
	r.gotName = name
	if r.err != nil {
		return metric.Attribute{}, r.err
	}
	return r.attribute, nil
}

type fakeAttributeValueRepo struct {
	gotPlayerId    player.PlayerId
	gotAttributeId metric.AttributeId
	attributeValue player.AttributeValue
	err            error
}

func (r *fakeAttributeValueRepo) GetAttributeValue(_ context.Context, playerId player.PlayerId, attributeId metric.AttributeId) (player.AttributeValue, error) {
	r.gotPlayerId = playerId
	r.gotAttributeId = attributeId
	if r.err != nil {
		return player.AttributeValue{}, r.err
	}
	return r.attributeValue, nil
}

type fakeAttributeValuesRepo struct {
	gotPlayerId     player.PlayerId
	attributeValues []player.AttributeValue
	err             error
}

func (r *fakeAttributeValuesRepo) GetAttributeValues(_ context.Context, playerId player.PlayerId) ([]player.AttributeValue, error) {
	r.gotPlayerId = playerId
	if r.err != nil {
		return nil, r.err
	}
	return r.attributeValues, nil
}

func mustQueryPlayerAttribute(t *testing.T) metric.Attribute {
	t.Helper()

	attribute, err := metric.NewAttribute(metric.AttributeDto{
		Name: "class",
		Options: []metric.AttributeOptionDto{
			{Name: "warrior", Ordering: 1, IsDefault: true},
			{Name: "mage", Ordering: 2},
		},
	})
	if err != nil {
		t.Fatalf("metric.NewAttribute() error = %v", err)
	}

	return attribute
}

func mustQueryAttributeValue(t *testing.T, playerId uuid.UUID, attribute metric.Attribute, option metric.AttributeOption) player.AttributeValue {
	t.Helper()

	attributeValue, err := player.NewAttributeValue(player.NewAttributeValueDto{PlayerId: playerId, Attribute: attribute, Option: option})
	if err != nil {
		t.Fatalf("player.NewAttributeValue() error = %v", err)
	}

	return attributeValue
}

func queryTxContext() context.Context {
	return localctx.WithTxRunner(context.Background(), func(ctx context.Context, fn func(context.Context) error) error {
		return fn(ctx)
	})
}

func TestGetAttributeValueQueryExecute(t *testing.T) {
	playerId := uuid.New()

	tests := []struct {
		name             string
		input            GetAttributeValueInput
		attributeRepoErr error
		valueRepoErr     error
		useUnknownOption bool
		wantErr          bool
		wantNotFound     bool
	}{
		{name: "valid input returns attribute value", input: GetAttributeValueInput{PlayerId: playerId, AttributeName: "class"}},
		{name: "attribute repo error propagates", input: GetAttributeValueInput{PlayerId: playerId, AttributeName: "class"}, attributeRepoErr: errors.New("lookup failed"), wantErr: true},
		{name: "value repo error propagates", input: GetAttributeValueInput{PlayerId: playerId, AttributeName: "class"}, valueRepoErr: errors.New("lookup value failed"), wantErr: true},
		{name: "option outside attribute returns not found", input: GetAttributeValueInput{PlayerId: playerId, AttributeName: "class"}, useUnknownOption: true, wantErr: true, wantNotFound: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attribute := mustQueryPlayerAttribute(t)
			option := attribute.Options()[1]
			valueAttribute := attribute
			if tt.useUnknownOption {
				valueAttribute = mustQueryPlayerAttribute(t)
				option = valueAttribute.Options()[1]
			}

			attributeRepo := &fakeQueryAttributeByNameRepo{attribute: attribute, err: tt.attributeRepoErr}
			valueRepo := &fakeAttributeValueRepo{attributeValue: mustQueryAttributeValue(t, playerId, valueAttribute, option), err: tt.valueRepoErr}
			q := NewGetAttributeValueQuery(attributeRepo, valueRepo)

			output, err := q.Execute(queryTxContext(), tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Execute() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.attributeRepoErr != nil && !errors.Is(err, tt.attributeRepoErr) {
				t.Fatalf("Execute() error = %v, want %v", err, tt.attributeRepoErr)
			}

			if tt.valueRepoErr != nil && !errors.Is(err, tt.valueRepoErr) {
				t.Fatalf("Execute() error = %v, want %v", err, tt.valueRepoErr)
			}

			if tt.wantNotFound && !localerr.Is(err, localerr.KindNotFound) {
				t.Fatalf("Execute() error kind = %v, want not found", err)
			}

			if attributeRepo.gotName != generic.Name(tt.input.AttributeName) {
				t.Fatalf("attribute repo name = %q, want %q", attributeRepo.gotName, tt.input.AttributeName)
			}

			if tt.wantErr {
				return
			}

			if valueRepo.gotPlayerId.UUID() != playerId || valueRepo.gotAttributeId != attribute.Id() {
				t.Fatalf("value repo args = (%v, %v), want (%v, %v)", valueRepo.gotPlayerId.UUID(), valueRepo.gotAttributeId, playerId, attribute.Id())
			}

			if output.PlayerId != playerId || output.AttributeName != "class" || output.AttributeOptionName != "mage" {
				t.Fatalf("output = %+v, want class/mage attribute value", output)
			}
		})
	}
}

func TestGetAttributeValueQueryExecuteMissingTxRunner(t *testing.T) {
	attribute := mustQueryPlayerAttribute(t)
	valueRepo := &fakeAttributeValueRepo{attributeValue: mustQueryAttributeValue(t, uuid.New(), attribute, attribute.Options()[0])}
	q := NewGetAttributeValueQuery(&fakeQueryAttributeByNameRepo{attribute: attribute}, valueRepo)

	_, err := q.Execute(context.Background(), GetAttributeValueInput{PlayerId: uuid.New(), AttributeName: "class"})
	if !errors.Is(err, localctx.ErrMissingTxRunner) {
		t.Fatalf("Execute() error = %v, want missing tx runner", err)
	}
}

func TestGetAttributeValuesQueryExecute(t *testing.T) {
	playerId := uuid.New()
	attribute := mustQueryPlayerAttribute(t)
	attributeValue := mustQueryAttributeValue(t, playerId, attribute, attribute.Options()[0])

	tests := []struct {
		name            string
		attributeValues []player.AttributeValue
		repoErr         error
		wantErr         bool
	}{
		{name: "returns empty list"},
		{name: "returns multiple values", attributeValues: []player.AttributeValue{attributeValue}},
		{name: "repo error propagates", repoErr: errors.New("list failed"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeAttributeValuesRepo{attributeValues: tt.attributeValues, err: tt.repoErr}
			q := NewGetAttributeValuesQuery(repo)

			output, err := q.Execute(context.Background(), GetAttributeValuesInput{PlayerId: playerId})
			if (err != nil) != tt.wantErr {
				t.Fatalf("Execute() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.repoErr != nil && !errors.Is(err, tt.repoErr) {
				t.Fatalf("Execute() error = %v, want %v", err, tt.repoErr)
			}

			if repo.gotPlayerId.UUID() != playerId {
				t.Fatalf("repo player id = %v, want %v", repo.gotPlayerId.UUID(), playerId)
			}

			if tt.wantErr {
				return
			}

			if output.PlayerId != playerId || len(output.AttributeValues) != len(tt.attributeValues) {
				t.Fatalf("output = %+v, want player id and %d values", output, len(tt.attributeValues))
			}

			if len(output.AttributeValues) == 1 {
				got := output.AttributeValues[0]
				if got.AttributeName != "class" || got.AttributeOptionName != "warrior" {
					t.Fatalf("output.AttributeValues[0] = %+v, want class/warrior", got)
				}
			}
		})
	}
}
