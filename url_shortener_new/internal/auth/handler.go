package auth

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

// @Summary Auth login
// @Description Auth login endpoint
// @Tags user
// @Produce json
// @Param request body LoginRequest true "Login credentials"
// @Success 200 {object} LoginResponse
// @Router /auth/login [post]
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Bad json"})
		return
	}
	user, err := h.service.Login(r.Context(), req)
	if err != nil {
		httputil.WriteError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"data": user})
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/login", h.Login)
}
