package roles

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/authorization"
	"app/models"
)

type StoreForm struct {
	Name string `json:"name"`
}

func (f *StoreForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(1), rule.Max(40), rule.Unique("roles", "name")),
	)
}

type UpdateForm struct {
	Name string `json:"name"`

	roleID int64
}

func (f *UpdateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(1), rule.Max(40), rule.Unique("roles", "name").Ignore(f.roleID)),
	)
}

type row struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func Index(r *web.Request) *web.Response {
	roles, err := authorization.AllRoles(r)
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]row, len(roles))
	for i, role := range roles {
		rows[i] = row{ID: role.ID, Name: role.Name}
	}

	return inertia.Render("Roles/Index", inertia.Props{"roles": rows})
}

func Create(*web.Request) *web.Response {
	return inertia.Render("Roles/Create", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	actor := r.User[models.User]()

	form, err := r.Validate[StoreForm]()
	if err != nil {
		return web.Fail(err)
	}

	role := models.Role{Name: form.Name}
	if err := model.Create(r, &role); err != nil {
		return web.Fail(err)
	}

	if err := authorization.SeedPermissionsForRole(r, role.ID); err != nil {
		return web.Fail(err)
	}

	if err := audit.RoleCreated(r, actor, role.Name, []string{}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/roles").With("status", fmt.Sprintf("Added the %s role.", role.Name))
}

func Edit(r *web.Request) *web.Response {
	actor := r.User[models.User]()

	role, err := model.FromRoute[models.Role](r, "role")
	if err != nil {
		return web.Fail(err)
	}

	held, err := authorization.RolesFor(r, actor)
	if err != nil {
		return web.Fail(err)
	}

	locked := false
	for _, heldRole := range held {
		if heldRole.Name == role.Name {
			locked = true
			break
		}
	}

	return inertia.Render("Roles/Edit", inertia.Props{
		"role":   row{ID: role.ID, Name: role.Name},
		"locked": locked,
	})
}

func Update(r *web.Request) *web.Response {
	actor := r.User[models.User]()

	role, err := model.FromRoute[models.Role](r, "role")
	if err != nil {
		return web.Fail(err)
	}

	form := UpdateForm{roleID: role.ID}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	renamedFrom := role.Name
	renamed := role.Name != form.Name
	if renamed {
		role.Name = form.Name
		if err := model.Save(r, &role); err != nil {
			return web.Fail(err)
		}
	}

	change := map[string]any{
		"role":         form.Name,
		"renamed_from": nil,
	}
	if renamed {
		change["renamed_from"] = renamedFrom
	}

	if err := audit.RolesUpdated(r, actor, []map[string]any{change}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/roles").With("status", fmt.Sprintf("Saved %s", form.Name))
}

func Destroy(r *web.Request) *web.Response {
	actor := r.User[models.User]()

	role, err := model.FromRoute[models.Role](r, "role")
	if err != nil {
		return web.Fail(err)
	}

	if err := audit.RoleDeleted(r, actor, role.Name, []string{}); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &role); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/roles").With("status", fmt.Sprintf("Deleted the %s role", role.Name))
}
