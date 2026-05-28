package localdb

import "github.com/jackc/pgx/v5"

func OneScanner[T any](row pgx.CollectableRow) (T, error) {
	var t T
	return t, row.Scan(&t)
}

func StructScanner[T any](row pgx.CollectableRow) (T, error) {
	return pgx.RowToStructByName[T](row)
}
