package projects

import (
	"encoding/json"
	"net/http"
	"strconv"

	"drawwwy-back/internal/api/httputil"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	projects, err := h.svc.List(r.Context(), userID)
	if err != nil {
		httputil.RespondInternalError(w)
		return
	}
	httputil.RespondJSON(w, http.StatusOK, projects)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	r.Body = http.MaxBytesReader(w, r.Body, MaxDocBytes+4096)

	var input CreateProjectInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		httputil.RespondValidationError(w, "cuerpo invalido")
		return
	}

	project, err := h.svc.Create(r.Context(), userID, input)
	if err != nil {
		if IsValidationError(err) {
			httputil.RespondValidationError(w, ValidationErrorMessage(err))
			return
		}
		httputil.RespondInternalError(w)
		return
	}

	httputil.RespondJSON(w, http.StatusCreated, project)
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.RespondValidationError(w, "id invalido")
		return
	}

	project, err := h.svc.GetByID(r.Context(), userID, id)
	if err != nil {
		httputil.RespondNotFound(w, "proyecto no encontrado")
		return
	}

	httputil.RespondJSON(w, http.StatusOK, project)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	r.Body = http.MaxBytesReader(w, r.Body, MaxDocBytes+4096)
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.RespondValidationError(w, "id invalido")
		return
	}

	var input UpdateProjectInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		httputil.RespondValidationError(w, "cuerpo invalido")
		return
	}

	project, err := h.svc.Update(r.Context(), userID, id, input)
	if err != nil {
		if IsValidationError(err) {
			httputil.RespondValidationError(w, ValidationErrorMessage(err))
			return
		}
		if IsConflictError(err) {
			httputil.RespondConflict(w, "revision remota modificada")
			return
		}
		httputil.RespondNotFound(w, "proyecto no encontrado")
		return
	}

	httputil.RespondJSON(w, http.StatusOK, project)
}

func (h *Handler) Rename(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.RespondValidationError(w, "id invalido")
		return
	}

	var input RenameInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.Name == "" {
		httputil.RespondValidationError(w, "name requerido")
		return
	}

	project, err := h.svc.Rename(r.Context(), userID, id, input.Name)
	if err != nil {
		if IsValidationError(err) {
			httputil.RespondValidationError(w, ValidationErrorMessage(err))
			return
		}
		httputil.RespondNotFound(w, "proyecto no encontrado")
		return
	}

	httputil.RespondJSON(w, http.StatusOK, project)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.RespondValidationError(w, "id invalido")
		return
	}

	if err := h.svc.Delete(r.Context(), userID, id); err != nil {
		httputil.RespondNotFound(w, "proyecto no encontrado")
		return
	}

	httputil.RespondJSON(w, http.StatusOK, map[string]string{"status": "eliminado"})
}
