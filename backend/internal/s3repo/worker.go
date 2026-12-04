package s3repo

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jackc/pgx/v5/pgxpool"
)

type worker struct {
	db     *pgxpool.Pool
	client *s3.Client
}

func NewWorker(db *pgxpool.Pool, c *s3.Client) *worker {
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
			param := &s3.DeleteObjectInput{Key: aws.String(k), Bucket: aws.String("images")}

			_, err := w.client.DeleteObject(ctx, param)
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
