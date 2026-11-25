package httphandler

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"buma/internal/auth"
	"buma/internal/cache"
)

type responseWriter struct {
	http.ResponseWriter
	statusCode int
	body       []byte
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	rw.body = b
	return rw.ResponseWriter.Write(b)
}

func Idempotency(cache *cache.RedisCache, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("Idempotency-Key")
		if key == "" {
			next.ServeHTTP(w, r)
			return
		}

		data, err := cache.Get(r.Context(), key)
		if err != nil {
			httpError(w, err)
			return
		}

		if data != nil {
			w.Write(data)
			return
		}

		ok, err := cache.SetNx(r.Context(), key, []byte(`1`), time.Minute*3)
		if err != nil {
			httpError(w, err)
			return
		}

		if !ok {
			httpError(w, errIdempotency)
			return
		}

		response := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(response, r)

		err = cache.Set(r.Context(), key, response.body, time.Hour*24)
		if err != nil {
			httpError(w, err)
			return
		}
	})
}

func LogMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Println(r.Method, r.URL.Path)

		next.ServeHTTP(w, r)
	})
}

func JwtMiddleware(j *auth.JwtAuth) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t := r.Header.Get("Authorization")
			if t == "" {
				httpError(w, errToken)
				return
			}

			token := strings.TrimPrefix(t, "Bearer ")

			claims, err := j.CheckToken(token)
			if err != nil {
				httpError(w, err)
				return
			}

			if claims.Type != "access" {
				httpError(w, errToken)
				return
			}

			ctx := context.WithValue(r.Context(), "userId", claims.UserId)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
