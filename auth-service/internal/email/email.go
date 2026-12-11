package email

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"log"

	"gopkg.in/gomail.v2"
)

//go:embed template/*.html
var templatesFS embed.FS

type SMTPConfig struct {
	Host      string
	Port      int
	User      string
	Password  string
	FromEmail string
	FromName  string
}

type EmailService struct {
	cfg       SMTPConfig
	templates *template.Template
}

func NewEmailService(cfg SMTPConfig) *EmailService {
	if cfg.Host == "" {
		cfg.Host = "smtp.gmail.com"
	}
	if cfg.Port <= 0 {
		cfg.Port = 587
	}
	if cfg.FromEmail == "" {
		cfg.FromEmail = cfg.User
	}
	if cfg.FromName == "" {
		cfg.FromName = "CloudBin"
	}

	tmpl, err := template.ParseFS(templatesFS, "template/*.html")
	if err != nil {
		log.Printf("warning: failed to parse embedded email templates: %v", err)
	}

	return &EmailService{
		cfg:       cfg,
		templates: tmpl,
	}
}

func (s *EmailService) IsConfigured() bool {
	if s == nil || s.cfg.Host == "" || s.cfg.Port <= 0 || s.cfg.FromEmail == "" {
		return false
	}
	// If either credential is provided, require both; empty credentials allow unauthenticated relays like Mailpit.
	return (s.cfg.User == "") == (s.cfg.Password == "")
}

func (s *EmailService) SendAccountCreationOTPEmail(toEmail, otpCode string) error {
	return s.sendTemplate(toEmail, "CloudBin account verification", "user-creation-otp-template.html", map[string]string{"OTP": otpCode})
}

func (s *EmailService) SendForgotPasswordEmail(toEmail, otpCode string) error {
	return s.sendTemplate(toEmail, "CloudBin forgot password", "forgot-password-email-template.html", map[string]string{"OTP": otpCode})
}

func (s *EmailService) SendAccountCreatedEmail(toEmail string) error {
	return s.sendTemplate(toEmail, "Welcome to CloudBin", "account-created-email-template.html", map[string]string{"SupportEmail": s.cfg.FromEmail})
}

func (s *EmailService) sendTemplate(toEmail, subject, name string, data map[string]string) error {
	if !s.IsConfigured() {
		return fmt.Errorf("email service is not configured")
	}
	htmlContent, err := s.renderTemplate(name, data)
	if err != nil {
		return err
	}

	m := gomail.NewMessage()
	m.SetAddressHeader("From", s.cfg.FromEmail, s.cfg.FromName)
	m.SetHeader("To", toEmail)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", htmlContent)

	d := gomail.NewDialer(s.cfg.Host, s.cfg.Port, s.cfg.User, s.cfg.Password)
	if err := d.DialAndSend(m); err != nil {
		return fmt.Errorf("send smtp email: %w", err)
	}

	return nil
}

func (s *EmailService) renderTemplate(name string, data any) (string, error) {
	if s.templates == nil {
		return "", fmt.Errorf("email templates unavailable")
	}
	var out bytes.Buffer
	if err := s.templates.ExecuteTemplate(&out, name, data); err != nil {
		return "", err
	}
	return out.String(), nil
}
