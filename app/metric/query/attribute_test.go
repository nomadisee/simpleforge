package query

import (
	"context"
	"errors"
	"simpleforge/domain/generic"
	"simpleforge/domain/metric"
	"testing"
)

type attributeRepoFake struct {
	got   generic.Name
	ret   metric.Attribute
	err   error
	calls int
}

func (f *attributeRepoFake) GetAttributeByName(ctx context.Context, name generic.Name) (metric.Attribute, error) {
	f.calls++
	f.got = name
	return f.ret, f.err
}
func TestAttributeQueryExecuteMapsAttributeWithOptions(t *testing.T) {
	attr, err := metric.NewAttribute(metric.AttributeDto{Name: "class", Options: []metric.AttributeOptionDto{{Name: "mage", Ordering: 1}, {Name: "rogue", Ordering: 2}}})
	if err != nil {
		t.Fatal(err)
	}
	repo := &attributeRepoFake{ret: attr}
	out, err := NewAttributeQuery(repo).Execute(context.Background(), GetAttributeByNameInput{Name: "class"})
	if err != nil {
		t.Fatal(err)
	}
	if repo.calls != 1 || repo.got.String() != "class" {
		t.Fatalf("repo args wrong")
	}
	if out.Name != "class" || len(out.Options) != 2 || out.Options[0].Name != "mage" || out.Options[1].Ordering != 2 {
		t.Fatalf("out=%+v", out)
	}
}
func TestAttributeQueryExecutePropagatesRepoError(t *testing.T) {
	want := errors.New("missing")
	repo := &attributeRepoFake{err: want}
	_, err := NewAttributeQuery(repo).Execute(context.Background(), GetAttributeByNameInput{Name: "class"})
	if !errors.Is(err, want) {
		t.Fatalf("got %v want %v", err, want)
	}
}
