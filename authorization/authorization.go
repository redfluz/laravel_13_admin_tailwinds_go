package authorization

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const Guard = "web"

type NavPage struct {
	Name      string `json:"name"`
	RoutePath string `json:"route_path"`
	Icon      string `json:"icon"`
	CanAdd    bool   `json:"can_add"`
	CanUpdate bool   `json:"can_update"`
	CanRemove bool   `json:"can_remove"`
}

func AllRoles(ctx context.Context) ([]models.Role, error) {
	return model.Query[models.Role]().OrderBy("name").Get(ctx)
}

func RolesFor(ctx context.Context, user *models.User) ([]models.Role, error) {
	role, err := FirstRole(ctx, user)
	if err != nil || role == nil {
		return []models.Role{}, err
	}

	return []models.Role{*role}, nil
}

func FirstRole(ctx context.Context, user *models.User) (*models.Role, error) {
	if user.RoleID == nil {
		return nil, nil
	}

	role, err := model.Query[models.Role]().WhereEq("id", *user.RoleID).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &role, nil
}

func IsAdmin(ctx context.Context, user *models.User) (bool, error) {
	role, err := FirstRole(ctx, user)
	if err != nil || role == nil {
		return false, err
	}

	return role.IsAdmin, nil
}

func HasAnotherAdminRole(ctx context.Context, excludeRoleID int64) (bool, error) {
	roles, err := model.Query[models.Role]().
		WhereEq("is_admin", true).
		WhereNe("id", excludeRoleID).
		Get(ctx)
	if err != nil {
		return false, err
	}

	for _, role := range roles {
		assigned, err := db.Table("users").WhereEq("role_id", role.ID).Exists(ctx)
		if err != nil {
			return false, err
		}
		if assigned {
			return true, nil
		}
	}

	return false, nil
}

func PagesFor(ctx context.Context, user *models.User) ([]NavPage, error) {
	role, err := FirstRole(ctx, user)
	if err != nil || role == nil {
		return []NavPage{}, err
	}

	perms, err := model.Query[models.PagePermission]().
		WhereEq("role_id", role.ID).
		WhereEq("can_read", true).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	if len(perms) == 0 {
		return []NavPage{}, nil
	}

	pageIDs := make([]int64, len(perms))
	for i, perm := range perms {
		pageIDs[i] = perm.PageID
	}

	pages, err := model.Query[models.Page]().
		WhereIn("id", pageIDs).
		OrderBy("order").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	nav := make([]NavPage, 0, len(pages))
	for _, page := range pages {
		for _, perm := range perms {
			if perm.PageID == page.ID {
				nav = append(nav, NavPage{
					Name:      page.Name,
					RoutePath: page.RoutePath,
					Icon:      page.Icon,
					CanAdd:    perm.CanAdd,
					CanUpdate: perm.CanUpdate,
					CanRemove: perm.CanRemove,
				})
				break
			}
		}
	}

	return nav, nil
}

func SeedPermissionsForPage(ctx context.Context, page *models.Page) error {
	roles, err := AllRoles(ctx)
	if err != nil {
		return err
	}

	for _, role := range roles {
		if err := ensurePermission(ctx, role.ID, page.ID); err != nil {
			return err
		}
	}

	return nil
}

func SeedPermissionsForRole(ctx context.Context, roleID int64) error {
	pages, err := model.Query[models.Page]().Get(ctx)
	if err != nil {
		return err
	}

	for _, page := range pages {
		if err := ensurePermission(ctx, roleID, page.ID); err != nil {
			return err
		}
	}

	return nil
}

func ensurePermission(ctx context.Context, roleID, pageID int64) error {
	_, err := model.Query[models.PagePermission]().
		WhereEq("role_id", roleID).
		WhereEq("page_id", pageID).
		First(ctx)
	if err == nil {
		return nil
	}

	if !db.IsNotFound(err) {
		return err
	}

	perm := models.PagePermission{RoleID: roleID, PageID: pageID}
	return model.Create(ctx, &perm)
}
