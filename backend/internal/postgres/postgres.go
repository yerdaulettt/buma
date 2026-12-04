package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sony/gobreaker/v2"
)

func NewPostgresPool(ctx context.Context, dbUrl string) (*pgxpool.Pool, error) {
	db, err := pgxpool.New(ctx, dbUrl)
	if err != nil {
		return nil, err
	}

	err = db.Ping(ctx)
	if err != nil {
		return nil, err
	}

	return db, nil
}

type db struct {
	pool   *pgxpool.Pool
	cbRows *gobreaker.CircuitBreaker[pgx.Rows]
	cbRow  *gobreaker.CircuitBreaker[pgx.Row]
	cbExec *gobreaker.CircuitBreaker[pgconn.CommandTag]
}

func newDB(pool *pgxpool.Pool) *db {
	return &db{
		pool:   pool,
		cbRows: gobreaker.NewCircuitBreaker[pgx.Rows](gobreaker.Settings{}),
		cbRow:  gobreaker.NewCircuitBreaker[pgx.Row](gobreaker.Settings{}),
		cbExec: gobreaker.NewCircuitBreaker[pgconn.CommandTag](gobreaker.Settings{}),
	}
}

func (d *db) query(ctx context.Context, q string, params ...any) (pgx.Rows, error) {
	rows, err := d.cbRows.Execute(func() (pgx.Rows, error) {
		return d.pool.Query(ctx, q, params...)
	})

	return rows, err
}

func (d *db) queryRow(ctx context.Context, q string, params ...any) pgx.Row {
	row, _ := d.cbRow.Execute(func() (pgx.Row, error) {
		return d.pool.QueryRow(ctx, q, params...), nil
	})

	return row
}

func (d *db) exec(ctx context.Context, q string, params ...any) (pgconn.CommandTag, error) {
	res, err := d.cbExec.Execute(func() (pgconn.CommandTag, error) {
		return d.pool.Exec(ctx, q, params...)
	})

	return res, err
}
