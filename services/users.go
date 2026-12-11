package services

import (
	"context"
	"sort"

	"app/models"
	"app/repositories"
)

type UserEntry struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`
	Email       string   `json:"email"`
	RoleID      int64    `json:"role_id"`
	RoleLabel   string   `json:"role_id_label"`
	RoleSlug    string   `json:"role_slug"`
	IsAdmin     bool     `json:"is_admin"`
	IsActive    bool     `json:"is_active"`
	OutletID    int64    `json:"outlet_id"`
	OutletLabel string   `json:"outlet_id_label"`
	Outlets     []string `json:"outlets"`
	IsSelf      bool     `json:"is_self"`
}

type UserChanges struct {
	Name     string
	Email    string
	RoleID   int64
	OutletID int64
	IsActive bool
}

type Users interface {
	List(context.Context, *models.User, int64) ([]UserEntry, error)
	Find(context.Context, *models.User, int64, int64) (UserEntry, error)
	Update(context.Context, int64, UserEntry, UserChanges) error
	EmailTaken(context.Context, string, int64) (bool, error)
}

type userService struct {
	store         repositories.Users
	authorization Authorization
}

var _ Users = (*userService)(nil)

func NewUsers(store repositories.Users, authorization Authorization) Users {
	return &userService{store: store, authorization: authorization}
}

func (s *userService) List(ctx context.Context, actor *models.User, businessID int64) ([]UserEntry, error) {
	entries, err := s.directory(ctx, actor, businessID)
	if err != nil {
		return nil, err
	}
	super, err := s.authorization.IsSuperAdmin(ctx, actor)
	if err != nil || super {
		return entries, err
	}
	allowed, err := s.actorOutlets(ctx, actor, businessID)
	if err != nil {
		return nil, err
	}
	visible := make([]UserEntry, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsAdmin && allowed[entry.OutletID] {
			visible = append(visible, entry)
		}
	}
	return visible, nil
}

func (s *userService) Find(ctx context.Context, actor *models.User, businessID, userID int64) (UserEntry, error) {
	entries, err := s.List(ctx, actor, businessID)
	if err != nil {
		return UserEntry{}, err
	}
	for _, entry := range entries {
		if entry.ID == userID {
			return entry, nil
		}
	}
	return UserEntry{}, ErrNotFound
}

func (s *userService) Update(ctx context.Context, businessID int64, entry UserEntry, changes UserChanges) error {
	if entry.IsSelf {
		return ErrForbidden
	}
	business, err := s.store.ActiveBusiness(ctx, businessID)
	if err != nil {
		return ErrNotFound
	}
	role, err := s.store.RoleByID(ctx, changes.RoleID)
	if err != nil {
		return ErrInvalid
	}
	if entry.IsAdmin && !adminRoleAllowed(role) || !entry.IsAdmin && !staffRoleAllowed(business, role) {
		return ErrInvalid
	}
	if !entry.IsAdmin {
		if _, err := s.store.ActiveOutlet(ctx, businessID, changes.OutletID); err != nil {
			return ErrInvalid
		}
	}
	users, err := s.store.UsersByID(ctx, []int64{entry.ID})
	if err != nil || len(users) == 0 {
		return ErrNotFound
	}
	user := users[0]
	user.Name, user.Email, user.RoleID, user.IsActive = changes.Name, normalizeEmail(changes.Email), role.ID, changes.IsActive
	return s.store.Transaction(ctx, func(ctx context.Context) error {
		if err := s.store.SaveUser(ctx, &user); err != nil {
			return err
		}
		if entry.IsAdmin || entry.OutletID == changes.OutletID {
			return nil
		}
		return s.store.MoveStaff(ctx, user.ID, businessID, changes.OutletID)
	})
}

func (s *userService) EmailTaken(ctx context.Context, email string, exceptUserID int64) (bool, error) {
	return s.store.EmailTaken(ctx, normalizeEmail(email), exceptUserID)
}

func (s *userService) directory(ctx context.Context, actor *models.User, businessID int64) ([]UserEntry, error) {
	assignments, err := s.store.BusinessMembers(ctx, businessID)
	if err != nil {
		return nil, err
	}
	roles, err := s.store.Roles(ctx)
	if err != nil {
		return nil, err
	}
	outlets, err := s.store.Outlets(ctx, businessID)
	if err != nil {
		return nil, err
	}
	roleByID := make(map[int64]models.Role, len(roles))
	for _, role := range roles {
		roleByID[role.ID] = role
	}
	outletNames := make(map[int64]string, len(outlets))
	for _, outlet := range outlets {
		outletNames[outlet.ID] = outlet.Name
	}
	byUser := make(map[int64][]models.UserAssignment)
	ids := make([]int64, 0, len(assignments))
	for _, assignment := range assignments {
		if _, seen := byUser[assignment.UserID]; !seen {
			ids = append(ids, assignment.UserID)
		}
		byUser[assignment.UserID] = append(byUser[assignment.UserID], assignment)
	}
	users, err := s.store.UsersByID(ctx, ids)
	if err != nil {
		return nil, err
	}
	entries := make([]UserEntry, 0, len(users))
	for _, user := range users {
		role := roleByID[user.RoleID]
		if role.Slug == models.SuperAdmin {
			continue
		}
		entry := UserEntry{ID: user.ID, Name: user.Name, Email: user.Email, RoleID: user.RoleID, RoleLabel: role.Name, RoleSlug: role.Slug, IsAdmin: user.IsAdmin, IsActive: user.IsActive, Outlets: []string{}, IsSelf: actor != nil && actor.ID == user.ID}
		for _, assignment := range byUser[user.ID] {
			if assignment.OutletID == nil {
				continue
			}
			if user.IsAdmin {
				entry.Outlets = append(entry.Outlets, outletNames[*assignment.OutletID])
				continue
			}
			entry.OutletID, entry.OutletLabel = *assignment.OutletID, outletNames[*assignment.OutletID]
		}
		sort.Strings(entry.Outlets)
		entries = append(entries, entry)
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].IsAdmin && !entries[j].IsAdmin })
	return entries, nil
}

func (s *userService) actorOutlets(ctx context.Context, actor *models.User, businessID int64) (map[int64]bool, error) {
	assignments, err := s.store.OutletAssignments(ctx, actor.ID, businessID)
	if err != nil {
		return nil, err
	}
	allowed := make(map[int64]bool, len(assignments))
	for _, assignment := range assignments {
		if assignment.OutletID != nil {
			allowed[*assignment.OutletID] = true
		}
	}
	return allowed, nil
}
