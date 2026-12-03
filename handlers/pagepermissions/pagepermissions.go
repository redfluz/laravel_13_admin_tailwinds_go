package pagepermissions

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/authorization"
	"app/models"
)

type PageRow struct {
	PageID    int64  `json:"page_id"`
	PageName  string `json:"page_name"`
	CanRead   bool   `json:"can_read"`
	CanAdd    bool   `json:"can_add"`
	CanUpdate bool   `json:"can_update"`
	CanRemove bool   `json:"can_remove"`
}

type RoleGrid struct {
	RoleID   int64     `json:"role_id"`
	RoleName string    `json:"role_name"`
	Pages    []PageRow `json:"pages"`
}

type Actions struct {
	CanRead   bool `json:"can_read"`
	CanAdd    bool `json:"can_add"`
	CanUpdate bool `json:"can_update"`
	CanRemove bool `json:"can_remove"`
}

type SyncForm struct {
	RoleID int64             `json:"role_id"`
	Pages  map[int64]Actions `json:"pages"`
}

func (f *SyncForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RoleID, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	roles, err := authorization.AllRoles(r)
	if err != nil {
		return web.Fail(err)
	}

	pages, err := model.Query[models.Page]().OrderBy("order").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	perms, err := model.Query[models.PagePermission]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	grid := make([]RoleGrid, 0, len(roles))
	for _, role := range roles {
		rows := make([]PageRow, 0, len(pages))
		for _, page := range pages {
			row := PageRow{PageID: page.ID, PageName: page.Name}
			for _, perm := range perms {
				if perm.RoleID == role.ID && perm.PageID == page.ID {
					row.CanRead = perm.CanRead
					row.CanAdd = perm.CanAdd
					row.CanUpdate = perm.CanUpdate
					row.CanRemove = perm.CanRemove
					break
				}
			}
			rows = append(rows, row)
		}

		grid = append(grid, RoleGrid{RoleID: role.ID, RoleName: role.Name, Pages: rows})
	}

	return inertia.Render("PagePermissions/Index", inertia.Props{
		"grid":  grid,
		"pages": pages,
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[SyncForm]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := model.Query[models.Role]().WhereEq("id", form.RoleID).First(r); err != nil {
		return web.Fail(err)
	}

	for pageID, actions := range form.Pages {
		perm, err := model.Query[models.PagePermission]().
			WhereEq("role_id", form.RoleID).
			WhereEq("page_id", pageID).
			First(r)

		switch {
		case db.IsNotFound(err):
			perm = models.PagePermission{
				RoleID:    form.RoleID,
				PageID:    pageID,
				CanRead:   actions.CanRead,
				CanAdd:    actions.CanAdd,
				CanUpdate: actions.CanUpdate,
				CanRemove: actions.CanRemove,
			}
			if err := model.Create(r, &perm); err != nil {
				return web.Fail(err)
			}
		case err != nil:
			return web.Fail(err)
		default:
			perm.CanRead = actions.CanRead
			perm.CanAdd = actions.CanAdd
			perm.CanUpdate = actions.CanUpdate
			perm.CanRemove = actions.CanRemove
			if err := model.Save(r, &perm); err != nil {
				return web.Fail(err)
			}
		}
	}

	return web.Redirect("/page-permissions").With("status", "Permissions saved.")
}
