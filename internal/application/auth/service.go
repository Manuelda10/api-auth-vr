package auth_app

import (
	domain "api-auth/internal/domain/auth"
)

// AuthService PORTS (USE-CASES)
type AuthService interface {
	Login(string, string) (domain.TokenResponse, error)
	Register(req domain.RegisterRequest) error
}

// CognitoPort defines what adapter must implement
type CognitoPort interface {
	Login(string, string) (domain.TokenResponse, error)
	Register(email, password, name, lastName string) error
}

type service struct {
	cognito CognitoPort
}

func New(c CognitoPort) AuthService {
	return &service{cognito: c}
}

func (s *service) Login(email, password string) (domain.TokenResponse, error) {
	return s.cognito.Login(email, password)
}

func (s *service) Register(req domain.RegisterRequest) error {
	return s.cognito.Register(req.Email, req.Password, req.Name, req.LastName)
}
