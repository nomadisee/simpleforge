package cmdrepo

import (
	"context"
	"errors"
	"simpleforge/locallib/localerr"
	"testing"

	"simpleforge/domain/metric"
	"simpleforge/locallib/localctx"

	"github.com/jackc/pgx/v5/pgconn"
)

type fakeAttributeDb struct {
	inserted []metric.AttributeDto
	err      error
}

func (db *fakeAttributeDb) InsertAttributeWithOptions(_ context.Context, attribute metric.AttributeDto) error {
	db.inserted = append(db.inserted, attribute)
	return db.err
}

func mustCmdRepoAttribute(t *testing.T) metric.Attribute {
	t.Helper()

	attribute, err := metric.NewAttribute(metric.AttributeDto{
		Name: "ranks",
		Options: []metric.AttributeOptionDto{
			{Name: "gold", Ordering: 1},
			{Name: "unranked", Ordering: 2, IsDefault: true},
		},
	})
	if err != nil {
		t.Fatalf("metric.NewAttribute() error = %v", err)
	}

	return attribute
}

func txContext() context.Context {
	runner := func(ctx context.Context, fn func(context.Context) error) error {
		return fn(ctx)
	}
	return localctx.WithTxRunner(context.Background(), runner)
}

func TestAttributeRepoInsertAttribute(t *testing.T) {
	t.Run("inserts through db and returns same attribute", func(t *testing.T) {
		db := &fakeAttributeDb{}
		repo := NewAttributeRepo(db)
		attribute := mustCmdRepoAttribute(t)

		got, err := repo.InsertAttribute(txContext(), attribute)
		if err != nil {
			t.Fatalf("InsertAttribute() error = %v", err)
		}

		if len(db.inserted) != 1 {
			t.Fatalf("db insert count = %d, want 1", len(db.inserted))
		}

		if !got.Equals(attribute) {
			t.Fatal("InsertAttribute() did not return same attribute")
		}
	})

	t.Run("db error propagates", func(t *testing.T) {
		wantErr := errors.New("insert failed")
		db := &fakeAttributeDb{err: wantErr}
		repo := NewAttributeRepo(db)

		_, err := repo.InsertAttribute(txContext(), mustCmdRepoAttribute(t))
		if !errors.Is(err, wantErr) {
			t.Fatalf("InsertAttribute() error = %v, want %v", err, wantErr)
		}
	})

	t.Run("missing transaction runner propagates", func(t *testing.T) {
		db := &fakeAttributeDb{}
		repo := NewAttributeRepo(db)

		_, err := repo.InsertAttribute(context.Background(), mustCmdRepoAttribute(t))
		if !errors.Is(err, localctx.ErrMissingTxRunner) {
			t.Fatalf("InsertAttribute() error = %v, want %v", err, localctx.ErrMissingTxRunner)
		}
	})

	t.Run("unique violation returns gamer-friendly conflict", func(t *testing.T) {
		db := &fakeAttributeDb{
			err: &pgconn.PgError{
				Code: localerr.PostgresUniqueViolation,
			},
		}
		repo := NewAttributeRepo(db)

		_, err := repo.InsertAttribute(txContext(), mustCmdRepoAttribute(t))
		if !localerr.Is(err, localerr.KindConflict) {
			t.Fatalf("InsertAttribute() error = %v, want conflict", err)
		}

		want := `attribute name "ranks" has already been used`
		if err.Error() != want {
			t.Fatalf("InsertAttribute() error = %q, want %q", err.Error(), want)
		}
	})
}
