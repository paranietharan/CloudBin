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

	tokens := requireJWT(cfg, auth)
	mux.Handle("GET /api/auth/tokens", tokens)
	mux.Handle("POST /api/auth/tokens", tokens)
	mux.Handle("DELETE /api/auth/tokens/{id}", tokens)

	owner := requireJWT(cfg, objects)
	mux.Handle("/api/objects", owner)
	mux.Handle("/api/objects/{key...}", owner)
	mux.Handle("/api/admin/objects/{key...}", owner)
	mux.Handle("GET /api/shares/{token}", objects)
	mux.Handle("GET /api/public/objects/{key...}", objects)
}

func stripIdentityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Del("X-User-ID")
		r.Header.Del("X-User-Role")
		r.Header.Del("X-Token-JTI")
		next.ServeHTTP(w, r)
	})
}

func requireJWT(cfg config.Config, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, err := validateBearerJWT(r.Header.Get("Authorization"), cfg.JWTSecret, cfg.JWTIssuer)
		if err != nil {
			response.Error(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		r.Header.Set("X-User-ID", claims.UserID)
		r.Header.Set("X-User-Role", claims.Role)
		r.Header.Set("X-Token-JTI", claims.JTI)
		next.ServeHTTP(w, r)
	})
}
