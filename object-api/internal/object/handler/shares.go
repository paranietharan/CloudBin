package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"cloudbin-shared/response"
)

type shareLinkRequest struct {
	ExpiresInSecond int `json:"expires_in_seconds"`
}

func (h *HTTP) handleCreateShareLinkForKey(w http.ResponseWriter, r *http.Request, userID, key string) {
	seconds := 0
	if r.Body != nil && r.ContentLength > 0 {
		var req shareLinkRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err == nil {
			seconds = req.ExpiresInSecond
		}
	} else {
		if value, err := strconv.Atoi(r.URL.Query().Get("expires_in_seconds")); err == nil {
			seconds = value
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	var ttl time.Duration
	if seconds > 0 {
		ttl = time.Duration(seconds) * time.Second
	}
	token, expiresAt, err := h.svc.CreateTemporaryShareLink(ctx, userID, key, ttl)
	if err != nil {
		respondServiceError(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, map[string]any{
		"token":      token,
		"expires_at": expiresAt,
		"url":        "/api/shares/" + token,
	})
}

func (h *HTTP) handleDownloadByShareLink(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	rec, stream, err := h.svc.DownloadByShareToken(ctx, r.PathValue("token"))
	writeDownload(w, rec, stream, err)
}

func (h *HTTP) handlePublicDownload(w http.ResponseWriter, r *http.Request) {
	ownerID := strings.TrimSpace(r.URL.Query().Get("owner_id"))
	key := r.PathValue("key")
	if ownerID == "" || key == "" {
		response.Error(w, http.StatusBadRequest, "owner_id and object_key are required")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	rec, stream, err := h.svc.DownloadPublic(ctx, ownerID, key)
	writeDownload(w, rec, stream, err)
}
