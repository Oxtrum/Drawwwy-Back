package httputil

import (
	"encoding/json"
	"net/http"
)

type Envelope struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Meta    interface{} `json:"meta"`
	Errors  interface{} `json:"errors"`
}

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func RespondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(Envelope{
		Success: status < 400,
		Data:    data,
		Meta:    nil,
		Errors:  nil,
	})
}

func respondError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(Envelope{
		Success: false,
		Data:    nil,
		Meta:    nil,
		Errors: []ErrorDetail{
			{Code: code, Message: message},
		},
	})
}

func RespondValidationError(w http.ResponseWriter, message string) {
	respondError(w, http.StatusBadRequest, "VALIDATION_ERROR", message)
}

func RespondNotFound(w http.ResponseWriter, message string) {
	respondError(w, http.StatusNotFound, "NOT_FOUND", message)
}

func RespondUnauthorized(w http.ResponseWriter, message string) {
	respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", message)
}

func RespondForbidden(w http.ResponseWriter, message string) {
	respondError(w, http.StatusForbidden, "FORBIDDEN", message)
}

func RespondConflict(w http.ResponseWriter, message string) {
	respondError(w, http.StatusConflict, "CONFLICT", message)
}

func RespondInternalError(w http.ResponseWriter) {
	respondError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "error interno del servidor")
}
