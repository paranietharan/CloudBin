package handler

import (
	"net/http"
	"strings"

	"cloudbin-object-api/internal/object/service"
	"cloudbin-shared/response"

	"github.com/redis/go-redis/v9"
)

type HTTP struct {
	svc         *service.Service
	jwtSecret   string
	jwtIssuer   string
	redisClient *redis.Client
	limiter     *fixedWindowLimiter
}

func NewHTTP(svc *service.Service, jwtSecret, jwtIssuer string, redisClient *redis.Client) *HTTP {
	return &HTTP{
		svc:         svc,
		jwtSecret:   jwtSecret,
		jwtIssuer:   jwtIssuer,
		redisClient: redisClient,
		limiter:     &fixedWindowLimiter{entries: make(map[string]windowCounter)},
	}
}

func (h *HTTP) RegisterRoutes(mux *http.ServeMux) {
	protected := func(path string, handle authenticatedHandler) {
		mux.HandleFunc(path, h.authMiddleware(handle))
	}
	mux.HandleFunc("/healthz", h.handleHealth)

	protected("GET /api/objects", h.listObjects)
	protected("POST /api/objects", h.createObject)
	mux.HandleFunc("GET /api/objects/{key...}", h.handleGetObject)
	protected("/api/objects/{key...}", h.handleObject)
	protected("/api/admin/objects/{key...}", h.handleAdminObject)
}

func (h *HTTP) handleHealth(w http.ResponseWriter, _ *http.Request) {
	response.JSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (h *HTTP) handleGetObject(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.Error(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	key := r.PathValue("key")
	if key == "" {
		http.NotFound(w, r)
		return
	}

	p, authenticated, err := h.authenticate(r)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, err.Error())
		return
	}

	ownerID := strings.TrimSpace(r.URL.Query().Get("owner_id"))
	if authenticated && (ownerID == "" || ownerID == p.UserID) {
		h.downloadObject(w, r, p.UserID, key)
		return
	}
	if ownerID != "" {
		h.downloadPublicObject(w, r, ownerID, key)
		return
	}
	response.Error(w, http.StatusUnauthorized, "missing bearer token")
}

func (h *HTTP) handleObject(w http.ResponseWriter, r *http.Request, p principal) {
	key := r.PathValue("key")
	if key == "" {
		http.NotFound(w, r)
		return
	}
	switch r.Method {
	case http.MethodPut:
		h.uploadObject(w, r, p.UserID, key)
		return
	case http.MethodDelete:
		h.deleteObject(w, r, p.UserID, key)
		return
	case http.MethodPatch:
		if object, ok := strings.CutSuffix(key, "/permission"); ok {
			h.handleObjectPermission(w, r, p.UserID, object)
			return
		}
	}
	response.Error(w, http.StatusMethodNotAllowed, "method not allowed")
}
