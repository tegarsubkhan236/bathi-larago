package sessions

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/services"
)

type Verify struct {
	Email string `json:"email"`
	OTP   string `json:"otp"`
}

func (f *Verify) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email), rule.Field(&f.OTP, rule.Required, rule.Size(6)))
}

func Create(r *web.Request) *web.Response {
	query, _ := r.Query[struct {
		Sent string `json:"sent"`
	}]()
	return inertia.Render("Welcome", inertia.Props{"otpSent": query.Sent == "1"})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Verify]()
	if err != nil {
		return web.Fail(err)
	}
	user, err := services.From(r).Authentication.VerifyOTP(r, form.Email, form.OTP, r.IP())
	if errors.Is(err, services.ErrInvalidOTP) {
		var fields validation.Errors
		fields.Add("otp", "Kode tidak valid atau sudah kedaluwarsa.")
		return web.InvalidErrors(fields)
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}
	return auth.RedirectIntendedRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)
	return web.RedirectRoute("login")
}
