package httphandler

import (
	"net/http"

	"buma/internal/auth"
	"buma/internal/image"
	"buma/internal/user"

	"github.com/go-chi/chi/v5"
)

func GetRoutes(userS *user.UserService, imageS *image.ImageService, j *auth.JwtAuth) http.Handler {
	r := chi.NewRouter()

	userH := newUserHandler(userS)
	imageH := newImageHandler(imageS)

	r.Group(func(r chi.Router) {
		r.HandleFunc("POST /register", userH.Register)
		r.HandleFunc("POST /login", userH.Login)
	})

	r.Group(func(r chi.Router) {
		r.Use(JwtMiddleware(j))
		r.HandleFunc("GET /api/upload", imageH.Upload)
		r.HandleFunc("GET /api/my/images", imageH.GetImages)
		r.HandleFunc("DELETE /api/images/{y}/{m}/{name}", imageH.DeleteImage)
	})

	return r
}
