package user

import (
	"context"
)

type userRepository interface {
	GetEmailStatus(ctx context.Context, email string) (bool, error)
	Register(ctx context.Context, name, email, hash string) error
	GetUser(ctx context.Context, email string) (UserCheck, error)
}

type jwtAuth interface {
	NewTokens(userId int) (JwtTokens, error)
}

type UserService struct {
	repo      userRepository
	jwtHelper jwtAuth
}

func NewUserService(r userRepository, j jwtAuth) *UserService {
	return &UserService{repo: r, jwtHelper: j}
}

func (s *UserService) Register(ctx context.Context, name, email, password string) error {
	if name == "" || email == "" || password == "" {
		return ErrEmptyFields
	}

	ok, err := s.repo.GetEmailStatus(ctx, email)
	if err != nil {
		return err
	}

	if !ok {
		return ErrEmail
	}

	hash, err := hashPassword(password)
	if err != nil {
		return err
	}

	password = hash
	err = s.repo.Register(ctx, name, email, password)
	if err != nil {
		return err
	}

	return nil
}

func (s *UserService) Login(ctx context.Context, email, password string) (JwtTokens, error) {
	if email == "" || password == "" {
		return JwtTokens{}, ErrEmptyFields
	}

	u, err := s.repo.GetUser(ctx, email)
	if err != nil {
		return JwtTokens{}, err
	}

	err = checkPassword(u.Hash, password)
	if err != nil {
		return JwtTokens{}, ErrIncorrectPassword
	}

	tokens, err := s.jwtHelper.NewTokens(u.Id)

	return tokens, nil
}
