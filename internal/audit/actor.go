package audit

import (
	"context"

	"drawwwy-back/internal/api/httputil"
)

func Actor(ctx context.Context) string {
	if email := httputil.GetUserEmail(ctx); email != "" {
		return email
	}
	return "system"
}
