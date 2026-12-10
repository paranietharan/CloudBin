package handler

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"cloudbin-shared/response"

	"github.com/golang-jwt/jwt/v5"
)

type principal struct {
	UserID string
	Role   string
}

type authenticatedHandler func(http.ResponseWriter, *http.Request, principal)

func (h *HTTP) authMiddleware(next authenticatedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok, err := h.authenticate(r)
		if err != nil {
			response.Error(w, http.StatusUnauthorized, err.Error())
			return
		}
		if !ok {
			response.Error(w, http.StatusUnauthorized, "missing bearer token")
			return
		}
		next(w, r, p)
	}
}

func (h *HTTP) authenticate(r *http.Request) (principal, bool, error) {
	// Prefer verified headers from API Gateway if present
	if headerUserID := strings.TrimSpace(r.Header.Get("X-User-ID")); headerUserID != "" {
		role := strings.TrimSpace(r.Header.Get("X-User-Role"))
		if role == "" {
			role = "user"
		}
		return principal{UserID: headerUserID, Role: role}, true, nil
	}

	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if auth == "" {
		return principal{}, false, nil
	}
	scheme, rawToken, found := strings.Cut(auth, " ")
	token := strings.TrimSpace(rawToken)
	if !found || !strings.EqualFold(scheme, "Bearer") || token == "" {
		return principal{}, false, errors.New("missing bearer token")
	}
	claims := jwt.MapClaims{}
	_, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(h.jwtSecret), nil
	})
	if err != nil {
		return principal{}, false, errors.New("invalid token")
	}
	subject, _ := claims["sub"].(string)
	issuer, _ := claims["iss"].(string)
	role, _ := claims["role"].(string)
	if subject == "" || issuer != h.jwtIssuer {
		return principal{}, false, errors.New("invalid token issuer")
	}
	return principal{UserID: subject, Role: role}, true, nil
}

type windowCounter struct {
	windowStart time.Time
	count       int
}

type fixedWindowLimiter struct {
	mu      sync.Mutex
	entries map[string]windowCounter
}

func clientIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		first, _, _ := strings.Cut(xff, ",")
		if ip := strings.TrimSpace(first); ip != "" {
			return ip
		}
	}
	if host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr)); err == nil && host != "" {
		return host
	}
	return "unknown"
}

func (h *HTTP) allowByUserAndIP(r *http.Request, userID, action string, limit int, window time.Duration) bool {
	ip := clientIP(r)

	if h.redisClient != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		return h.allowRedis(ctx, fmt.Sprintf("ratelimit:user:%s:%s", userID, action), limit, window) &&
			h.allowRedis(ctx, fmt.Sprintf("ratelimit:ip:%s:%s", ip, action), limit, window)
	}

	return h.limiter.Allow(userID+":"+action, limit, window) && h.limiter.Allow(ip+":"+action, limit, window)
}

func (h *HTTP) allowRedis(ctx context.Context, key string, limit int, window time.Duration) bool {
	cnt, err := h.redisClient.Incr(ctx, key).Result()
	if err != nil {
		return true // Fail open on Redis error
	}
	if cnt == 1 {
		_ = h.redisClient.Expire(ctx, key, window).Err()
	}
	return cnt <= int64(limit)
}

func (l *fixedWindowLimiter) Allow(key string, limit int, window time.Duration) bool {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()

	// Periodic cleanup of stale entries to prevent memory leak
	if len(l.entries) > 1000 {
		for k, v := range l.entries {
			if now.Sub(v.windowStart) >= window*2 {
				delete(l.entries, k)
			}
		}
	}

	entry, ok := l.entries[key]
	if !ok || now.Sub(entry.windowStart) >= window {
		l.entries[key] = windowCounter{windowStart: now, count: 1}
		return true
	}

	if entry.count >= limit {
		return false
	}

	entry.count++
	l.entries[key] = entry
	return true
}
