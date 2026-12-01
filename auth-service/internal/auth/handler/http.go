package handler

import (
	"errors"
	"net/http"
	"strings"

	"cloudbin-auth-service/internal/auth/service"
	"cloudbin-shared/response"

	"github.com/golang-jwt/jwt/v5"
)

type HTTP struct {
	svc       *service.Service
	jwtSecret string
	jwtIssuer string
}

type principal struct {
	UserID string
	Role   string
}

type authenticatedHandler func(http.ResponseWriter, *http.Request, principal)

func NewHTTP(svc *service.Service, jwtSecret, jwtIssuer string) *HTTP {
	return &HTTP{svc: svc, jwtSecret: jwtSecret, jwtIssuer: jwtIssuer}
}

func (h *HTTP) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/healthz", h.handleHealth)

	mux.HandleFunc("POST /api/auth/register", h.handleRegister)
	mux.HandleFunc("POST /api/auth/register/verify", h.handleVerifyRegisterOTP)
	mux.HandleFunc("POST /api/auth/login", h.handleLogin)
	mux.HandleFunc("POST /api/auth/forgot-password", h.handleForgotPassword)
	mux.HandleFunc("POST /api/auth/forgot-password/verify", h.handleVerifyForgotPasswordOTP)
	mux.HandleFunc("GET /api/auth/tokens", h.authMiddleware(h.handleListTokens))
	mux.HandleFunc("POST /api/auth/tokens", h.authMiddleware(h.handleCreateToken))
	mux.HandleFunc("DELETE /api/auth/tokens/{id}", h.authMiddleware(h.handleDeleteToken))
}

func (h *HTTP) handleHealth(w http.ResponseWriter, _ *http.Request) {
	response.JSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (h *HTTP) authMiddleware(next authenticatedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		token := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer"))
		if token == "" {
			response.Error(w, http.StatusUnauthorized, "missing bearer token")
			return
		}
		claims := jwt.MapClaims{}
		_, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
			if t.Method != jwt.SigningMethodHS256 {
				return nil, errors.New("unexpected signing method")
			}
			return []byte(h.jwtSecret), nil
		})
		if err != nil {
			response.Error(w, http.StatusUnauthorized, "invalid token")
			return
		}
		subject, _ := claims["sub"].(string)
		issuer, _ := claims["iss"].(string)
		role, _ := claims["role"].(string)
		jti, _ := claims["jti"].(string)
		if subject == "" || issuer != h.jwtIssuer {
			response.Error(w, http.StatusUnauthorized, "invalid token issuer")
			return
		}
		if jti != "" && h.svc.IsTokenRevoked(r.Context(), jti) {
			response.Error(w, http.StatusUnauthorized, "token has been revoked")
			return
		}
		next(w, r, principal{UserID: subject, Role: role})
	}
}

func (h *HTTP) mapError(w http.ResponseWriter, err error) {
	switch {
	case err == nil:
		return
	case errors.Is(err, service.ErrEmailExists):
		response.Error(w, http.StatusConflict, err.Error())
	case errors.Is(err, service.ErrEmailNotFound), errors.Is(err, service.ErrTokenNotFound):
		response.Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrInvalidCredentials), errors.Is(err, service.ErrInvalidOTP):
		response.Error(w, http.StatusUnauthorized, err.Error())
	case errors.Is(err, service.ErrNotVerified), errors.Is(err, service.ErrInactiveOrDeleted):
		response.Error(w, http.StatusForbidden, err.Error())
	case errors.Is(err, service.ErrOTPExpired), errors.Is(err, service.ErrInvalidPurpose):
		response.Error(w, http.StatusBadRequest, err.Error())
	default:
		if strings.Contains(err.Error(), "required") {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal server error")
	}
}
