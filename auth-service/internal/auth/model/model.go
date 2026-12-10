package model

import "github.com/google/uuid"

type AuthUser struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	Role         string
	IsVerified   bool
	IsActive     bool
	IsDeleted    bool
}

type OTPPayload struct {
	Purpose      string `json:"purpose"`
	Email        string `json:"email"`
	PasswordHash string `json:"password_hash,omitempty"`
	OTP          string `json:"otp"`
}
