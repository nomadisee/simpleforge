package queryrepo

import "context"

type DbHealthDb interface {
	GetHealth(ctx context.Context) error
}

type DbHealthRepo struct {
	db DbHealthDb
}

func NewDbHealthRepo(db DbHealthDb) DbHealthRepo {
	return DbHealthRepo{db: db}
}

func (r DbHealthRepo) GetHealth(ctx context.Context) error {
	return r.db.GetHealth(ctx)
}
