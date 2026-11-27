package image

import (
	"errors"
	"time"
)

var (
	ErrEmpty = errors.New("Empty value")
)

type Image struct {
	Id      int       `json:"id"`
	Type    string    `json:"type"`
	Key     string    `json:"key"`
	S3Url   string    `json:"s3_url"`
	AddedAt time.Time `json:"added_at"`
	UserId  int       `json:"user_id"`
	AlbomId int       `json:"albom_id"`
}

type Album struct {
	Id      int       `json:"id"`
	Name    string    `json:"name"`
	AddedAt time.Time `json:"added_at"`
}
