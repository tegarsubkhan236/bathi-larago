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
	Create(context.Context, string, string, []int64) error
	CanUpdate(models.Role) error
	CanManagePermissions(models.Role) error
	Update(context.Context, models.Role, string, bool, []int64) error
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

func (s *roleService) Create(ctx context.Context, name, slug string, permissionIDs []int64) error {
	slug = strings.ToLower(strings.TrimSpace(slug))
	if !validSlug(slug) {
		return ErrInvalid
	}
	if err := s.checkPermissions(ctx, permissionIDs); err != nil {
		return err
	}
	role := models.Role{Name: strings.TrimSpace(name), Slug: slug, IsActive: true}
	return s.store.Transaction(ctx, func(ctx context.Context) error {
		if err := s.store.CreateRole(ctx, &role); err != nil {
			return err
		}
		return s.store.SyncGrants(ctx, role.ID, permissionIDs)
	})
}

// Update renames and toggles custom roles; system roles keep their name and status and only change permissions.
func (s *roleService) Update(ctx context.Context, role models.Role, name string, active bool, permissionIDs []int64) error {
	if err := s.CanManagePermissions(role); err != nil {
		return err
	}
	if err := s.checkPermissions(ctx, permissionIDs); err != nil {
		return err
	}
	return s.store.Transaction(ctx, func(ctx context.Context) error {
		if s.CanUpdate(role) == nil {
			role.Name, role.IsActive = strings.TrimSpace(name), active
			if err := s.store.SaveRole(ctx, &role); err != nil {
				return err
			}
		}
		return s.store.SyncGrants(ctx, role.ID, permissionIDs)
	})
}

func (s *roleService) checkPermissions(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	count, err := s.store.CountPermissions(ctx, ids)
	if err != nil {
		return err
	}
	if count != len(uniqueIDs(ids)) {
		return ErrInvalid
	}
	return nil
}

func uniqueIDs(ids []int64) []int64 {
	seen := make(map[int64]bool, len(ids))
	unique := make([]int64, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}
	return unique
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
