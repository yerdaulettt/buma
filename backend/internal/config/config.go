package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type cfg struct {
	DbUrl         string
	JwtSecret     []byte
	JwtAccessTtl  time.Duration
	JwtRefreshTtl time.Duration
}

func NewConfig() (cfg, error) {
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbName := getEnv("DB_NAME", "buma")
	secret := os.Getenv("JWT_SECRET")

	if secret == "" || dbUser == "" || dbPassword == "" {
		return cfg{}, errEnv
	}

	aTtl, err := strconv.Atoi(os.Getenv("JWT_ACCESS_TTL"))
	if err != nil {
		aTtl = 15
	}

	rTtl, err := strconv.Atoi(os.Getenv("JWT_REFRESH_TTL"))
	if err != nil {
		rTtl = 3
	}

	c := cfg{
		DbUrl:         fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", dbUser, dbPassword, dbHost, dbPort, dbName),
		JwtSecret:     []byte(secret),
		JwtAccessTtl:  time.Duration(aTtl) * time.Minute,
		JwtRefreshTtl: time.Duration(rTtl) * time.Hour,
	}

	return c, nil
}
