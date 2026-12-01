package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"cloudbin-shared/response"
)

type createTokenRequest struct {
	TokenName string `json:"token_name"`
}

func (h *HTTP) handleCreateToken(w http.ResponseWriter, r *http.Request, p principal) {
	var req createTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	token, exp, err := h.svc.CreateToken(ctx, p.UserID, p.Role, req.TokenName)
	if err != nil {
		h.mapError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, map[string]any{"token": token, "token_name": req.TokenName, "expires_at": exp})
}

func (h *HTTP) handleListTokens(w http.ResponseWriter, r *http.Request, p principal) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	tokens, err := h.svc.ListTokens(ctx, p.UserID)
	if err != nil {
		h.mapError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{"tokens": tokens})
}

func (h *HTTP) handleDeleteToken(w http.ResponseWriter, r *http.Request, p principal) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := h.svc.DeleteToken(ctx, p.UserID, r.PathValue("id")); err != nil {
		h.mapError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{"message": "token revoked"})
}
