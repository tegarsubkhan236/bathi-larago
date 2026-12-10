package models

import (
	"fmt"
	"time"
)

const (
	SuperAdmin   = "super_admin"
	Admin        = "admin"
	Staff        = "staff"
	Cashier      = "cashier"
	Service      = "service"
	Kitchen      = "kitchen"
	Sales        = "sales"
	FoodBeverage = "food_beverage"
	Retail       = "retail"
)

type Business struct {
	ID        int64     `json:"id"`
	Code      *string   `json:"code"`
	Name      string    `json:"name"`
	Kind      string    `json:"kind" db:",default"`
	IsActive  bool      `json:"is_active" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Business) TableName() string { return "ms_divisions" }

type Outlet struct {
	ID         int64     `json:"id"`
	BusinessID int64     `json:"business_id"`
	Name       string    `json:"name"`
	IsActive   bool      `json:"is_active" db:",default"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (Outlet) TableName() string { return "ms_outlets" }

type UserAssignment struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"user_id"`
	BusinessID   int64     `json:"business_id"`
	OutletID     *int64    `json:"outlet_id"`
	SingleUserID *int64    `json:"-"`
	ScopeKey     string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (UserAssignment) TableName() string { return "cr_user_assignments" }

func BusinessAssignment(userID, businessID int64) UserAssignment {
	return UserAssignment{UserID: userID, BusinessID: businessID, ScopeKey: "business"}
}

func OutletAssignment(userID, businessID, outletID int64, single bool) UserAssignment {
	a := UserAssignment{UserID: userID, BusinessID: businessID, OutletID: &outletID, ScopeKey: fmt.Sprintf("outlet:%d", outletID)}
	if single {
		a.SingleUserID = &userID
	}
	return a
}

type LoginOTP struct {
	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
	CodeHash  string     `json:"-"`
	ExpiresAt time.Time  `json:"expires_at"`
	Attempts  int        `json:"attempts"`
	UsedAt    *time.Time `json:"used_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

func (LoginOTP) TableName() string { return "cr_login_otps" }
