package seeders

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/authorization"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

var pages = []struct {
	name      string
	routePath string
	icon      string
	order     int64
}{
	{"Users", "/users", "layout-list", 10},
	{"Roles", "/roles", "shield-check", 20},
	{"Pages", "/pages", "book-open", 30},
	{"Page Permissions", "/page-permissions", "sliders-horizontal", 40},
	{"Activity", "/activity", "activity", 50},
}

var roleNames = []string{"admin", "manager", "viewer"}

func database(ctx context.Context) error {
	for _, name := range roleNames {
		if _, err := findOrCreateRole(ctx, name); err != nil {
			return err
		}
	}

	for _, page := range pages {
		record, err := findOrCreatePage(ctx, page.name, page.routePath, page.icon, page.order)
		if err != nil {
			return err
		}

		if err := authorization.SeedPermissionsForPage(ctx, record); err != nil {
			return err
		}
	}

	for _, name := range roleNames {
		role, err := findOrCreateRole(ctx, name)
		if err != nil {
			return err
		}

		if name == "admin" && !role.IsAdmin {
			role.IsAdmin = true
			if err := model.Save(ctx, role); err != nil {
				return err
			}
		}

		if err := authorization.SeedPermissionsForRole(ctx, role.ID); err != nil {
			return err
		}
	}

	if err := grantFullAccessToAdmin(ctx); err != nil {
		return err
	}

	for _, account := range []struct {
		name  string
		email string
		role  string
	}{
		{"Site Administrator", "admin@example.com", "admin"},
		{"Content Manager", "manager@example.com", "manager"},
		{"Read Only", "viewer@example.com", "viewer"},
	} {
		user, err := findOrCreateAccount(ctx, account.name, account.email)
		if err != nil {
			return err
		}

		role, err := findOrCreateRole(ctx, account.role)
		if err != nil {
			return err
		}

		if user.RoleID == nil || *user.RoleID != role.ID {
			user.RoleID = &role.ID
			if err := model.Save(ctx, user); err != nil {
				return err
			}
		}
	}

	return nil
}

func findOrCreateRole(ctx context.Context, name string) (*models.Role, error) {
	role, err := model.Query[models.Role]().WhereEq("name", name).First(ctx)
	if err == nil {
		return &role, nil
	}
	if !db.IsNotFound(err) {
		return nil, err
	}

	role = models.Role{Name: name}
	if err := model.Create(ctx, &role); err != nil {
		return nil, err
	}

	return &role, nil
}

func findOrCreatePage(ctx context.Context, name, routePath, icon string, order int64) (*models.Page, error) {
	page, err := model.Query[models.Page]().WhereEq("route_path", routePath).First(ctx)
	if err == nil {
		return &page, nil
	}
	if !db.IsNotFound(err) {
		return nil, err
	}

	page = models.Page{Name: name, RoutePath: routePath, Icon: icon, Order: order}
	if err := model.Create(ctx, &page); err != nil {
		return nil, err
	}

	return &page, nil
}

func findOrCreateAccount(ctx context.Context, name, email string) (*models.User, error) {
	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if err == nil {
		return &user, nil
	}
	if !db.IsNotFound(err) {
		return nil, err
	}

	hashed, err := hash.Make(ctx, "password")
	if err != nil {
		return nil, err
	}

	now := time.Now()
	user = models.User{
		Name:            name,
		Email:           email,
		Password:        hashed,
		EmailVerifiedAt: &now,
	}
	if err := model.Create(ctx, &user); err != nil {
		return nil, err
	}

	return &user, nil
}

func grantFullAccessToAdmin(ctx context.Context) error {
	admin, err := findOrCreateRole(ctx, "admin")
	if err != nil {
		return err
	}

	perms, err := model.Query[models.PagePermission]().WhereEq("role_id", admin.ID).Get(ctx)
	if err != nil {
		return err
	}

	for _, perm := range perms {
		perm.CanRead = true
		perm.CanAdd = true
		perm.CanUpdate = true
		perm.CanRemove = true
		if err := model.Save(ctx, &perm); err != nil {
			return err
		}
	}

	return nil
}
