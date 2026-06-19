package query

import (
	"context"
	"errors"
	"simpleforge/domain/metric"
	"testing"
)

type attributesRepoFake struct {
	ret   []metric.Attribute
	err   error
	calls int
}

func (f *attributesRepoFake) GetAttributes(ctx context.Context) ([]metric.Attribute, error) {
	f.calls++
	return f.ret, f.err
}
func TestAttributesQueryExecuteMapsAllAttributes(t *testing.T) {
	attr, err := metric.NewAttribute(metric.AttributeDto{Name: "class", Options: []metric.AttributeOptionDto{{Name: "mage", Ordering: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	repo := &attributesRepoFake{ret: []metric.Attribute{attr}}
	out, err := NewAttributesQuery(repo).Execute(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if repo.calls != 1 {
		t.Fatalf("repo calls=%d", repo.calls)
	}
	if len(out.Attributes) != 1 || out.Attributes[0].Name != "class" || out.Attributes[0].Options[0].Name != "mage" {
		t.Fatalf("out=%+v", out)
	}
}
func TestAttributesQueryExecutePropagatesRepoError(t *testing.T) {
	want := errors.New("failed")
	repo := &attributesRepoFake{err: want}
	_, err := NewAttributesQuery(repo).Execute(context.Background())
	if !errors.Is(err, want) {
		t.Fatalf("got %v want %v", err, want)
	}
}
