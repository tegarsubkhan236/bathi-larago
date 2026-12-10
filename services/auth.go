package services

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"slices"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/mail"
	"go.laravel.com/rate"

	"app/models"
	"app/repositories"
)

var ErrInvalidOTP = errors.New("invalid or expired OTP")
var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrOTPDeliveryUnavailable = errors.New("OTP delivery unavailable")

type Authentication interface {
	SendOTP(context.Context, string, string) error
	VerifyOTP(context.Context, string, string, string) (models.User, error)
	VerifyPassword(context.Context, string, string, string) (models.User, error)
}

type authenticationService struct{ store repositories.Auth }

var _ Authentication = (*authenticationService)(nil)

func NewAuthentication(store repositories.Auth) Authentication {
	return &authenticationService{store: store}
}

func (s *authenticationService) SendOTP(ctx context.Context, email, ip string) error {
	email = normalizeEmail(email)
	cfg := config.From(ctx)
	if !localAuthentication(ctx) && (cfg.Mail.Mailer == "log" ||
		(cfg.Mail.Mailer == "failover" && slices.Contains(cfg.Mail.Failover, "log"))) {
		return ErrOTPDeliveryUnavailable
	}
	if _, err := rate.Attempt(ctx, "otp-send-ip:"+ip, rate.PerMinute(10)); err != nil {
		return err
	}
	if _, err := rate.Attempt(ctx, "otp-send-email:"+email, rate.PerMinute(1)); err != nil {
		return err
	}
	if !loginEmailAllowed(ctx, email) {
		return nil
	}
	user, err := s.store.ActiveUserByEmail(ctx, email)
	if err != nil {
		return nil
	}
	digits, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return err
	}
	code := fmt.Sprintf("%06d", digits.Int64())
	encoded, err := hash.Make(ctx, code)
	if err != nil {
		return err
	}
	now := date.Now(ctx)
	challenge := models.LoginOTP{UserID: user.ID, CodeHash: encoded, ExpiresAt: now.Add(5 * time.Minute)}
	if err := s.store.ReplaceOTP(ctx, &challenge, now); err != nil {
		return err
	}
	return mail.To(mail.Addr(user.Email)).Send(ctx, mail.Message{Subject: "Kode masuk Bathi", Text: "Kode masuk Anda: " + code + ". Berlaku lima menit."})
}

func (s *authenticationService) VerifyOTP(ctx context.Context, email, code, ip string) (models.User, error) {
	email = normalizeEmail(email)
	if _, err := rate.Attempt(ctx, "otp-verify-ip:"+ip, rate.PerMinute(30)); err != nil {
		return models.User{}, err
	}
	if _, err := rate.Attempt(ctx, "otp-verify-email:"+email, rate.PerMinute(5)); err != nil {
		return models.User{}, err
	}
	if !loginEmailAllowed(ctx, email) {
		return models.User{}, ErrInvalidOTP
	}
	user, err := s.store.ActiveUserByEmail(ctx, email)
	if err != nil {
		return models.User{}, ErrInvalidOTP
	}
	challenge, err := s.store.LatestOTP(ctx, user.ID)
	if err != nil {
		return models.User{}, ErrInvalidOTP
	}
	now := date.Now(ctx)
	if challenge.Attempts >= 5 || !now.Before(challenge.ExpiresAt) {
		return models.User{}, ErrInvalidOTP
	}
	if !hash.Check(code, challenge.CodeHash) {
		if err := s.store.AdvanceOTP(ctx, challenge.ID, now); err != nil {
			return models.User{}, err
		}
		return models.User{}, ErrInvalidOTP
	}
	updated, err := s.store.ConsumeOTP(ctx, challenge, now)
	if err != nil {
		return models.User{}, err
	}
	if updated != 1 {
		return models.User{}, ErrInvalidOTP
	}
	if user.EmailVerifiedAt == nil {
		user.EmailVerifiedAt = &now
	}
	return user, nil
}

func (s *authenticationService) VerifyPassword(ctx context.Context, email, password, ip string) (models.User, error) {
	email = normalizeEmail(email)
	if _, err := rate.Attempt(ctx, "password-login-ip:"+ip, rate.PerMinute(30)); err != nil {
		return models.User{}, err
	}
	key := "password-login-email:" + email
	if _, err := rate.Attempt(ctx, key, rate.PerMinute(5)); err != nil {
		return models.User{}, err
	}
	if !loginEmailAllowed(ctx, email) {
		return models.User{}, ErrInvalidCredentials
	}
	user, err := s.store.ActiveUserByEmail(ctx, email)
	if err != nil || !hash.Check(password, user.Password) {
		return models.User{}, ErrInvalidCredentials
	}
	_ = rate.Clear(ctx, key)
	return user, nil
}

func localAuthentication(ctx context.Context) bool {
	env := config.From(ctx).App.Env
	return env == config.Local || env == config.Testing
}

func loginEmailAllowed(ctx context.Context, email string) bool {
	return localAuthentication(ctx) || !strings.HasSuffix(email, "@bathi.test")
}
