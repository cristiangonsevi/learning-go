package user

import (
	"encoding/json"
	"net/http"

	"url_shortener/internal/httputil"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service,
	}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "bad json"})
		return
	}
	h.service.CreateUser(r.Context(), req)
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/", h.Create)
}
