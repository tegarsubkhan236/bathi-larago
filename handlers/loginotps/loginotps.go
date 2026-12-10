package loginotps

import (
	"errors"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/services"
)

type Request struct {
	Email string `json:"email"`
}

func (f *Request) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Request]()
	if err != nil {
		return web.Fail(err)
	}
	err = services.From(r).Authentication.SendOTP(r, form.Email, r.IP())
	if errors.Is(err, services.ErrOTPDeliveryUnavailable) {
		return web.Abort(503)
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/login?sent=1")
}
