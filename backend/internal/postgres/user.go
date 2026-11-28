package postgres

import (
	"context"
	"errors"

	"buma/internal/user"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type userRepo struct {
	primary *pgxpool.Pool
	replica *pgxpool.Pool
}

func NewUserRepo(p, r *pgxpool.Pool) *userRepo {
	return &userRepo{primary: p, replica: r}
}

func (r *userRepo) GetEmailStatus(ctx context.Context, email string) (bool, error) {
	var id int

	err := r.replica.QueryRow(ctx, "select id from users where email = $1", email).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return true, nil
		}

		return false, err
	}

	if id != 0 {
		return false, nil
	}

	return true, nil
}

func (r *userRepo) Register(ctx context.Context, name, email, hash string) error {
	_, err := r.primary.Exec(ctx, "insert into users (name, email, hash) values ($1, $2, $3)", name, email, hash)
	if err != nil {
		return err
	}

	return nil
}

func (r *userRepo) GetUser(ctx context.Context, email string) (user.UserCheck, error) {
	var u user.UserCheck

	err := r.replica.QueryRow(ctx, "select id, hash from users where email = $1", email).Scan(&u.Id, &u.Hash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return user.UserCheck{}, user.ErrNotFound
		}

		return user.UserCheck{}, err
	}

	return u, nil
}
