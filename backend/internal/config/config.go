package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type cfg struct {
	WriteDbUrl    string
	ReadDbUrl     string
	S3Access      string
	S3Secret      string
	S3Endpoint    string
	JwtSecret     []byte
	JwtAccessTtl  time.Duration
	JwtRefreshTtl time.Duration
}

func NewConfig() (cfg, error) {
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	writeHost := getEnv("DB_WRITE_HOST", "localhost")
	writePort := getEnv("DB_WRITE_PORT", "5433")
	readHost := getEnv("DB_READ_HOST", "localhost")
	readPort := getEnv("DB_READ_PORT", "5434")
	dbName := getEnv("DB_NAME", "buma")
	secret := os.Getenv("JWT_SECRET")
	s3Access := os.Getenv("S3_ACCESS")
	s3Secret := os.Getenv("S3_SECRET")
	s3Endpoint := os.Getenv("S3_ENDPOINT")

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
		WriteDbUrl:    fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", dbUser, dbPassword, writeHost, writePort, dbName),
		ReadDbUrl:     fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", dbUser, dbPassword, readHost, readPort, dbName),
		S3Access:      s3Access,
		S3Secret:      s3Secret,
		S3Endpoint:    s3Endpoint,
		JwtSecret:     []byte(secret),
		JwtAccessTtl:  time.Duration(aTtl) * time.Minute,
		JwtRefreshTtl: time.Duration(rTtl) * time.Hour,
	}

	return c, nil
}
