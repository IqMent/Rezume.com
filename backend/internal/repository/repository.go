package repository

import (
	"database/sql"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
)

type Repository struct {
	db *bun.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		db: bun.NewDB(db, pgdialect.New()),
	}
}
