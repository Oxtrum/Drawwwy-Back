package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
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
	if s.cfg.GoogleClientID == "" || s.cfg.GoogleClientSecret == "" || s.cfg.GoogleRedirectURL == "" {
		return nil, fmt.Errorf("google oauth no configurado")
	}

	values := url.Values{}
	values.Set("code", code)
	values.Set("client_id", s.cfg.GoogleClientID)
	values.Set("client_secret", s.cfg.GoogleClientSecret)
	values.Set("redirect_uri", s.cfg.GoogleRedirectURL)
	values.Set("grant_type", "authorization_code")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://oauth2.googleapis.com/token", bytes.NewBufferString(values.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var tokenResp googleTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		if tokenResp.ErrorDescription != "" {
			return nil, fmt.Errorf("google token error: %s: %s", tokenResp.Error, tokenResp.ErrorDescription)
		}
		return nil, fmt.Errorf("google token error: %s", tokenResp.Error)
	}
	if tokenResp.AccessToken == "" {
		return nil, fmt.Errorf("google no devolvio access_token")
	}

	userReq, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://www.googleapis.com/oauth2/v2/userinfo", nil)
	if err != nil {
		return nil, err
	}
	userReq.Header.Set("Authorization", "Bearer "+tokenResp.AccessToken)

	userResp, err := client.Do(userReq)
	if err != nil {
		return nil, err
	}
	defer userResp.Body.Close()

	var googleUser googleUserInfo
	if err := json.NewDecoder(userResp.Body).Decode(&googleUser); err != nil {
		return nil, err
	}
	if userResp.StatusCode >= 400 {
		return nil, fmt.Errorf("google userinfo error")
	}
	if googleUser.ID == "" || googleUser.Email == "" {
		return nil, fmt.Errorf("google userinfo incompleto")
	}
	return &googleUser, nil
}

type googleTokenResponse struct {
	AccessToken      string `json:"access_token"`
	TokenType        string `json:"token_type"`
	ExpiresIn        int    `json:"expires_in"`
	RefreshToken     string `json:"refresh_token"`
	Scope            string `json:"scope"`
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}
