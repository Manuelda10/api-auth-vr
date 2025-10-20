package handlers

import (
	domain "api-auth/internal/domain/auth"
	"api-auth/internal/pkg/httperr"
	"encoding/json"
	"net/http"
)

type authService interface {
	Login(email, password string) (domain.TokenResponse, error)
	Register(req domain.RegisterRequest) error
}

type jwtVerifier interface {
	Middleware(next http.Handler) http.Handler
	UserFromRequest(r *http.Request) (map[string]any, error)
}

type AuthHandler struct {
	svc           authService
	verifier      jwtVerifier
	JWTMiddleware func(http.Handler) http.Handler
}

func NewAuthHandler(svc authService, verifier jwtVerifier) *AuthHandler {
	return &AuthHandler{
		svc:           svc,
		verifier:      verifier,
		JWTMiddleware: verifier.Middleware,
	}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req domain.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httperr.BadRequest(w, "Invalid Json")
		return
	}
	if req.Email == "" || req.Password == "" {
		httperr.BadRequest(w, "Missing Email or Password")
		return
	}
	resp, err := h.svc.Login(req.Email, req.Password)
	if err != nil {
		httperr.Unauthorized(w, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req domain.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httperr.BadRequest(w, "Invalid Json")
		return
	}
	if req.Email == "" || req.Password == "" {
		httperr.BadRequest(w, "Missing Email or Password")
		return
	}
	if err := h.svc.Register(req); err != nil {
		httperr.BadRequest(w, err.Error())
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims, err := h.verifier.UserFromRequest(r)
	if err != nil {
		httperr.Unauthorized(w, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, claims)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	err := json.NewEncoder(w).Encode(v)
	if err != nil {
		return
	}
}
