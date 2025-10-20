package postgres

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	db *pgxpool.Pool
}

func New(ctx context.Context, dsn string) *Repo {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		panic(err)
	}
	if err := pool.Ping(ctx); err != nil {
		panic(err)
	}
	log.Println("Postgres connected")
	return &Repo{db: pool}
}

// Placeholder methods; Auth relies on Cognito, but you'll persist domain entities later
