package services

import (
	"context"
	"errors"
	"strings"

	"app/models"
	"app/repositories"
)

var ErrAlreadyExists = errors.New("a super admin already exists")

type Bootstrap interface {
	CreateSuperAdmin(context.Context, string, string) error
}

type bootstrapService struct{ store repositories.Bootstrap }

var _ Bootstrap = (*bootstrapService)(nil)

func NewBootstrap(store repositories.Bootstrap) Bootstrap { return &bootstrapService{store: store} }

func (s *bootstrapService) CreateSuperAdmin(ctx context.Context, name, email string) error {
	email = normalizeEmail(email)
	if email == "" || !strings.Contains(email, "@") {
		return ErrInvalid
	}
	role, err := s.store.SuperAdminRole(ctx)
	if err != nil {
		return err
	}
	exists, err := s.store.SuperAdminExists(ctx, role.ID)
	if err != nil {
		return err
	}
	if exists {
		return ErrAlreadyExists
	}
	password, err := randomPassword(ctx)
	if err != nil {
		return err
	}
	user := models.User{Name: name, Email: email, Password: password, RoleID: role.ID, IsAdmin: true, IsActive: true}
	return s.store.CreateUser(ctx, &user)
}
