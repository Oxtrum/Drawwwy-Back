package auth

import (
	"context"
	"fmt"
	"time"

	"drawwwy-back/internal/config"
	"github.com/golang-jwt/jwt/v5"
)

type UserRepository interface {
	GetByGoogleID(ctx context.Context, googleID string) (*User, error)
	GetByID(ctx context.Context, id int64) (*User, error)
	Create(ctx context.Context, u *User) error
}

type Service struct {
	cfg  *config.Config
	repo UserRepository
}

func NewService(cfg *config.Config, repo UserRepository) *Service {
	return &Service{cfg: cfg, repo: repo}
}

func (s *Service) GoogleLogin(ctx context.Context, code string) (*GoogleLoginResponse, error) {
	googleUser, err := s.exchangeGoogleCode(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("error intercambiando code de google: %w", err)
	}

	user, err := s.repo.GetByGoogleID(ctx, googleUser.ID)
	if err != nil {
		user = &User{
			GoogleID:  googleUser.ID,
			Email:     googleUser.Email,
			Name:      googleUser.Name,
			AvatarURL: googleUser.Picture,
		}
		if err := s.repo.Create(ctx, user); err != nil {
			return nil, fmt.Errorf("error creando usuario: %w", err)
		}
	}

	token, err := s.generateToken(user)
	if err != nil {
		return nil, fmt.Errorf("error generando token: %w", err)
	}

	return &GoogleLoginResponse{
		Token: token,
		User:  *user,
	}, nil
}

func (s *Service) Me(ctx context.Context, userID int64) (*User, error) {
	return s.repo.GetByID(ctx, userID)
}

func (s *Service) RefreshToken(userID int64) (string, error) {
	return s.generateToken(&User{ID: userID})
}

func (s *Service) ValidateToken(token string) (Claims, error) {
	parsed, err := jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("metodo de firma invalido")
		}
		return []byte(s.cfg.JWTSecret), nil
	})
	if err != nil || !parsed.Valid {
		return Claims{}, fmt.Errorf("token invalido")
	}

	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return Claims{}, fmt.Errorf("claims invalidos")
	}

	userID, ok := claims["user_id"].(float64)
	if !ok {
		return Claims{}, fmt.Errorf("user_id invalido")
	}
	name, _ := claims["name"].(string)
	email, _ := claims["email"].(string)

	return Claims{
		UserID: int64(userID),
		Name:   name,
		Email:  email,
	}, nil
}

func (s *Service) generateToken(user *User) (string, error) {
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"name":    user.Name,
		"email":   user.Email,
		"exp":     time.Now().Add(time.Duration(s.cfg.JWTExpirationHours) * time.Hour).Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(s.cfg.JWTSecret))
}

type googleUserInfo struct {
	ID      string `json:"id"`
	Email   string `json:"email"`
	Name    string `json:"name"`
	Picture string `json:"picture"`
}

func (s *Service) exchangeGoogleCode(ctx context.Context, code string) (*googleUserInfo, error) {
	// TODO: implementar intercambio real con Google:
	// 1. POST https://oauth2.googleapis.com/token con code, client_id, client_secret, redirect_uri
	// 2. GET https://www.googleapis.com/oauth2/v2/userinfo con access_token
	return &googleUserInfo{
		ID:      "google-mock-" + code[:8],
		Email:   code[:8] + "@gmail.com",
		Name:    "Usuario " + code[:8],
		Picture: "",
	}, nil
}
