package roles

import (
	"fmt"

	"go.laravel.com/db"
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
	Name    string `json:"name"`
	IsAdmin bool   `json:"is_admin"`
}

func (f *StoreForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(1), rule.Max(40), rule.Unique("roles", "name")),
	)
}

type UpdateForm struct {
	Name    string `json:"name"`
	IsAdmin *bool  `json:"is_admin"`

	roleID int64
}

func (f *UpdateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(1), rule.Max(40), rule.Unique("roles", "name").Ignore(f.roleID)),
	)
}

type row struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	IsAdmin bool   `json:"is_admin"`
}

func Index(r *web.Request) *web.Response {
	roles, err := authorization.AllRoles(r)
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]row, len(roles))
	for i, role := range roles {
		rows[i] = row{ID: role.ID, Name: role.Name, IsAdmin: role.IsAdmin}
	}

	return inertia.Render("Roles/Index", inertia.Props{"roles": rows})
}

func Create(r *web.Request) *web.Response {
	actor := r.User[models.User]()

	canManageAdmin, err := authorization.IsAdmin(r, actor)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Roles/Create", inertia.Props{"canManageAdmin": canManageAdmin})
}

func Store(r *web.Request) *web.Response {
	actor := r.User[models.User]()

	form, err := r.Validate[StoreForm]()
	if err != nil {
		return web.Fail(err)
	}

	actorIsAdmin, err := authorization.IsAdmin(r, actor)
	if err != nil {
		return web.Fail(err)
	}

	if form.IsAdmin && !actorIsAdmin {
		return web.Redirect("/roles").With("error", "Only administrators can create administrator roles.")
	}

	role := models.Role{Name: form.Name, IsAdmin: form.IsAdmin}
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

	canManageAdmin, err := authorization.IsAdmin(r, actor)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Roles/Edit", inertia.Props{
		"role":           row{ID: role.ID, Name: role.Name, IsAdmin: role.IsAdmin},
		"locked":         locked,
		"canManageAdmin": canManageAdmin,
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

	actorIsAdmin, err := authorization.IsAdmin(r, actor)
	if err != nil {
		return web.Fail(err)
	}

	editURL := fmt.Sprintf("/roles/%d/edit", role.ID)

	if role.IsAdmin && !actorIsAdmin {
		return web.Redirect(editURL).With("error", "Only administrators can edit an administrator role.")
	}

	wantsAdmin := role.IsAdmin
	if form.IsAdmin != nil {
		wantsAdmin = *form.IsAdmin
	}

	if role.IsAdmin != wantsAdmin && !actorIsAdmin {
		return web.Redirect(editURL).With("error", "Only administrators can change administrator access.")
	}

	if role.IsAdmin && !wantsAdmin {
		hasAnother, err := authorization.HasAnotherAdminRole(r, role.ID)
		if err != nil {
			return web.Fail(err)
		}
		if !hasAnother {
			return web.Redirect(editURL).With("error", "You cannot remove the last administrator role.")
		}
	}

	renamedFrom := role.Name
	renamed := role.Name != form.Name

	role.Name = form.Name
	role.IsAdmin = wantsAdmin
	if err := model.Save(r, &role); err != nil {
		return web.Fail(err)
	}

	change := map[string]any{
		"role":         form.Name,
		"renamed_from": nil,
		"is_admin":     wantsAdmin,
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

	assigned, err := db.Table("users").WhereEq("role_id", role.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if role.IsAdmin {
		return web.Redirect("/roles").With("error", "You cannot delete an administrator role.")
	}

	if assigned {
		return web.Redirect("/roles").With("error", "You cannot delete a role that is assigned to users.")
	}

	if err := audit.RoleDeleted(r, actor, role.Name, []string{}); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &role); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/roles").With("status", fmt.Sprintf("Deleted the %s role", role.Name))
}
