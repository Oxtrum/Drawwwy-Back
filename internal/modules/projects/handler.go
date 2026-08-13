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
	limit := defaultListLimit
	offset := 0
	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			httputil.RespondValidationError(w, "limit invalido")
			return
		}
		limit = parsed
	}
	if raw := r.URL.Query().Get("offset"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 0 {
			httputil.RespondValidationError(w, "offset invalido")
			return
		}
		offset = parsed
	}
	projects, err := h.svc.List(r.Context(), userID, limit, offset)
	if err != nil {
		if IsValidationError(err) {
			httputil.RespondValidationError(w, ValidationErrorMessage(err))
			return
		}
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
		respondProjectError(w, err)
		return
	}

	httputil.RespondJSON(w, http.StatusOK, project)
}

func (h *Handler) CollaborationTicket(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.RespondValidationError(w, "id invalido")
		return
	}
	ticket, err := h.svc.CreateCollaborationTicket(r.Context(), httputil.GetUserID(r.Context()), id, httputil.GetUserName(r.Context()))
	if err != nil {
		respondProjectError(w, err)
		return
	}
	httputil.RespondJSON(w, http.StatusOK, ticket)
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
		respondProjectError(w, err)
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

	project, err := h.svc.Rename(r.Context(), userID, id, input)
	if err != nil {
		respondProjectError(w, err)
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
		respondProjectError(w, err)
		return
	}

	httputil.RespondJSON(w, http.StatusOK, map[string]string{"status": "eliminado"})
}

func (h *Handler) Duplicate(w http.ResponseWriter, r *http.Request) {
	userID := httputil.GetUserID(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.RespondValidationError(w, "id invalido")
		return
	}
	var input DuplicateProjectInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input); err != nil {
		httputil.RespondValidationError(w, "cuerpo invalido")
		return
	}
	project, err := h.svc.Duplicate(r.Context(), userID, id, input)
	if err != nil {
		respondProjectError(w, err)
		return
	}
	httputil.RespondJSON(w, http.StatusCreated, project)
}

func (h *Handler) Members(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.RespondValidationError(w, "id invalido")
		return
	}
	members, err := h.svc.Members(r.Context(), httputil.GetUserID(r.Context()), id)
	if err != nil {
		respondProjectError(w, err)
		return
	}
	httputil.RespondJSON(w, http.StatusOK, members)
}

func (h *Handler) AddMember(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.RespondValidationError(w, "id invalido")
		return
	}
	var input AddMemberInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		httputil.RespondValidationError(w, "cuerpo invalido")
		return
	}
	if err := h.svc.AddMember(r.Context(), httputil.GetUserID(r.Context()), id, input); err != nil {
		respondProjectError(w, err)
		return
	}
	httputil.RespondJSON(w, http.StatusCreated, map[string]string{"status": "compartido"})
}

func (h *Handler) UpdateMember(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.RespondValidationError(w, "id invalido")
		return
	}
	memberID, err := strconv.ParseInt(chi.URLParam(r, "userID"), 10, 64)
	if err != nil {
		httputil.RespondValidationError(w, "usuario invalido")
		return
	}
	var input UpdateMemberInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		httputil.RespondValidationError(w, "cuerpo invalido")
		return
	}
	if err := h.svc.ChangeMember(r.Context(), httputil.GetUserID(r.Context()), id, memberID, input); err != nil {
		respondProjectError(w, err)
		return
	}
	httputil.RespondJSON(w, http.StatusOK, map[string]string{"status": "actualizado"})
}

func (h *Handler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.RespondValidationError(w, "id invalido")
		return
	}
	memberID, err := strconv.ParseInt(chi.URLParam(r, "userID"), 10, 64)
	if err != nil {
		httputil.RespondValidationError(w, "usuario invalido")
		return
	}
	if err := h.svc.RemoveMember(r.Context(), httputil.GetUserID(r.Context()), id, memberID); err != nil {
		respondProjectError(w, err)
		return
	}
	httputil.RespondJSON(w, http.StatusOK, map[string]string{"status": "revocado"})
}

func (h *Handler) Versions(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httputil.RespondValidationError(w, "id invalido")
		return
	}
	versions, err := h.svc.Versions(r.Context(), httputil.GetUserID(r.Context()), id)
	if err != nil {
		respondProjectError(w, err)
		return
	}
	httputil.RespondJSON(w, http.StatusOK, versions)
}

func respondProjectError(w http.ResponseWriter, err error) {
	if IsValidationError(err) {
		httputil.RespondValidationError(w, ValidationErrorMessage(err))
		return
	}
	if IsConflictError(err) {
		httputil.RespondConflict(w, "revision remota modificada")
		return
	}
	if IsNotFoundError(err) {
		httputil.RespondNotFound(w, "proyecto no encontrado")
		return
	}
	httputil.RespondInternalError(w)
}
