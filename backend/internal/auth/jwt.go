package auth

import (
	"buma/internal/user"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type claims struct {
	jwt.RegisteredClaims
	UserId int
	Type   string
}

type JwtAuth struct {
	secret     []byte
	accessTtl  time.Duration
	refreshTtl time.Duration
}

func NewJwtAuth(s []byte, aTtl, rTtl time.Duration) *JwtAuth {
	return &JwtAuth{secret: s, accessTtl: aTtl, refreshTtl: rTtl}
}

func (j *JwtAuth) CheckToken(tokenString string) (*claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, user.ErrIncorrectToken
		}

		return j.secret, nil
	}, jwt.WithExpirationRequired())

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, user.ErrExpired
		}

		return nil, user.ErrIncorrectToken
	}

	tokenClaims, ok := token.Claims.(*claims)
	if !ok || !token.Valid {
		return nil, user.ErrIncorrectToken
	}

	return tokenClaims, nil
}

func (j *JwtAuth) newAccessToken(userId int) (string, error) {
	now := time.Now()

	token := jwt.NewWithClaims(jwt.SigningMethodHS512, claims{
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(j.accessTtl)),
		},
		UserId: userId,
		Type:   "access",
	})

	tokenString, err := token.SignedString(j.secret)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (j *JwtAuth) newRefreshToken(userId int) (string, error) {
	now := time.Now()

	token := jwt.NewWithClaims(jwt.SigningMethodHS512, claims{
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(j.refreshTtl)),
		},
		UserId: userId,
		Type:   "refresh",
	})

	tokenString, err := token.SignedString(j.secret)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (j *JwtAuth) NewTokens(userId int) (user.JwtTokens, error) {
	access, err := j.newAccessToken(userId)
	if err != nil {
		return user.JwtTokens{}, err
	}

	refresh, err := j.newRefreshToken(userId)
	if err != nil {
		return user.JwtTokens{}, err
	}

	return user.JwtTokens{Access: access, Refresh: refresh}, nil
}
