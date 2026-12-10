package repositories

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type Auth interface {
	ActiveUserByEmail(context.Context, string) (models.User, error)
	LatestOTP(context.Context, int64) (models.LoginOTP, error)
	ReplaceOTP(context.Context, *models.LoginOTP, time.Time) error
	AdvanceOTP(context.Context, int64, time.Time) error
	ConsumeOTP(context.Context, models.LoginOTP, time.Time) (int64, error)
}

type AuthDB struct{}

var _ Auth = AuthDB{}

func (AuthDB) ActiveUserByEmail(ctx context.Context, email string) (models.User, error) {
	return model.Query[models.User]().Where("email", "=", email).Where("is_active", "=", true).
		WhereIn("role_id", db.Table("cr_roles").Select("id").WhereEq("is_active", true)).First(ctx)
}

func (AuthDB) LatestOTP(ctx context.Context, userID int64) (models.LoginOTP, error) {
	return model.Query[models.LoginOTP]().Where("user_id", "=", userID).WhereNull("used_at").Latest("id").First(ctx)
}

func (AuthDB) ReplaceOTP(ctx context.Context, otp *models.LoginOTP, now time.Time) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.SelectOne[int64](ctx, "SELECT id FROM cr_users WHERE id=? AND is_active=1 FOR UPDATE", otp.UserID); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "UPDATE cr_login_otps SET used_at=? WHERE user_id=? AND used_at IS NULL", now, otp.UserID); err != nil {
			return err
		}
		return model.Create(ctx, otp)
	})
}

func (AuthDB) AdvanceOTP(ctx context.Context, id int64, now time.Time) error {
	_, err := db.Exec(ctx, `UPDATE cr_login_otps SET used_at=CASE WHEN attempts=4 THEN ? ELSE used_at END,
        attempts=attempts+1 WHERE id=? AND used_at IS NULL AND expires_at>? AND attempts<5`, now, id, now)
	return err
}

func (AuthDB) ConsumeOTP(ctx context.Context, otp models.LoginOTP, now time.Time) (int64, error) {
	var updated int64
	err := db.Transaction(ctx, func(ctx context.Context) error {
		// Keep the user lock before the challenge lock, as in ReplaceOTP.
		if _, err := db.SelectOne[int64](ctx, "SELECT id FROM cr_users WHERE id=? AND is_active=1 FOR UPDATE", otp.UserID); err != nil {
			return err
		}
		result, err := db.Exec(ctx, "UPDATE cr_login_otps SET used_at=? WHERE id=? AND used_at IS NULL AND expires_at>? AND attempts<5", now, otp.ID, now)
		if err != nil {
			return err
		}
		updated, err = result.RowsAffected()
		if err != nil || updated != 1 {
			return err
		}
		_, err = db.Exec(ctx, "UPDATE cr_users SET email_verified_at=?,updated_at=? WHERE id=? AND email_verified_at IS NULL", now, now, otp.UserID)
		return err
	})
	return updated, err
}
