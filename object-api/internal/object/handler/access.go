package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"cloudbin-shared/response"
)

type permissionRequest struct {
	Permission string `json:"permission"`
}

type visibilityRequest struct {
	Reason string `json:"reason"`
}

func (h *HTTP) handleObjectPermission(w http.ResponseWriter, r *http.Request, userID, key string) {
	if !h.allowByUserAndIP(r, userID, "permission", 60, time.Minute) {
		response.Error(w, http.StatusTooManyRequests, "rate limit exceeded for permission updates")
		return
	}

	perm := strings.TrimSpace(r.URL.Query().Get("permission"))
	if perm == "" && r.Body != nil && r.ContentLength > 0 {
		var req permissionRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err == nil {
			perm = strings.TrimSpace(req.Permission)
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	if err := h.svc.SetPermission(ctx, userID, key, perm); err != nil {
		respondServiceError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{"message": "permission set to " + perm, "permission": perm})
}

func (h *HTTP) handleObjectVisibility(w http.ResponseWriter, r *http.Request, actor principal, ownerID, key, reason string) {

	if r.Body != nil && r.ContentLength > 0 {
		var req visibilityRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err == nil && req.Reason != "" {
			reason = req.Reason
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	if err := h.svc.Hide(ctx, ownerID, key, actor.UserID, actor.Role, reason); err != nil {
		respondServiceError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{"message": "object hidden", "visibility": "hidden"})
}

func (h *HTTP) handleAdminObject(w http.ResponseWriter, r *http.Request, p principal) {
	if p.Role != "admin" && p.Role != "owner" {
		response.Error(w, http.StatusForbidden, "admin route requires admin or owner role")
		return
	}
	ownerID := strings.TrimSpace(r.URL.Query().Get("owner_id"))
	key := r.PathValue("key")
	if ownerID == "" || key == "" {
		response.Error(w, http.StatusBadRequest, "owner_id and object key are required")
		return
	}
	if r.Method == http.MethodDelete {
		h.deleteObject(w, r, ownerID, key)
		return
	}
	if object, ok := strings.CutSuffix(key, "/visibility"); ok && r.Method == http.MethodPatch {
		h.handleObjectVisibility(w, r, p, ownerID, object, "admin hide")
		return
	}
	response.Error(w, http.StatusMethodNotAllowed, "method not allowed")
}
