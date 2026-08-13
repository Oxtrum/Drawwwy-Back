package projects

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const collaborationTicketIssuer = "drawwwy-api"
const collaborationTicketAudience = "drawwwy-collab"

type CollaborationTicket struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (s *Service) CreateCollaborationTicket(ctx context.Context, userID, projectID int64, userName string) (*CollaborationTicket, error) {
	project, err := s.repo.GetByID(ctx, projectID)
	if err != nil {
		return nil, err
	}
	role, err := s.repo.MemberRole(ctx, projectID, userID)
	if err != nil {
		return nil, err
	}
	access, _, ok := accessFor(project, userID, role)
	if !ok {
		return nil, ErrNotFound
	}
	if s.collaborationTicketSecret == "" {
		return nil, fmt.Errorf("COLLAB_TICKET_SECRET no configurado")
	}
	ttl := s.collaborationTicketTTL
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	expiresAt := time.Now().UTC().Add(ttl)
	jti, err := collaborationTicketID()
	if err != nil {
		return nil, err
	}
	claims := jwt.MapClaims{
		"iss":        collaborationTicketIssuer,
		"aud":        collaborationTicketAudience,
		"sub":        fmt.Sprintf("%d", userID),
		"project_id": projectID,
		"access":     string(access),
		"name":       userName,
		"jti":        jti,
		"iat":        time.Now().UTC().Unix(),
		"exp":        expiresAt.Unix(),
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(s.collaborationTicketSecret))
	if err != nil {
		return nil, err
	}
	return &CollaborationTicket{Token: token, ExpiresAt: expiresAt}, nil
}

func collaborationTicketID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
