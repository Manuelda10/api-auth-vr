package http

import (
	auth_app "api-auth/internal/application/auth"
	"api-auth/internal/config"
	"context"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)

func BuildRouter(ctx context.Context, cfg config.Config) *chi.Mux {
	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	//ADAPTERS
	cog := auth_app.CognitoPort()
}
