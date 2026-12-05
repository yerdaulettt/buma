package s3repo

import (
	"github.com/rhnvrm/simples3"
)

func NewS3Client(access, secret, endpoint string) *simples3.S3 {
	s3 := simples3.New("aws", access, secret).SetEndpoint(endpoint)

	return s3
}
