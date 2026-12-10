package server

import (
	"net/http"

	"cloudbin-api-gateway/internal/config"
	"cloudbin-shared/response"
)

func registerRoutes(mux *http.ServeMux, cfg config.Config, auth, objects http.Handler) {
	mux.Handle("POST /api/auth/register", auth)
	mux.Handle("POST /api/auth/register/verify", auth)
	mux.Handle("POST /api/auth/login", auth)
	mux.Handle("POST /api/auth/forgot-password", auth)
	mux.Handle("POST /api/auth/forgot-password/verify", auth)

	owner := requireJWT(cfg, objects)
	mux.Handle("/api/objects", owner)
	mux.Handle("GET /api/objects/{key...}", optionalJWT(cfg, objects))
	mux.Handle("/api/objects/{key...}", owner)
	mux.Handle("/api/admin/objects/{key...}", owner)
}

func stripIdentityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Del("X-User-ID")
		r.Header.Del("X-User-Role")
		next.ServeHTTP(w, r)
	})
}

func setIdentityHeaders(r *http.Request, claims *TokenClaims) {
	r.Header.Set("X-User-ID", claims.UserID)
	r.Header.Set("X-User-Role", claims.Role)
}

func requireJWT(cfg config.Config, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, err := validateBearerJWT(r.Header.Get("Authorization"), cfg.JWTSecret, cfg.JWTIssuer)
		if err != nil {
			response.Error(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		setIdentityHeaders(r, claims)
		next.ServeHTTP(w, r)
	})
}

func optionalJWT(cfg config.Config, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			response.Error(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		if authHeader := r.Header.Get("Authorization"); authHeader != "" {
			claims, err := validateBearerJWT(authHeader, cfg.JWTSecret, cfg.JWTIssuer)
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			setIdentityHeaders(r, claims)
		}
		next.ServeHTTP(w, r)
	})
}
