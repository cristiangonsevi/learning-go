package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	_ "url_shortener/docs"
	"url_shortener/internal/auth"
	"url_shortener/internal/httputil"
	"url_shortener/internal/user"

	httpSwagger "github.com/swaggo/http-swagger/v2"
)

type Handlers struct {
	User *user.Handler
	Auth *auth.Handler
}

func NewRouter(h Handlers) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/swagger/*", httpSwagger.WrapHandler)

	r.Route("/api", func(r chi.Router) {
		r.Get("/health", healthHandler)
		r.Route("/auth", h.Auth.RegisterRoutes)
		r.Route("/users", h.User.RegisterRoutes)
	})

	return r
}

type HealthResponse struct {
	Messsage string `json:"message" example:"Everything OK"`
}

// @Summary Health Check
// @Description Verifica estado de la api
// @Tags health
// @Produce json
// @Success 200 {object} HealthResponse
// @Router /health [get]
func healthHandler(w http.ResponseWriter, r *http.Request) {
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": "ok"})
}
