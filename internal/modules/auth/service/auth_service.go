package service

import (
	"microservice/internal/modules/auth/dto"
)

// AuthService provides authentication business logic
type AuthService interface {
	Login(req *dto.LoginRequest) (*dto.TokenResponse, *dto.UserInfo, error)
	RefreshToken(refreshToken string) (*dto.TokenResponse, error)
}

// DefaultAuthService implements AuthService
type DefaultAuthService struct {
	ldapService LDAPService
	jwtService  JWTService
}

// NewAuthService creates a new authentication service
func NewAuthService(ldapService LDAPService, jwtService JWTService) AuthService {
	return &DefaultAuthService{
		ldapService: ldapService,
		jwtService:  jwtService,
	}
}

// Login authenticates a user and returns JWT tokens
func (s *DefaultAuthService) Login(req *dto.LoginRequest) (*dto.TokenResponse, *dto.UserInfo, error) {
	// Authenticate user against LDAP
	userInfo, err := s.ldapService.Authenticate(req.Username, req.Password)
	if err != nil {
		return nil, nil, err
	}

	// Generate JWT tokens
	tokenResponse, err := s.jwtService.GenerateTokens(userInfo)
	if err != nil {
		return nil, nil, err
	}

	return tokenResponse, userInfo, nil
}

// RefreshToken generates a new access token using a refresh token
func (s *DefaultAuthService) RefreshToken(refreshToken string) (*dto.TokenResponse, error) {
	// Use JWT service to refresh the token
	tokenResponse, err := s.jwtService.RefreshAccessToken(refreshToken)
	if err != nil {
		return nil, err
	}

	return tokenResponse, nil
}
