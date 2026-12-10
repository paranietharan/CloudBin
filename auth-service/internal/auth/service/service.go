package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"math/big"
	"strings"
	"time"

	"cloudbin-auth-service/internal/auth/model"
	"cloudbin-auth-service/internal/auth/repository"
	"cloudbin-auth-service/internal/email"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrValidation         = errors.New("validation error")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrNotVerified        = errors.New("user is not verified")
	ErrInactiveOrDeleted  = errors.New("user is inactive or deleted")
	ErrInvalidOTP         = errors.New("invalid otp")
	ErrOTPExpired         = errors.New("otp expired or invalid temp token")
	ErrInvalidPurpose     = errors.New("invalid otp purpose")
	ErrEmailExists        = errors.New("email already exists")
	ErrEmailNotFound      = errors.New("email not found")
)

type Config struct {
	JWTSecret string
	JWTIssuer string
	JWTTTL    time.Duration
	DEVMode   bool
	SMTP      email.SMTPConfig
}

type UserRepository interface {
	UserExistsByEmail(ctx context.Context, email string) (bool, error)
	CreateUser(ctx context.Context, email, passwordHash, role string) (uuid.UUID, error)
	GetAuthUserByEmail(ctx context.Context, email string) (model.AuthUser, error)
	UpdatePasswordByEmail(ctx context.Context, email, passwordHash string) (bool, error)
}

type OTPStore interface {
	Save(ctx context.Context, tempToken string, payload model.OTPPayload) error
	Get(ctx context.Context, tempToken string) (model.OTPPayload, error)
	Delete(ctx context.Context, tempToken string) error
}

type Service struct {
	repo         UserRepository
	otpStore     OTPStore
	jwtSecret    string
	jwtIssuer    string
	jwtTTL       time.Duration
	devMode      bool
	emailService *email.EmailService
}

func New(repo UserRepository, otpStore OTPStore, cfg Config) *Service {
	if cfg.JWTTTL <= 0 {
		cfg.JWTTTL = 24 * time.Hour
	}
	return &Service{
		repo:         repo,
		otpStore:     otpStore,
		jwtSecret:    cfg.JWTSecret,
		jwtIssuer:    cfg.JWTIssuer,
		jwtTTL:       cfg.JWTTTL,
		devMode:      cfg.DEVMode,
		emailService: email.NewEmailService(cfg.SMTP),
	}
}

func (s *Service) BeginRegistration(ctx context.Context, emailAddr, password string) (string, error) {
	emailAddr = strings.TrimSpace(strings.ToLower(emailAddr))
	if emailAddr == "" || len(password) < 6 {
		return "", fmt.Errorf("%w: email and password(min 6 chars) are required", ErrValidation)
	}

	exists, err := s.repo.UserExistsByEmail(ctx, emailAddr)
	if err != nil {
		return "", err
	}
	if exists {
		return "", ErrEmailExists
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	payload := model.OTPPayload{Purpose: "register", Email: emailAddr, PasswordHash: string(hash)}
	return s.beginOTP(ctx, payload, s.emailService.SendAccountCreationOTPEmail)
}

func (s *Service) VerifyRegistrationOTP(ctx context.Context, tempToken, otpCode string) (uuid.UUID, error) {
	payload, err := s.verifyOTP(ctx, tempToken, otpCode, "register")
	if err != nil {
		return uuid.Nil, err
	}

	id, err := s.repo.CreateUser(ctx, payload.Email, payload.PasswordHash, "user")
	if err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return uuid.Nil, ErrEmailExists
		}
		return uuid.Nil, err
	}
	_ = s.otpStore.Delete(ctx, tempToken)

	if s.emailService.IsConfigured() {
		if err := s.emailService.SendAccountCreatedEmail(payload.Email); err != nil {
			log.Printf("warning: failed to send account created email to %s: %v", payload.Email, err)
		}
	}

	return id, nil
}

