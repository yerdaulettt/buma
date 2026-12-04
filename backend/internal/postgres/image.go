package postgres

import (
	"context"

	"buma/internal/image"

	"github.com/jackc/pgx/v5/pgxpool"
)

type imageRepo struct {
	primary *db
	replica *db
}

func NewImageRepo(p, r *pgxpool.Pool) *imageRepo {
	return &imageRepo{primary: newDB(p), replica: newDB(r)}
}

func (r *imageRepo) AddMetadata(ctx context.Context, userId int, key string) error {
	query := `insert into images (image_type, s3_key, user_id) values ('', $1, $2)`

	_, err := r.primary.exec(ctx, query, key, userId)
	if err != nil {
		return err
	}

	return nil
}

func (r *imageRepo) GetImages(ctx context.Context, userId, page, size int) ([]image.Image, error) {
	query := `select id, image_type, s3_key, added_at, user_id from images where user_id = $1 limit $2 offset $3`

	var mdata []image.Image

	rows, err := r.primary.query(ctx, query, userId, size, (page-1)*size)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var m image.Image

		if err := rows.Scan(&m.Id, &m.Type, &m.Key, &m.AddedAt, &m.UserId); err != nil {
			return nil, err
		}

		mdata = append(mdata, m)
	}

	return mdata, nil
}

func (r *imageRepo) DeleteImage(ctx context.Context, id int) error {
	_, err := r.primary.exec(ctx, "update images set user_id = null where id = $1", id)
	if err != nil {
		return err
	}

	return nil
}

func (r *imageRepo) UpdateImage(ctx context.Context, key, imageType string) error {
	_, err := r.primary.exec(ctx, "update images set (uploaded, image_type) = (true, $1) where s3_key = $2", imageType, key)
	if err != nil {
		return err
	}

	return nil
}

func (r *imageRepo) GetAlbums(ctx context.Context, userId, page, size int) ([]image.Album, error) {
	query := "select id, name, added_at from albums where user_id = $1 limit $2 offset $3"

	rows, err := r.primary.query(ctx, query, userId, size, (page-1)*size)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var albums []image.Album
	for rows.Next() {
		var a image.Album

		err = rows.Scan(&a.Id, &a.Name, &a.AddedAt)
		if err != nil {
			return nil, err
		}

		albums = append(albums, a)
	}

	return albums, nil
}

func (r *imageRepo) AddAlbum(ctx context.Context, userId int, name string) error {
	_, err := r.primary.exec(ctx, "insert into albums (name, user_id) values ($1, $2)", name, userId)
	if err != nil {
		return err
	}

	return nil
}

func (r *imageRepo) AddAlbumImages(ctx context.Context, albomId, userId int, imageIds []int) error {
	_, err := r.primary.exec(ctx, "update images set album_id = $1 where user_id = $2 and id = any($3)", albomId, userId, imageIds)
	if err != nil {
		return err
	}

	return nil
}

func (r *imageRepo) GetAlbumImages(ctx context.Context, albomId, userId, page, size int) ([]image.Image, error) {
	q := "select id, image_type, s3_key, added_at, user_id, album_id from images where user_id = $1 and album_id = $2 limit $3 offset $4"

	rows, err := r.replica.query(ctx, q, userId, albomId, size, (page-1)*size)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var images []image.Image
	for rows.Next() {
		var i image.Image

		err = rows.Scan(&i.Id, &i.Type, &i.Key, &i.AddedAt, &i.UserId, &i.AlbomId)
		if err != nil {
			return nil, err
		}

		images = append(images, i)
	}

	return images, nil
}

func (r *imageRepo) DeleteAlbum(ctx context.Context, albumId, userId int) error {
	_, err := r.primary.exec(ctx, "delete from albums where id = $1 and user_id = $2", albumId, userId)
	if err != nil {
		return err
	}

	return nil
}
