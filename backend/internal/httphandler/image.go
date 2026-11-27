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

	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil {
		page = 1
	}

	size, err := strconv.Atoi(r.URL.Query().Get("size"))
	if err != nil {
		size = 10
	}

	images, err := h.service.GetImages(r.Context(), userId, page, size)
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

func (h *imageHandler) GetAlbums(w http.ResponseWriter, r *http.Request) {
	userId, ok := r.Context().Value("userId").(int)
	if !ok {
		httpError(w, errUserId)
		return
	}

	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil {
		page = 1
	}

	size, err := strconv.Atoi(r.URL.Query().Get("size"))
	if err != nil {
		size = 10
	}

	a, err := h.service.GetAlbums(r.Context(), userId, page, size)
	if err != nil {
		httpError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(&a)
	if err != nil {
		httpError(w, err)
	}
}

func (h *imageHandler) AddAlbum(w http.ResponseWriter, r *http.Request) {
	var album struct {
		Name string `json:"name"`
	}

	err := json.NewDecoder(r.Body).Decode(&album)
	if err != nil {
		httpError(w, err)
		return
	}

	userId, ok := r.Context().Value("userId").(int)
	if !ok {
		httpError(w, errUserId)
		return
	}

	err = h.service.AddAlbum(r.Context(), userId, album.Name)
	if err != nil {
		httpError(w, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *imageHandler) AddAlbumImages(w http.ResponseWriter, r *http.Request) {
	albumId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpError(w, errId)
		return
	}

	userId, ok := r.Context().Value("userId").(int)
	if !ok {
		httpError(w, errUserId)
		return
	}

	var ids struct {
		ImageIds []int `json:"image_ids"`
	}

	err = json.NewDecoder(r.Body).Decode(&ids)
	if err != nil {
		httpError(w, err)
		return
	}

	err = h.service.AddAlbumImages(r.Context(), albumId, userId, ids.ImageIds)
	if err != nil {
		httpError(w, err)
	}
}

func (h *imageHandler) GetAlbumImages(w http.ResponseWriter, r *http.Request) {
	albumId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpError(w, errId)
		return
	}

	userId, ok := r.Context().Value("userId").(int)
	if !ok {
		httpError(w, errUserId)
		return
	}

	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil {
		page = 1
	}

	size, err := strconv.Atoi(r.URL.Query().Get("size"))
	if err != nil {
		size = 10
	}

	a, err := h.service.GetAlbumImages(r.Context(), albumId, userId, page, size)
	if err != nil {
		httpError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(&a)
	if err != nil {
		httpError(w, err)
	}
}

func (h *imageHandler) DeleteAlbum(w http.ResponseWriter, r *http.Request) {
	albumId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpError(w, errId)
		return
	}

	userId, ok := r.Context().Value("userId").(int)
	if !ok {
		httpError(w, errUserId)
		return
	}

	err = h.service.DeleteAlbum(r.Context(), albumId, userId)
	if err != nil {
		httpError(w, err)
	}
}
