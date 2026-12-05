package s3repo

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/rhnvrm/simples3"
)

type s3Repository struct {
	client *simples3.S3
}

func NewS3Repository(c *simples3.S3) *s3Repository {
	return &s3Repository{client: c}
}

func (s *s3Repository) GetUploadUrl(ctx context.Context, bucket, key string, limit time.Duration) (string, error) {
	param := simples3.PresignedInput{
		Bucket:        bucket,
		ObjectKey:     key,
		Method:        "PUT",
		ExpirySeconds: 120,
	}

	res := s.client.GeneratePresignedURL(param)

	s3url := strings.TrimLeft(res, os.Getenv("S3_ENDPOINT"))

	return s3url, nil
}

func (s *s3Repository) GetObjectUrl(ctx context.Context, bucket, key string, limit time.Duration) (string, error) {
	param := simples3.PresignedInput{
		Bucket:        bucket,
		ObjectKey:     key,
		Method:        "GET",
		ExpirySeconds: 120,
	}

	res := s.client.GeneratePresignedURL(param)

	s3url := strings.TrimLeft(res, os.Getenv("S3_ENDPOINT"))

	return s3url, nil
}
