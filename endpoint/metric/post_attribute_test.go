package metric

import (
	"context"
	"errors"
	"testing"

	"simpleforge/app/metric/cmd"
	"simpleforge/locallib/localendpoint"

	"github.com/google/uuid"
)

type fakeCreateAttributeCommand struct {
	gotInput cmd.CreateAttributeInput
	output   cmd.CreateAttributeOutput
	err      error
}

func (c *fakeCreateAttributeCommand) Execute(_ context.Context, input cmd.CreateAttributeInput) (cmd.CreateAttributeOutput, error) {
	c.gotInput = input
	if c.err != nil {
		return cmd.CreateAttributeOutput{}, c.err
	}
	return c.output, nil
}

func TestPostAttribute(t *testing.T) {
	t.Run("valid request calls command and maps response", func(t *testing.T) {
		attributeID := uuid.New()
		optionID := uuid.New()
		command := &fakeCreateAttributeCommand{
			output: cmd.CreateAttributeOutput{
				Id:   attributeID,
				Name: "region",
				Options: []cmd.CreateAttributeOptionOutput{
					{OptionId: optionID, Name: "US", Ordering: 1, IsDefault: true},
				},
			},
		}

		config := NewPostAttribute(command).(localendpoint.HandlerConfig[PostAttributeRequest, PostAttributeResponse])

		response, err := config.Handler(context.Background(), PostAttributeRequest{
			Name: "region",
			Options: []PostAttributeOptionRequest{
				{Name: "US", Ordering: 1, IsDefault: true},
			},
		})
		if err != nil {
			t.Fatalf("Handler() error = %v", err)
		}

		if command.gotInput.Name != "region" || len(command.gotInput.Options) != 1 {
			t.Fatalf("command input = %+v, want region with one option", command.gotInput)
		}

		if response.Id != attributeID || response.Name != "region" {
			t.Fatalf("response = %+v, want id %v name region", response, attributeID)
		}

		if len(response.Options) != 1 || response.Options[0].Id != optionID || !response.Options[0].IsDefault {
			t.Fatalf("response.Options = %+v, want default option %v", response.Options, optionID)
		}
	})

	t.Run("command error propagates", func(t *testing.T) {
		wantErr := errors.New("command failed")
		command := &fakeCreateAttributeCommand{err: wantErr}
		config := NewPostAttribute(command).(localendpoint.HandlerConfig[PostAttributeRequest, PostAttributeResponse])

		_, err := config.Handler(context.Background(), PostAttributeRequest{})
		if !errors.Is(err, wantErr) {
			t.Fatalf("Handler() error = %v, want %v", err, wantErr)
		}
	})
}
