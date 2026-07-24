package auth

import (
	"encoding/json"
	"net/http"

	"drawwwy-back/internal/api/httputil"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GoogleLogin(w http.ResponseWriter, r *http.Request) {
	var req GoogleLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.RespondValidationError(w, "cuerpo invalido")
		return
	}
	if req.Code == "" {
		httputil.RespondValidationError(w, "code requerido")
		return
	}

	out, err := h.svc.GoogleLogin(r.Context(), req.Code)
	if err != nil {
		httputil.RespondUnauthorized(w, err.Error())
		return
	}

	httputil.RespondJSON(w, http.StatusOK, out)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	user, err := h.svc.Me(r.Context(), userID)
	if err != nil {
		httputil.RespondNotFound(w, "usuario no encontrado")
		return
	}
	httputil.RespondJSON(w, http.StatusOK, user)
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	token, err := h.svc.RefreshToken(userID)
	if err != nil {
		httputil.RespondUnauthorized(w, "no se pudo refrescar el token")
		return
	}
	httputil.RespondJSON(w, http.StatusOK, RefreshResponse{Token: token})
}
