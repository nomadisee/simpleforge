package cmd

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"simpleforge/domain/generic"
	player_domain "simpleforge/domain/player"
	"testing"
)

type deleteAttributeValueRepoFake struct {
	gotPlayer    player_domain.PlayerId
	gotAttribute generic.Name
	err          error
	calls        int
}

func (f *deleteAttributeValueRepoFake) DeleteAttributeValue(ctx context.Context, p player_domain.PlayerId, a generic.Name) (player_domain.PlayerId, generic.Name, error) {
	f.calls++
	f.gotPlayer = p
	f.gotAttribute = a
	return p, a, f.err
}
func TestDeleteAttributeValueCmdExecuteDeletesPlayerAttributeByName(t *testing.T) {
	id := uuid.New()
	repo := &deleteAttributeValueRepoFake{}
	out, err := NewDeleteAttributeValueCmd(repo).Execute(context.Background(), DeleteAttributeValueInput{PlayerId: id, AttributeName: "class"})
	if err != nil {
		t.Fatal(err)
	}
	if repo.calls != 1 || repo.gotPlayer.UUID() != id || repo.gotAttribute.String() != "class" {
		t.Fatalf("repo args wrong")
	}
	if out.PlayerId != id || out.AttributeName != "class" {
		t.Fatalf("out=%+v", out)
	}
}
func TestDeleteAttributeValueCmdExecutePropagatesError(t *testing.T) {
	want := errors.New("delete failed")
	repo := &deleteAttributeValueRepoFake{err: want}
	_, err := NewDeleteAttributeValueCmd(repo).Execute(context.Background(), DeleteAttributeValueInput{PlayerId: uuid.New(), AttributeName: "class"})
	if !errors.Is(err, want) {
		t.Fatalf("got %v want %v", err, want)
	}
}
