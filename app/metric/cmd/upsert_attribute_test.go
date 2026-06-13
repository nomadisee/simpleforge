package cmd

import (
	"context"
	"errors"
	"testing"

	"simpleforge/domain/metric"
)

type fakeAttributeRepo struct {
	inserted []metric.Attribute
	err      error
}

func (r *fakeAttributeRepo) UpsertAttribute(_ context.Context, attribute metric.Attribute) (metric.Attribute, error) {
	r.inserted = append(r.inserted, attribute)
	if r.err != nil {
		return metric.Attribute{}, r.err
	}
	return attribute, nil
}

func validCreateAttributeInput() CreateAttributeInput {
	return CreateAttributeInput{
		Name: "ranks",
		Options: []CreateAttributeOptionInput{
			{Name: "gold", Ordering: 1},
			{Name: "unranked", Ordering: 2, IsDefault: true},
		},
	}
}

func TestCreateAttributeCmdExecute(t *testing.T) {
	t.Run("valid input calls repo and returns created attribute", func(t *testing.T) {
		repo := &fakeAttributeRepo{}
		command := NewCreateAttributeCmd(repo)

		output, err := command.Execute(context.Background(), validCreateAttributeInput())
		if err != nil {
			t.Fatalf("Execute() error = %v", err)
		}

		if len(repo.inserted) != 1 {
			t.Fatalf("repo insert count = %d, want 1", len(repo.inserted))
		}

		if output.Id != repo.inserted[0].Id().UUID() {
			t.Fatalf("output.Id = %v, want inserted id %v", output.Id, repo.inserted[0].Id().UUID())
		}

		if output.Name != "ranks" {
			t.Fatalf("output.Name = %q, want ranks", output.Name)
		}

		if len(output.Options) != 2 {
			t.Fatalf("len(output.Options) = %d, want 2", len(output.Options))
		}

		if output.Options[1].Name != "unranked" || !output.Options[1].IsDefault {
			t.Fatalf("output.Options[1] = %+v, want default unranked", output.Options[1])
		}
	})

	t.Run("repo error is propagated", func(t *testing.T) {
		wantErr := errors.New("insert failed")
		repo := &fakeAttributeRepo{err: wantErr}
		command := NewCreateAttributeCmd(repo)

		_, err := command.Execute(context.Background(), validCreateAttributeInput())
		if !errors.Is(err, wantErr) {
			t.Fatalf("Execute() error = %v, want %v", err, wantErr)
		}
	})

	t.Run("invalid input does not call repo", func(t *testing.T) {
		repo := &fakeAttributeRepo{}
		command := NewCreateAttributeCmd(repo)
		input := validCreateAttributeInput()
		input.Options = nil

		_, err := command.Execute(context.Background(), input)
		if err == nil {
			t.Fatal("Execute() error = nil, want error")
		}

		if len(repo.inserted) != 0 {
			t.Fatalf("repo insert count = %d, want 0", len(repo.inserted))
		}
	})
}
