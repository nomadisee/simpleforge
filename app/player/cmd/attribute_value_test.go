package cmd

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

type fakeCmdAttributeByNameRepo struct {
	gotName   generic.Name
	attribute metric.Attribute
	err       error
}

func (r *fakeCmdAttributeByNameRepo) GetAttributeByName(_ context.Context, name generic.Name) (metric.Attribute, error) {
	r.gotName = name
	if r.err != nil {
		return metric.Attribute{}, r.err
	}
	return r.attribute, nil
}

type fakeAttributeValueInsertRepo struct {
	inserted []player.AttributeValue
	err      error
}

func (r *fakeAttributeValueInsertRepo) InsertAttributeValue(_ context.Context, attributeValue player.AttributeValue) (player.AttributeValue, error) {
	r.inserted = append(r.inserted, attributeValue)
	if r.err != nil {
		return player.AttributeValue{}, r.err
	}
	return attributeValue, nil
}

func mustCmdAttribute(t *testing.T) metric.Attribute {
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

func txContext() context.Context {
	return localctx.WithTxRunner(context.Background(), func(ctx context.Context, fn func(context.Context) error) error {
		return fn(ctx)
	})
}

func TestCreateAttributeValueCmdExecute(t *testing.T) {
	playerId := uuid.New()

	tests := []struct {
		name             string
		input            CreateAttributeValueInput
		attributeRepoErr error
		valueRepoErr     error
		wantErr          bool
		wantNotFound     bool
	}{
		{name: "valid input inserts attribute value", input: CreateAttributeValueInput{PlayerId: playerId, AttributeName: "class", OptionName: "mage"}},
		{name: "attribute repo error propagates", input: CreateAttributeValueInput{PlayerId: playerId, AttributeName: "class", OptionName: "mage"}, attributeRepoErr: errors.New("lookup failed"), wantErr: true},
		{name: "unknown option returns not found", input: CreateAttributeValueInput{PlayerId: playerId, AttributeName: "class", OptionName: "rogue"}, wantErr: true, wantNotFound: true},
		{name: "value repo error propagates", input: CreateAttributeValueInput{PlayerId: playerId, AttributeName: "class", OptionName: "mage"}, valueRepoErr: errors.New("insert failed"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attribute := mustCmdAttribute(t)
			attributeRepo := &fakeCmdAttributeByNameRepo{attribute: attribute, err: tt.attributeRepoErr}
			valueRepo := &fakeAttributeValueInsertRepo{err: tt.valueRepoErr}
			command := NewCreateAttributeValueCmd(attributeRepo, valueRepo)

			output, err := command.Execute(txContext(), tt.input)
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

			if len(valueRepo.inserted) != 1 {
				t.Fatalf("value repo insert count = %d, want 1", len(valueRepo.inserted))
			}

			if output.PlayerId != playerId || output.AttributeName != "class" || output.OptionName != "mage" {
				t.Fatalf("output = %+v, want class/mage attribute value", output)
			}
		})
	}
}

func TestCreateAttributeValueCmdExecuteMissingTxRunner(t *testing.T) {
	attributeRepo := &fakeCmdAttributeByNameRepo{attribute: mustCmdAttribute(t)}
	valueRepo := &fakeAttributeValueInsertRepo{}
	command := NewCreateAttributeValueCmd(attributeRepo, valueRepo)

	_, err := command.Execute(context.Background(), CreateAttributeValueInput{PlayerId: uuid.New(), AttributeName: "class", OptionName: "mage"})
	if !errors.Is(err, localctx.ErrMissingTxRunner) {
		t.Fatalf("Execute() error = %v, want missing tx runner", err)
	}
}
