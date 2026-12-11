package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"

	"go.laravel.com/hash"

	"app/models"
	"app/repositories"
)

var ErrNotFound = errors.New("resource not found")
var ErrInvalid = errors.New("invalid resource")
var ErrForbidden = errors.New("forbidden")

type Access interface {
	EmailExists(context.Context, string) (bool, error)
	CreateBusiness(context.Context, string, string) error
	CreateAdmin(context.Context, string, string, int64, int64) error
	AssignAdminBusiness(context.Context, string, int64) error
	AssignAdminOutlet(context.Context, string, int64, int64) error
	CreateOutlet(context.Context, *models.User, int64, string) error
	CreateStaff(context.Context, int64, int64, string, string, int64) error
	Business(context.Context, int64) (models.Business, error)
}

type accessService struct {
	store         repositories.Access
	authorization Authorization
}

var _ Access = (*accessService)(nil)

func NewAccess(store repositories.Access, authorization Authorization) Access {
	return &accessService{store: store, authorization: authorization}
}

func (s *accessService) CreateBusiness(ctx context.Context, name, kind string) error {
	business := models.Business{Name: name, Kind: kind, IsActive: true}
	return s.store.CreateBusiness(ctx, &business)
}

func (s *accessService) Business(ctx context.Context, id int64) (models.Business, error) {
	business, err := s.store.ActiveBusiness(ctx, id)
	if err != nil {
		return business, ErrNotFound
	}
	return business, nil
}

func (s *accessService) role(ctx context.Context, id int64) (models.Role, error) {
	role, err := s.store.RoleByID(ctx, id)
	if err != nil {
		return role, ErrInvalid
	}
	return role, nil
}

func (s *accessService) CreateAdmin(ctx context.Context, name, email string, businessID, roleID int64) error {
	if _, err := s.Business(ctx, businessID); err != nil {
		return err
	}
	role, err := s.store.ActiveAdminRole(ctx, roleID)
	if err != nil || !adminRoleAllowed(role) {
		return ErrInvalid
	}
	password, err := randomPassword(ctx)
	if err != nil {
		return err
	}
	user := models.User{Name: name, Email: normalizeEmail(email), Password: password, RoleID: role.ID, IsAdmin: true, IsActive: true}
	return s.store.Transaction(ctx, func(ctx context.Context) error {
		if err := s.store.CreateUser(ctx, &user); err != nil {
			return err
		}
		assignment := models.BusinessAssignment(user.ID, businessID)
		return s.store.CreateAssignment(ctx, &assignment)
	})
}

func (s *accessService) AssignAdminBusiness(ctx context.Context, email string, businessID int64) error {
	if _, err := s.Business(ctx, businessID); err != nil {
		return err
	}
	user, err := s.store.AdminByEmail(ctx, email)
	if err != nil {
		return ErrNotFound
	}
	exists, err := s.store.BusinessAssignmentExists(ctx, user.ID, businessID)
	if err != nil || exists {
		return err
	}
	assignment := models.BusinessAssignment(user.ID, businessID)
	return s.store.CreateAssignment(ctx, &assignment)
}

func (s *accessService) AssignAdminOutlet(ctx context.Context, email string, businessID, outletID int64) error {
	user, err := s.store.AdminByEmail(ctx, email)
	if err != nil {
		return ErrNotFound
	}
	super, err := s.authorization.IsSuperAdmin(ctx, &user)
	if err != nil {
		return err
	}
	if super {
		return ErrForbidden
	}
	assigned, err := s.store.BusinessAssignmentExists(ctx, user.ID, businessID)
	if err != nil {
		return err
	}
	if !assigned {
		return ErrNotFound
	}
	if _, err := s.store.ActiveOutlet(ctx, businessID, outletID); err != nil {
		return ErrNotFound
	}
	exists, err := s.store.OutletAssignmentExists(ctx, user.ID, businessID, outletID)
	if err != nil || exists {
		return err
	}
	assignment := models.OutletAssignment(user.ID, businessID, outletID, false)
	return s.store.CreateAssignment(ctx, &assignment)
}

func (s *accessService) CreateOutlet(ctx context.Context, actor *models.User, businessID int64, name string) error {
	if _, err := s.Business(ctx, businessID); err != nil {
		return err
	}
	outlet := models.Outlet{BusinessID: businessID, Name: name, IsActive: true}
	return s.store.Transaction(ctx, func(ctx context.Context) error {
		if err := s.store.CreateOutlet(ctx, &outlet); err != nil {
			return err
		}
		if actor == nil || !actor.IsAdmin {
			return nil
		}
		super, err := s.authorization.IsSuperAdmin(ctx, actor)
		if err != nil || super {
			return err
		}
		assignment := models.OutletAssignment(actor.ID, businessID, outlet.ID, false)
		return s.store.CreateAssignment(ctx, &assignment)
	})
}

func (s *accessService) CreateStaff(ctx context.Context, businessID, outletID int64, name, email string, roleID int64) error {
	business, err := s.Business(ctx, businessID)
	if err != nil {
		return err
	}
	role, err := s.role(ctx, roleID)
	if err != nil || !staffRoleAllowed(business, role) {
		return ErrInvalid
	}
	if _, err := s.store.ActiveOutlet(ctx, businessID, outletID); err != nil {
		return ErrNotFound
	}
	password, err := randomPassword(ctx)
	if err != nil {
		return err
	}
	user := models.User{Name: name, Email: normalizeEmail(email), Password: password, RoleID: role.ID, IsActive: true}
	return s.store.Transaction(ctx, func(ctx context.Context) error {
		if err := s.store.CreateUser(ctx, &user); err != nil {
			return err
		}
		assignment := models.OutletAssignment(user.ID, businessID, outletID, true)
		return s.store.CreateAssignment(ctx, &assignment)
	})
}

func adminRoleAllowed(role models.Role) bool {
	return role.IsActive && (role.Slug == models.Admin || !role.IsSystem)
}

func staffRoleAllowed(business models.Business, role models.Role) bool {
	if role.Slug == models.SuperAdmin || role.Slug == models.Admin {
		return false
	}
	if business.Kind == models.Retail {
		return role.Slug != models.Kitchen && role.Slug != models.Service
	}
	return business.Kind != models.FoodBeverage || role.Slug != models.Sales
}

func normalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

func randomPassword(ctx context.Context) (string, error) {
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return "", err
	}
	return hash.Make(ctx, hex.EncodeToString(secret[:]))
}

func (s *accessService) EmailExists(ctx context.Context, email string) (bool, error) {
	return s.store.EmailExists(ctx, email)
}
