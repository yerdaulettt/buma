package httphandler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"buma/internal/image"
)

type imageHandler struct {
	service image.ImageService
}

func newImageHandler(s *image.ImageService) *imageHandler {
	return &imageHandler{service: *s}
}

func (h *imageHandler) UploadImage(w http.ResponseWriter, r *http.Request) {
	userId, ok := r.Context().Value("userId").(int)
	if !ok {
		httpError(w, errUserId)
		return
	}

	uploadUrl, err := h.service.UploadImage(r.Context(), userId)
	if err != nil {
		httpError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"url": "` + uploadUrl + `"}`))
}

func (h *imageHandler) GetImages(w http.ResponseWriter, r *http.Request) {
	userId, ok := r.Context().Value("userId").(int)
	if !ok {
		httpError(w, errUserId)
		return
	}

	images, err := h.service.GetImages(r.Context(), userId)
	if err != nil {
		httpError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	err = json.NewEncoder(w).Encode(&images)
	if err != nil {
		httpError(w, err)
		return
	}
}

func (h *imageHandler) DeleteImage(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpError(w, errId)
		return
	}

	err = h.service.DeleteImage(r.Context(), id)
	if err != nil {
		httpError(w, err)
		return
	}
}
