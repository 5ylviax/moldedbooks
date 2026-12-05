package repository

import "github.com/jackc/pgx/v5/pgxpool"

type Repositories struct {
	Books *BookRepository
}

func NewRepositories(db *pgxpool.Pool) *Repositories {
	return &Repositories{
		Books: NewBookRepository(db),
	}
}
