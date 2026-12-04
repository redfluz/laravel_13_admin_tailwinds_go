package profile

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
)

type EmailForm struct {
	Email           string `json:"email"`
	CurrentPassword string `json:"current_password"`
	userID          int64
}

func (f *EmailForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), rule.Unique("users", "email").Ignore(f.userID)),
		rule.Field(&f.CurrentPassword, rule.Required),
	)
}

type PasswordForm struct {
	CurrentPassword      string `json:"current_password"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *PasswordForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed, rule.Different(&f.CurrentPassword).Message("The new password must be different from your current password.")),
	)
}

func Edit(r *web.Request) *web.Response {
	return inertia.Render("Profile/Edit", inertia.Props{"user": r.User[models.User]()})
}

func UpdateEmail(r *web.Request) *web.Response {
	user := r.User[models.User]()
	form := EmailForm{userID: user.ID}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	if !auth.CheckPassword(r, form.CurrentPassword) {
		return web.Invalid("current_password", "The current password is incorrect.")
	}

	previousEmail := user.Email
	user.Email = form.Email
	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}
	if previousEmail != user.Email {
		if err := audit.Updated(r, user, user, map[string]audit.Change{"email": {Old: previousEmail, New: user.Email}}); err != nil {
			return web.Fail(err)
		}
	}

	return web.Redirect("/profile").With("status", "Email address updated.")
}

func UpdatePassword(r *web.Request) *web.Response {
	user := r.User[models.User]()
	form := PasswordForm{}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	if !auth.CheckPassword(r, form.CurrentPassword) {
		return web.Invalid("current_password", "The current password is incorrect.")
	}
	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}
	if err := audit.Updated(r, user, user, map[string]audit.Change{"password": {Old: "••••••••", New: "••••••••"}}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/profile").With("status", "Password updated.")
}
