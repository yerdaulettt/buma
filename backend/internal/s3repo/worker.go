package s3repo

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rhnvrm/simples3"
)

type worker struct {
	db     *pgxpool.Pool
	client *simples3.S3
}

func NewWorker(db *pgxpool.Pool, c *simples3.S3) *worker {
	return &worker{db: db, client: c}
}

func (w *worker) DeleteImage(ctx context.Context) error {
	for {
		t, err := w.db.Begin(ctx)
		if err != nil {
			return err
		}
		defer t.Rollback(ctx)

		rows, err := w.db.Query(ctx, "delete from images where id in (select id from images where user_id is null limit 10) returning s3_key")
		if err != nil {
			return err
		}
		defer rows.Close()

		var keys []string
		for rows.Next() {
			var key string

			if err := rows.Scan(&key); err != nil {
				return err
			}

			keys = append(keys, key)
		}

		for _, k := range keys {
			param := simples3.DeleteInput{ObjectKey: k, Bucket: "images"}

			err := w.client.FileDelete(param)
			if err != nil {
				return err
			}
		}

		err = t.Commit(ctx)
		if err != nil {
			return err
		}

		time.Sleep(time.Minute * 5)
	}
}
