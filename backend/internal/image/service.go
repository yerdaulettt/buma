package image

import (
	"context"
	"time"
)

type imageRepository interface {
	AddMetadata(ctx context.Context, userId int, imageType, key string) error
	GetImages(ctx context.Context, userId, page, size int) ([]Image, error)
	DeleteImage(ctx context.Context, id int) (string, error)
	GetAlbums(ctx context.Context, userId, page, size int) ([]Album, error)
	AddAlbum(ctx context.Context, userId int, name string) error
	AddAlbumImages(ctx context.Context, albomId, userId int, imageIds []int) error
	GetAlbumImages(ctx context.Context, albomId, userId, page, size int) ([]Image, error)
	DeleteAlbum(ctx context.Context, albumId, userId int) error
}

type s3Repository interface {
	GetUploadUrl(ctx context.Context, bucket, key string, limit time.Duration) (string, error)
	GetObjectUrl(ctx context.Context, bucket, key string, limit time.Duration) (string, error)
	DeleteObject(ctx context.Context, bucket, key string) error
}

type ImageService struct {
	repo   imageRepository
	s3Repo s3Repository
}

func NewImageService(r imageRepository, s3Repo s3Repository) *ImageService {
	return &ImageService{repo: r, s3Repo: s3Repo}
}

func (s *ImageService) UploadImage(ctx context.Context, userId int) (string, error) {
	key := newS3Key()

	upload, err := s.s3Repo.GetUploadUrl(ctx, "images", key, 5*time.Minute)
	if err != nil {
		return "", err
	}

	err = s.repo.AddMetadata(ctx, userId, "png", key)
	if err != nil {
		return "", err
	}

	return upload, nil
}

func (s *ImageService) GetImages(ctx context.Context, userId, page, size int) ([]Image, error) {
	if size > 20 {
		size = 20
	}

	metadata, err := s.repo.GetImages(ctx, userId, page, size)
	if err != nil {
		return nil, err
	}

	for i := 0; i < len(metadata); i++ {
		s3url, err := s.s3Repo.GetObjectUrl(ctx, "images", metadata[i].Key, 80*time.Second)
		if err != nil {
			return nil, err
		}

		metadata[i].S3Url = s3url
	}

	return metadata, nil
}

func (s *ImageService) DeleteImage(ctx context.Context, id int) error {
	key, err := s.repo.DeleteImage(ctx, id)
	if err != nil {
		return err
	}

	err = s.s3Repo.DeleteObject(ctx, "images", key)
	if err != nil {
		return err
	}

	return nil
}

func (s *ImageService) GetAlbums(ctx context.Context, userId, page, size int) ([]Album, error) {
	if size > 20 {
		size = 20
	}

	a, err := s.repo.GetAlbums(ctx, userId, page, size)
	if err != nil {
		return nil, err
	}

	return a, nil
}

func (s *ImageService) AddAlbum(ctx context.Context, userId int, name string) error {
	if name == "" {
		return ErrEmpty
	}

	if err := s.repo.AddAlbum(ctx, userId, name); err != nil {
		return err
	}

	return nil
}

func (s *ImageService) AddAlbumImages(ctx context.Context, albomId, userId int, imageIds []int) error {
	if len(imageIds) == 0 {
		return ErrEmpty
	}

	if err := s.repo.AddAlbumImages(ctx, albomId, userId, imageIds); err != nil {
		return err
	}

	return nil
}

func (s *ImageService) GetAlbumImages(ctx context.Context, albomId, userId, page, size int) ([]Image, error) {
	if size > 20 {
		size = 20
	}

	images, err := s.repo.GetAlbumImages(ctx, albomId, userId, page, size)
	if err != nil {
		return nil, err
	}

	for i := 0; i < len(images); i++ {
		s3url, err := s.s3Repo.GetObjectUrl(ctx, "images", images[i].Key, 5*time.Minute)
		if err != nil {
			return nil, err
		}

		images[i].S3Url = s3url
	}

	return images, nil
}

func (s *ImageService) DeleteAlbum(ctx context.Context, albumId, userId int) error {
	if err := s.repo.DeleteAlbum(ctx, albumId, userId); err != nil {
		return err
	}

	return nil
}
