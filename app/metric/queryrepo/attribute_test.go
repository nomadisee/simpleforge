package query

import (
	"context"
	"errors"
	"simpleforge/locallib/localslice"
	"testing"

	"simpleforge/domain/metric"
	"simpleforge/locallib/localctx"

	"github.com/google/uuid"
)

type fakeAttributeQueryDb struct {
	attributes        []metric.AttributeDto
	attributeByID     metric.AttributeDto
	optionsByID       []metric.AttributeOptionDto
	optionsByAttrID   map[uuid.UUID][]metric.AttributeOptionDto
	getAttributesErr  error
	getAttributeErr   error
	getOptionsByIDErr error
	getOptionsErr     error
}

func (db *fakeAttributeQueryDb) GetAttributes(_ context.Context) ([]metric.AttributeDto, error) {
	if db.getAttributesErr != nil {
		return nil, db.getAttributesErr
	}
	return db.attributes, nil
}

func (db *fakeAttributeQueryDb) GetAttributeByName(_ context.Context, _ string) (metric.AttributeDto, error) {
	if db.getAttributeErr != nil {
		return metric.AttributeDto{}, db.getAttributeErr
	}
	return db.attributeByID, nil
}

func (db *fakeAttributeQueryDb) GetAttributeOptionsByAttributeId(_ context.Context, _ uuid.UUID) ([]metric.AttributeOptionDto, error) {
	if db.getOptionsByIDErr != nil {
		return nil, db.getOptionsByIDErr
	}
	return db.optionsByID, nil
}

func (db *fakeAttributeQueryDb) GetAttributeOptions(_ context.Context) (map[uuid.UUID][]metric.AttributeOptionDto, error) {
	if db.getOptionsErr != nil {
		return nil, db.getOptionsErr
	}
	return db.optionsByAttrID, nil
}

func queryRepoTxContext() context.Context {
	runner := func(ctx context.Context, fn func(context.Context) error) error {
		return fn(ctx)
	}
	return localctx.WithTxRunner(context.Background(), runner)
}

func TestAttributeQueryRepoGetAttributeById(t *testing.T) {
	attributeID := uuid.New()
	optionID := uuid.New()

	t.Run("combines attribute and options", func(t *testing.T) {
		db := &fakeAttributeQueryDb{
			attributeByID: metric.AttributeDto{Id: attributeID, Name: "region"},
			optionsByID: []metric.AttributeOptionDto{
				{Id: optionID, Name: "US", Ordering: 1, IsDefault: true},
			},
		}
		repo := NewAttributeQuery(db)

		attribute, err := repo.GetAttributeByName(queryRepoTxContext(), "region")
		if err != nil {
			t.Fatalf("GetAttributeByName() error = %v", err)
		}

		if attribute.Id().UUID() != attributeID || attribute.Name().String() != "region" {
			t.Fatalf("attribute = %+v, want region with id %v", attribute.Dto(), attributeID)
		}

		if len(attribute.Options()) != 1 || attribute.Options()[0].Id().UUID() != optionID {
			t.Fatalf("attribute.Options() = %+v, want option %v", localslice.Map(
				attribute.Options(),
				func(option metric.AttributeOption) metric.AttributeOptionDto {
					return option.Dto()
				}), optionID)
		}
	})

	t.Run("attribute error propagates", func(t *testing.T) {
		wantErr := errors.New("attribute failed")
		repo := NewAttributeQuery(&fakeAttributeQueryDb{getAttributeErr: wantErr})

		_, err := repo.GetAttributeByName(queryRepoTxContext(), "region")
		if !errors.Is(err, wantErr) {
			t.Fatalf("GetAttributeByName() error = %v, want %v", err, wantErr)
		}
	})

	t.Run("option error propagates", func(t *testing.T) {
		wantErr := errors.New("options failed")
		repo := NewAttributeQuery(&fakeAttributeQueryDb{
			attributeByID:     metric.AttributeDto{Id: attributeID, Name: "region"},
			getOptionsByIDErr: wantErr,
		})

		_, err := repo.GetAttributeByName(queryRepoTxContext(), "region")
		if !errors.Is(err, wantErr) {
			t.Fatalf("GetAttributeByName() error = %v, want %v", err, wantErr)
		}
	})
}

func TestAttributeQueryRepoGetAttributeByName(t *testing.T) {
	firstID := uuid.New()
	secondID := uuid.New()

	t.Run("combines attributes with option map", func(t *testing.T) {
		db := &fakeAttributeQueryDb{
			attributes: []metric.AttributeDto{
				{Id: firstID, Name: "region"},
				{Id: secondID, Name: "class"},
			},
			optionsByAttrID: map[uuid.UUID][]metric.AttributeOptionDto{
				firstID:  {{Name: "US", Ordering: 1, IsDefault: true}},
				secondID: {{Name: "warrior", Ordering: 1, IsDefault: true}},
			},
		}
		repo := NewAttributeQuery(db)

		attributes, err := repo.GetAttributes(queryRepoTxContext())
		if err != nil {
			t.Fatalf("GetAttributes() error = %v", err)
		}

		if len(attributes) != 2 {
			t.Fatalf("len(attributes) = %d, want 2", len(attributes))
		}

		if attributes[0].Name().String() != "region" || attributes[0].Options()[0].Name().String() != "US" {
			t.Fatalf("attributes[0] = %+v, want region/US", attributes[0].Dto())
		}
	})

	t.Run("missing options for attribute returns error", func(t *testing.T) {
		repo := NewAttributeQuery(&fakeAttributeQueryDb{
			attributes:      []metric.AttributeDto{{Id: firstID, Name: "region"}},
			optionsByAttrID: map[uuid.UUID][]metric.AttributeOptionDto{},
		})

		_, err := repo.GetAttributes(queryRepoTxContext())
		if err == nil {
			t.Fatal("GetAttributes() error = nil, want error")
		}
	})

	t.Run("attribute list error propagates", func(t *testing.T) {
		wantErr := errors.New("attributes failed")
		repo := NewAttributeQuery(&fakeAttributeQueryDb{getAttributesErr: wantErr})

		_, err := repo.GetAttributes(queryRepoTxContext())
		if !errors.Is(err, wantErr) {
			t.Fatalf("GetAttributes() error = %v, want %v", err, wantErr)
		}
	})

	t.Run("option map error propagates", func(t *testing.T) {
		wantErr := errors.New("options failed")
		repo := NewAttributeQuery(&fakeAttributeQueryDb{
			attributes:    []metric.AttributeDto{{Id: firstID, Name: "region"}},
			getOptionsErr: wantErr,
		})

		_, err := repo.GetAttributes(queryRepoTxContext())
		if !errors.Is(err, wantErr) {
			t.Fatalf("GetAttributes() error = %v, want %v", err, wantErr)
		}
	})
}
