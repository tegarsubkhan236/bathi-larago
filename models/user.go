package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	RoleID          int64      `json:"role_id"`
	IsAdmin         bool       `json:"is_admin" db:",default"`
	IsActive        bool       `json:"is_active" db:",default"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (User) TableName() string { return "cr_users" }

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
