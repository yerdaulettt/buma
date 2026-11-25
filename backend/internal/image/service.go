package image

import (
	"context"
	"time"
)

type imageRepository interface {
	AddMetadata(ctx context.Context, userId int, imageType, key string) error
	GetMetadata(ctx context.Context, userId int) ([]ImageMetadata, error)
	DeleteImage(ctx context.Context, id int) (string, error)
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

func (s *ImageService) GetImages(ctx context.Context, userId int) ([]ImageMetadata, error) {
	metadata, err := s.repo.GetMetadata(ctx, userId)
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
