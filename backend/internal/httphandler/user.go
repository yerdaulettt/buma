package httphandler

import (
	"encoding/json"
	"net/http"

	"buma/internal/user"
)

type userHandler struct {
	service *user.UserService
}

func newUserHandler(s *user.UserService) *userHandler {
	return &userHandler{service: s}
}

func (h *userHandler) Register(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var reg struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	err := json.NewDecoder(r.Body).Decode(&reg)
	if err != nil {
		httpError(w, err)
		return
	}

	err = h.service.Register(r.Context(), reg.Name, reg.Email, reg.Password)
	if err != nil {
		httpError(w, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *userHandler) Login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var login struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	err := json.NewDecoder(r.Body).Decode(&login)
	if err != nil {
		httpError(w, err)
		return
	}

	tokens, err := h.service.Login(r.Context(), login.Email, login.Password)
	if err != nil {
		httpError(w, err)
		return
	}

	err = json.NewEncoder(w).Encode(&tokens)
	if err != nil {
		httpError(w, err)
		return
	}
}
