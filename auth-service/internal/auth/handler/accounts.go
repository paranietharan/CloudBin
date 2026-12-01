package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"cloudbin-shared/response"
)

type credentialsRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type verifyOTPRequest struct {
	TempToken string `json:"temp_token"`
	OTP       string `json:"otp"`
}

type forgotPasswordRequest struct {
	Email string `json:"email"`
}

type forgotPasswordVerifyRequest struct {
	TempToken   string `json:"temp_token"`
	OTP         string `json:"otp"`
	NewPassword string `json:"new_password"`
}

func (h *HTTP) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req credentialsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	tempToken, err := h.svc.BeginRegistration(ctx, req.Email, req.Password)
	if err != nil {
		h.mapError(w, err)
		return
	}
	response.JSON(w, http.StatusAccepted, map[string]any{"message": "otp sent for registration", "temp_token": tempToken})
}

func (h *HTTP) handleVerifyRegisterOTP(w http.ResponseWriter, r *http.Request) {
	var req verifyOTPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	id, err := h.svc.VerifyRegistrationOTP(ctx, strings.TrimSpace(req.TempToken), strings.TrimSpace(req.OTP))
	if err != nil {
		h.mapError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, map[string]any{"message": "user created", "user_id": id.String()})
}

func (h *HTTP) handleForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req forgotPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	tempToken, err := h.svc.BeginForgotPassword(ctx, req.Email)
	if err != nil {
		h.mapError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{"message": "otp sent for password reset", "temp_token": tempToken})
}

func (h *HTTP) handleVerifyForgotPasswordOTP(w http.ResponseWriter, r *http.Request) {
	var req forgotPasswordVerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	err := h.svc.VerifyForgotPasswordOTP(ctx, strings.TrimSpace(req.TempToken), strings.TrimSpace(req.OTP), req.NewPassword)
	if err != nil {
		h.mapError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{"message": "password updated"})
}

func (h *HTTP) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req credentialsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	token, userID, err := h.svc.Login(ctx, req.Email, req.Password)
	if err != nil {
		h.mapError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{"token": token, "user_id": userID})
}
