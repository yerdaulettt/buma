package user

import "errors"

var (
	ErrEmptyFields       = errors.New("All fields required")
	ErrIncorrectToken    = errors.New("Incorrect token")
	ErrExpired           = errors.New("Token expired")
	ErrNotFound          = errors.New("Not found")
	ErrEmail             = errors.New("Email exists")
	ErrIncorrectPassword = errors.New("Incorrect password")
)

type JwtTokens struct {
	Access  string `json:"access"`
	Refresh string `json:"refresh"`
}

type UserCheck struct {
	Id   int
	Hash string
}
