package service

import (
	"family-accounting/internal/config"
	"family-accounting/internal/repository"
	"family-accounting/internal/utils"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type AuthService struct {
	conf     *config.Config
	userRepo repository.UsersRepositoryProvider
}

func (s *AuthService) Logout(email string) error {
	//TODO implement me
	panic("implement me")
}

type AuthServiceProvider interface {
	Login(email string, password string) (string, error)
	Logout(email string) error
	ValidateToken(token string) (*Claims, error)
}

func NewAuthService(conf *config.Config, userRepo repository.UsersRepositoryProvider) *AuthService {
	return &AuthService{conf, userRepo}
}

type Claims struct {
	Email string `json:"email"`
	jwt.RegisteredClaims
}

func (s *AuthService) generateToken(email string) (string, error) {
	expirationTime := time.Now().Add(s.conf.Auth.JwtTtlHours * time.Hour)
	claims := &Claims{
		Email: email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    s.conf.Auth.JwtIssuer,
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(s.conf.Auth.JWTSecret))
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

func (s *AuthService) ValidateToken(tokenString string) (*Claims, error) {
	claims := &Claims{}
	tkn, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.conf.Auth.JWTSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if !tkn.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	_, err = s.userRepo.GetUserByEmail(claims.Email)
	if err != nil {
		return nil, err
	}
	return claims, nil
}

func (s *AuthService) Login(email string, password string) (string, error) {
	user, err := s.userRepo.GetUserByEmail(email)
	if err != nil {
		return "", fmt.Errorf(`user "%s" not found`, email)
	}

	if !utils.VerifyPassword(password, user.Pass) {
		return "", fmt.Errorf(`invalid password`)
	}
	token, err := s.generateToken(email)
	if err != nil {
		return "", err
	}
	return token, nil
}
