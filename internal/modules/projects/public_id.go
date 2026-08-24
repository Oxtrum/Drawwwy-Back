package projects

import (
	"crypto/rand"
	"encoding/base64"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

const (
	publicIDBytes              = 12 // 96 bits of entropy, encoded as 16 URL-safe characters.
	publicIDLength             = 16
	publicIDCreationMaxRetries = 3
	publicIDUniqueIndex        = "idx_projects_public_id_unique"
)

func newPublicID() (string, error) {
	bytes := make([]byte, publicIDBytes)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(bytes), nil
}

func validPublicID(value string) bool {
	if len(value) != publicIDLength {
		return false
	}
	for _, char := range value {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') || char == '-' || char == '_' {
			continue
		}
		return false
	}
	return true
}

func isPublicIDCollision(err error) bool {
	var pgError *pgconn.PgError
	return errors.As(err, &pgError) && pgError.Code == "23505" && pgError.ConstraintName == publicIDUniqueIndex
}
