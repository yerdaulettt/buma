package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"buma/internal/auth"
	"buma/internal/cache"
	"buma/internal/config"
	"buma/internal/httphandler"
	"buma/internal/image"
	"buma/internal/postgres"
	"buma/internal/rabbitmq"
	"buma/internal/s3repo"
	"buma/internal/user"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(err)
	}

	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	client, err := s3repo.NewS3Client(ctx)
	if err != nil {
		log.Fatal(err)
	}

	redisClient := redis.NewClient(&redis.Options{
		Addr:     os.Getenv("REDIS_URL"),
		Password: "",
		DB:       0,
		Protocol: 2,
	})
	defer redisClient.Close()

	writeDb, err := postgres.NewPostgresPool(ctx, cfg.WriteDbUrl)
	if err != nil {
		log.Fatal(err)
	}
	defer writeDb.Close()

	readDb, err := postgres.NewPostgresPool(ctx, cfg.ReadDbUrl)
	if err != nil {
		log.Fatal(err)
	}
	defer readDb.Close()

	worker := s3repo.NewWorker(writeDb, client)
	go func() {
		if err := worker.DeleteImage(ctx); err != nil {
			log.Println(err)
		}
	}()

	s3rep := s3repo.NewS3Repository(client)
	cacheR := cache.NewRedisCache(redisClient)

	imageR := postgres.NewImageRepo(writeDb, readDb)
	imageS := image.NewImageService(imageR, s3rep, cacheR)

	jwtAuth := auth.NewJwtAuth(cfg.JwtSecret, cfg.JwtAccessTtl, cfg.JwtRefreshTtl)
	userR := postgres.NewUserRepo(writeDb, readDb)
	userS := user.NewUserService(userR, jwtAuth)

	mq, err := rabbitmq.NewConsumer(ctx, "amqp://guest:guest@localhost:5673", imageS)
	if err != nil {
		log.Println(err)
	}
	defer mq.Close(ctx)

	go func() {
		if err := mq.Start(ctx); err != nil {
			log.Println(err)
		}
	}()

	r := chi.NewRouter()

	r.Use(httphandler.LogMiddleware)
	r.Mount("/api", httphandler.GetRoutes(userS, imageS, jwtAuth))

	server := &http.Server{
		Addr:    ":8081",
		Handler: httphandler.Idempotency(cacheR, r),
	}

	log.Fatal(server.ListenAndServe())
}
