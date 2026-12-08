package users

import (
	"os"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/authorization"
	"app/models"
	"app/pdf"
)

type StoreForm struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

func (f *StoreForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), rule.Unique("users", "email")),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password),
	)
}

type UpdateForm struct {
	Name     string  `json:"name"`
	Email    string  `json:"email"`
	Password *string `json:"password"`
	Role     string  `json:"role"`

	userID int64
}

func (f *UpdateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), rule.Unique("users", "email").Ignore(f.userID)),
		rule.Field(&f.Password, rule.Min(8), hash.Password),
	)
}

func Index(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().OrderByDesc("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Index", inertia.Props{"users": users})
}

func Create(r *web.Request) *web.Response {
	roles, err := roleNames(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Create", inertia.Props{"roles": roles})
}

func Store(r *web.Request) *web.Response {
	actor := r.User[models.User]()
	form, err := r.Validate[StoreForm]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	now := time.Now()
	user := models.User{
		Name:            form.Name,
		Email:           form.Email,
		Password:        hashed,
		EmailVerifiedAt: &now,
	}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := syncRole(r, &user, form.Role); err != nil {
		return web.Fail(err)
	}

	if err := audit.Created(r, actor, &user); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/users")
}

func Edit(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	roles, err := roleNames(r)
	if err != nil {
		return web.Fail(err)
	}

	current, err := authorization.FirstRole(r, &user)
	if err != nil {
		return web.Fail(err)
	}

	var currentRole *string
	if current != nil {
		currentRole = &current.Name
	}

	return inertia.Render("Users/Edit", inertia.Props{
		"user":         user,
		"roles":        roles,
		"current_role": currentRole,
	})
}

func Update(r *web.Request) *web.Response {
	actor := r.User[models.User]()

	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	form := UpdateForm{userID: user.ID}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	previousName, previousEmail := user.Name, user.Email
	passwordChanged := form.Password != nil && *form.Password != ""

	user.Name = form.Name
	user.Email = form.Email
	if passwordChanged {
		hashed, err := hash.Make(r, *form.Password)
		if err != nil {
			return web.Fail(err)
		}
		user.Password = hashed
	}

	if err := model.Save(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := syncRole(r, &user, form.Role); err != nil {
		return web.Fail(err)
	}

	changes := map[string]audit.Change{}
	if user.Name != previousName {
		changes["name"] = audit.Change{Old: previousName, New: user.Name}
	}
	if user.Email != previousEmail {
		changes["email"] = audit.Change{Old: previousEmail, New: user.Email}
	}
	if passwordChanged {
		changes["password"] = audit.Change{Old: "••••••••", New: "••••••••"}
	}

	if err := audit.Updated(r, actor, &user, changes); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/users")
}

func Destroy(r *web.Request) *web.Response {
	actor := r.User[models.User]()

	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	if actor.ID == user.ID {
		return web.Redirect("/users").With("error", "You cannot delete your own account.")
	}

	if err := audit.Deleted(r, actor, &user); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/users")
}

func Export(r *web.Request) *web.Response {
	actor := r.User[models.User]()

	users, err := model.Query[models.User]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := audit.Exported(r, actor, len(users)); err != nil {
		return web.Fail(err)
	}

	path, err := pdf.Users(r, users)
	if err != nil {
		return web.Fail(err)
	}

	r.OnFinish(func() { _ = os.Remove(path) })

	return web.Download(path, "users.pdf")
}

func roleNames(r *web.Request) ([]string, error) {
	roles, err := authorization.AllRoles(r)
	if err != nil {
		return nil, err
	}

	names := make([]string, len(roles))
	for i, role := range roles {
		names[i] = role.Name
	}

	return names, nil
}

func syncRole(r *web.Request, user *models.User, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		user.RoleID = nil
		return model.Save(r, user)
	}

	role, err := model.Query[models.Role]().WhereEq("name", name).First(r)
	if db.IsNotFound(err) {
		user.RoleID = nil
		return model.Save(r, user)
	}
	if err != nil {
		return err
	}

	user.RoleID = &role.ID
	return model.Save(r, user)
}
