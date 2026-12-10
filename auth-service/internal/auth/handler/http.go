package handler

import (
	"errors"
	"net/http"

	"cloudbin-auth-service/internal/auth/service"
	"cloudbin-shared/response"
)

type HTTP struct {
	svc *service.Service
}

func NewHTTP(svc *service.Service) *HTTP {
	return &HTTP{svc: svc}
}

func (h *HTTP) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/healthz", h.handleHealth)

	mux.HandleFunc("POST /api/auth/register", h.handleRegister)
	mux.HandleFunc("POST /api/auth/register/verify", h.handleVerifyRegisterOTP)
	mux.HandleFunc("POST /api/auth/login", h.handleLogin)
	mux.HandleFunc("POST /api/auth/forgot-password", h.handleForgotPassword)
	mux.HandleFunc("POST /api/auth/forgot-password/verify", h.handleVerifyForgotPasswordOTP)
}

func (h *HTTP) handleHealth(w http.ResponseWriter, _ *http.Request) {
	response.JSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (h *HTTP) mapError(w http.ResponseWriter, err error) {
	switch {
	case err == nil:
		return
	case errors.Is(err, service.ErrEmailExists):
		response.Error(w, http.StatusConflict, err.Error())
	case errors.Is(err, service.ErrEmailNotFound):
		response.Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrInvalidCredentials), errors.Is(err, service.ErrInvalidOTP):
		response.Error(w, http.StatusUnauthorized, err.Error())
	case errors.Is(err, service.ErrNotVerified), errors.Is(err, service.ErrInactiveOrDeleted):
		response.Error(w, http.StatusForbidden, err.Error())
	case errors.Is(err, service.ErrOTPExpired), errors.Is(err, service.ErrInvalidPurpose), errors.Is(err, service.ErrValidation):
		response.Error(w, http.StatusBadRequest, err.Error())
	default:
		response.Error(w, http.StatusInternalServerError, "internal server error")
	}
}
