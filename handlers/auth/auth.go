package auth

import (
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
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
	user := auth.User[models.User](r.Context())
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	refreshed, err := model.Find[models.User](r.Context(), user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, &refreshed, form.Remember); err != nil {
		return web.Fail(err)
	}
	r.Session().DestroyOtherSessions(fmt.Sprint(user.ID))
	if err := broadcast.From(r.Context()).SendNow(r.Context(), broadcast.Private(fmt.Sprintf("chat.%d", user.ID)), "SessionRevoked", map[string]any{}); err != nil {
		return web.Fail(err)
	}
	_ = audit.SignedIn(r, user, form.Remember)

	return auth.RedirectIntended("/")
}

func Logout(r *web.Request) *web.Response {
	if auth.Check(r) {
		user := auth.User[models.User](r.Context())
		sessionConfig := config.From(r).Session
		if sessionConfig.Driver == "database" {
			ctx := r.Context()
			if sessionConfig.Connection != "" {
				ctx = db.Connection(ctx, sessionConfig.Connection)
			}
			if _, err := db.Table(sessionConfig.Table).Where("user_id", "=", fmt.Sprint(user.ID)).Delete(ctx); err != nil {
				return web.Fail(err)
			}
		}
		_ = broadcast.From(r.Context()).SendNow(r.Context(), broadcast.Private(fmt.Sprintf("chat.%d", user.ID)), "SessionRevoked", map[string]any{})
		_ = audit.SignedOut(r, user)
	}

	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.Redirect("/login")
}