func (s *Service) BeginForgotPassword(ctx context.Context, emailAddr string) (string, error) {
	emailAddr = strings.TrimSpace(strings.ToLower(emailAddr))
	if emailAddr == "" {
		return "", fmt.Errorf("%w: email is required", ErrValidation)
	}

	exists, err := s.repo.UserExistsByEmail(ctx, emailAddr)
	if err != nil {
		return "", err
	}
	if !exists {
		return "", ErrEmailNotFound
	}

	payload := model.OTPPayload{Purpose: "forgot_password", Email: emailAddr}
	return s.beginOTP(ctx, payload, s.emailService.SendForgotPasswordEmail)
}

func (s *Service) VerifyForgotPasswordOTP(ctx context.Context, tempToken, otpCode, newPassword string) error {
	if len(newPassword) < 6 {
		return fmt.Errorf("%w: new_password(min 6 chars) is required", ErrValidation)
	}

	payload, err := s.verifyOTP(ctx, tempToken, otpCode, "forgot_password")
	if err != nil {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	updated, err := s.repo.UpdatePasswordByEmail(ctx, payload.Email, string(hash))
	if err != nil {
		return err
	}
	if !updated {
		return ErrEmailNotFound
	}

	_ = s.otpStore.Delete(ctx, tempToken)
	return nil
}

func (s *Service) beginOTP(ctx context.Context, payload model.OTPPayload, send func(string, string) error) (string, error) {
	code, err := generateOTP()
	if err != nil {
		return "", err
	}
	payload.OTP = code
	tempToken := uuid.NewString()
	if err := s.otpStore.Save(ctx, tempToken, payload); err != nil {
		return "", err
	}

	sent := false
	if s.emailService.IsConfigured() {
		if err := send(payload.Email, code); err != nil {
			log.Printf("warning: failed to send %s OTP email to %s: %v", payload.Purpose, payload.Email, err)
		} else {
			sent = true
		}
	}
	if s.devMode || !sent {
		log.Printf("%s otp for %s: %s (email_sent=%t)", payload.Purpose, payload.Email, code, sent)
	} else {
		log.Printf("%s otp sent for %s", payload.Purpose, payload.Email)
	}
	return tempToken, nil
}

func (s *Service) verifyOTP(ctx context.Context, tempToken, code, purpose string) (model.OTPPayload, error) {
	payload, err := s.otpStore.Get(ctx, tempToken)
	if errors.Is(err, redis.Nil) {
		return model.OTPPayload{}, ErrOTPExpired
	}
	if err != nil {
		return model.OTPPayload{}, err
	}
	if payload.Purpose != purpose {
		return model.OTPPayload{}, ErrInvalidPurpose
	}
	if strings.TrimSpace(payload.OTP) != strings.TrimSpace(code) {
		return model.OTPPayload{}, ErrInvalidOTP
	}
	return payload, nil
}

func (s *Service) Login(ctx context.Context, email, password string) (string, string, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	user, err := s.repo.GetAuthUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", "", ErrInvalidCredentials
		}
		return "", "", err
	}
	if !user.IsVerified {
		return "", "", ErrNotVerified
	}
	if !user.IsActive || user.IsDeleted {
		return "", "", ErrInactiveOrDeleted
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", "", ErrInvalidCredentials
	}

	token, err := s.issueToken(user.ID.String(), user.Role, uuid.NewString())
	if err != nil {
		return "", "", err
	}
	return token, user.ID.String(), nil
}

func (s *Service) issueToken(userID, role, tokenID string) (string, error) {
	now := time.Now().UTC()
	exp := now.Add(s.jwtTTL)

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  userID,
		"iss":  s.jwtIssuer,
		"jti":  tokenID,
		"role": role,
		"iat":  now.Unix(),
		"exp":  exp.Unix(),
	})

	return t.SignedString([]byte(s.jwtSecret))
}

func generateOTP() (string, error) {
	b := make([]byte, 6)
	for i := 0; i < len(b); i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		b[i] = byte('0' + n.Int64())
	}
	return string(b), nil
}
