package storage

import (
	"context"
	"database/sql"

	"github.com/alextanhongpin/dbtx"
	"github.com/alextanhongpin/go-lead/db/postgres"
)

type Postgres struct {
	*dbtx.DB
}

func NewPostgres(db *sql.DB) *Postgres {
	return &Postgres{
		DB: dbtx.New(db),
	}
}

func (p *Postgres) Sum(ctx context.Context) (int32, error) {
	return p.db(ctx).Sum(ctx)
}

func (p *Postgres) db(ctx context.Context) postgres.Querier {
	return postgres.New(p.DBTx(ctx))
}
