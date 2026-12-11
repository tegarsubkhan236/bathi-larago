package repositories

import (
	"context"
	"errors"

	"go.laravel.com/db"
)

var ErrShiftUnavailable = errors.New("cash register or shift unavailable")

type RegisterChoice struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	OutletID int64  `db:"outlet_id" json:"outletId"`
	ShiftID  *int64 `db:"shift_id" json:"shiftId"`
	// SalesLocation is the outlet's default sales stock location, nil when none is set.
	SalesLocation *string `db:"sales_location" json:"salesLocation"`
	OpenedBy      *int64  `db:"opened_by" json:"-"`
	Mine          bool    `db:"-" json:"mine"`
}

func (TransactionsDB) RegisterChoices(ctx context.Context, division int64, outlets []int64) ([]RegisterChoice, error) {
	choices := []RegisterChoice{}
	for _, outlet := range outlets {
		rows, err := db.Select[RegisterChoice](ctx, `SELECT r.id, r.outlet_id, CONCAT(o.name,' / ',r.name) AS name,s.id AS shift_id,s.opened_by_user_id AS opened_by,
   (SELECT x.name FROM ms_stock_locations x WHERE x.outlet_id=r.outlet_id AND x.is_sales_default=1 AND x.active=1 LIMIT 1) AS sales_location
   FROM ms_cash_registers r JOIN ms_outlets o ON o.id=r.outlet_id
   LEFT JOIN tr_cashier_shifts s ON s.cash_register_id=r.id AND s.status='OPEN'
   WHERE r.division_id=? AND r.outlet_id=? AND r.active=1 ORDER BY r.name,r.id`, division, outlet)
		if err != nil {
			return nil, err
		}
		choices = append(choices, rows...)
	}
	return choices, nil
}

func (TransactionsDB) WriteCashShift(ctx context.Context, register, shift, division, outlet, user int64, action, amount, reason string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		registers, err := db.Select[int64](ctx, `SELECT id FROM ms_cash_registers WHERE id=? AND division_id=? AND outlet_id=? AND active=1 FOR UPDATE`, register, division, outlet)
		if err != nil {
			return err
		}
		if len(registers) == 0 {
			return ErrShiftUnavailable
		}
		shifts, err := db.Select[int64](ctx, `SELECT id FROM tr_cashier_shifts WHERE cash_register_id=? AND status='OPEN' FOR UPDATE`, register)
		if err != nil {
			return err
		}
		if action == "open" {
			if len(shifts) != 0 {
				return ErrShiftUnavailable
			}
			_, err = db.Exec(ctx, `INSERT INTO tr_cashier_shifts(cash_register_id,opened_by_user_id,opened_at,opening_cash)
    VALUES (?,?,CURRENT_TIMESTAMP(6),?)`, register, user, amount)
			return err
		}
		if len(shifts) != 1 || shift != shifts[0] {
			return ErrShiftUnavailable
		}
		if action == "close" {
			_, err = db.Exec(ctx, `UPDATE tr_cashier_shifts SET status='CLOSED',closed_at=CURRENT_TIMESTAMP(6),closed_by_user_id=?,counted_cash=? WHERE id=?`, user, amount, shift)
			return err
		}
		_, err = db.Exec(ctx, `INSERT INTO tr_cashier_cash_movements(cashier_shift_id,movement_type,amount,reason,moved_at,created_by_user_id)
   VALUES (?,?,?,?,CURRENT_TIMESTAMP(6),?)`, shift, action, amount, reason, user)
		return err
	})
}
