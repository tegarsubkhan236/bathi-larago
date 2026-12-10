package services

import (
	"context"
	"strings"

	"app/models"
	"app/repositories"
)

type RolePage struct {
	Roles       []models.Role
	Permissions []models.Permission
	Grants      []models.RolePermission
}

type Roles interface {
	Find(context.Context, int64) (models.Role, error)
	SlugExists(context.Context, string) (bool, error)
	List(context.Context) (RolePage, error)
	Create(context.Context, string, string) error
	CanUpdate(models.Role) error
	CanManagePermissions(models.Role) error
	Update(context.Context, models.Role, string, bool) error
	SetPermission(context.Context, models.Role, int64, bool) error
}

type roleService struct{ store repositories.Roles }

var _ Roles = (*roleService)(nil)

func NewRoles(store repositories.Roles) Roles { return &roleService{store: store} }

func (s *roleService) List(ctx context.Context) (RolePage, error) {
	var page RolePage
	var err error
	if page.Roles, err = s.store.AllRoles(ctx); err != nil {
		return page, err
	}
	if page.Permissions, err = s.store.AllPermissions(ctx); err != nil {
		return page, err
	}
	page.Grants, err = s.store.AllGrants(ctx)
	return page, err
}

func (s *roleService) Create(ctx context.Context, name, slug string) error {
	slug = strings.ToLower(strings.TrimSpace(slug))
	if !validSlug(slug) {
		return ErrInvalid
	}
	role := models.Role{Name: name, Slug: slug, IsActive: true}
	return s.store.CreateRole(ctx, &role)
}

func (s *roleService) Update(ctx context.Context, role models.Role, name string, active bool) error {
	if err := s.CanUpdate(role); err != nil {
		return err
	}
	role.Name, role.IsActive = name, active
	return s.store.SaveRole(ctx, &role)
}

func (s *roleService) SetPermission(ctx context.Context, role models.Role, permissionID int64, enabled bool) error {
	if err := s.CanManagePermissions(role); err != nil {
		return err
	}
	permissionExists, err := s.store.PermissionExists(ctx, permissionID)
	if err != nil {
		return err
	}
	if !permissionExists {
		return ErrNotFound
	}
	grantExists, err := s.store.GrantExists(ctx, role.ID, permissionID)
	if err != nil {
		return err
	}
	if enabled && !grantExists {
		grant := models.RolePermission{RoleID: role.ID, PermissionID: permissionID}
		return s.store.CreateGrant(ctx, &grant)
	}
	if !enabled && grantExists {
		return s.store.DeleteGrant(ctx, role.ID, permissionID)
	}
	return nil
}

func (s *roleService) CanUpdate(role models.Role) error {
	if role.IsSystem || role.Slug == models.SuperAdmin {
		return ErrForbidden
	}
	return nil
}

func (s *roleService) CanManagePermissions(role models.Role) error {
	if role.Slug == models.SuperAdmin {
		return ErrForbidden
	}
	return nil
}

func validSlug(value string) bool {
	if value == "" {
		return false
	}
	for _, char := range value {
		if char != '_' && char != '-' && (char < 'a' || char > 'z') && (char < '0' || char > '9') {
			return false
		}
	}
	return true
}

func (s *roleService) Find(ctx context.Context, id int64) (models.Role, error) {
	role, err := s.store.RoleByID(ctx, id)
	if err != nil {
		return role, ErrNotFound
	}
	return role, nil
}
func (s *roleService) SlugExists(ctx context.Context, slug string) (bool, error) {
	return s.store.SlugExists(ctx, slug)
}
