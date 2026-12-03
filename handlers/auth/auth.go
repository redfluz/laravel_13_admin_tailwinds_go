package auth

import (
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
)

type LoginForm struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *LoginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func ShowLogin(*web.Request) *web.Response {
	return inertia.Render("Auth/Login", inertia.Props{})
}

func Login(r *web.Request) *web.Response {
	form, err := r.Validate[LoginForm]()
	if err != nil {
		return web.Fail(err)
	}

	email := strings.ToLower(strings.TrimSpace(form.Email))
	key := fmt.Sprintf("login:%s|%s", email, r.IP())
	limit := rate.PerMinute(5)

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Too many login attempts. Try again in :seconds seconds."))
		}

		return web.Fail(err)
	}

	if err := auth.Attempt(r, email, form.Password, form.Remember); err != nil {
		_ = rate.Hit(r, key, limit)
		_ = audit.FailedLogin(r, email)

		return web.Fail(err)
	}

	_ = rate.Clear(r, key)
	_ = audit.SignedIn(r, auth.User[models.User](r.Context()), form.Remember)

	return auth.RedirectIntended("/")
}

func Logout(r *web.Request) *web.Response {
	if auth.Check(r) {
		_ = audit.SignedOut(r, auth.User[models.User](r.Context()))
	}

	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.Redirect("/login")
}
