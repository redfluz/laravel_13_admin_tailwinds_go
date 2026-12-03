package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestPageAccessFollowsRolePagePermissions(t *testing.T) {
	client := tests.New(t)
	client.Seed("database")

	ctx := client.Context()
	admin, err := model.Query[models.User]().WhereEq("email", "admin@example.com").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	viewer, err := model.Query[models.User]().WhereEq("email", "viewer@example.com").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("name", "viewer").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	page, err := model.Query[models.Page]().WhereEq("route_path", "/users").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	permission, err := model.Query[models.PagePermission]().
		WhereEq("role_id", role.ID).
		WhereEq("page_id", page.ID).
		First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Get("/users").AssertOK()
	client.ActingAs(&viewer).Get("/users").AssertForbidden()

	permission.CanRead = true
	if err := model.Save(ctx, &permission); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&viewer).Get("/users").AssertOK()
	client.ActingAs(&viewer).Get("/users/create").AssertForbidden()
	client.ActingAs(&viewer).Post("/users", url.Values{
		"name":     {"Nobody"},
		"email":    {"nobody@example.com"},
		"password": {"secret-password"},
	}).AssertForbidden()
	count, err := model.Query[models.User]().WhereEq("email", "nobody@example.com").Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("expected denied user creation to leave no account, found %d", count)
	}
	client.ActingAs(&viewer).Get("/activity").AssertForbidden()
}

func TestManagerWithoutPagePermissionsIsDenied(t *testing.T) {
	client := tests.New(t)
	client.Seed("database")

	manager, err := model.Query[models.User]().WhereEq("email", "manager@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&manager).Get("/users").AssertForbidden()
	client.ActingAs(&manager).Get("/activity").AssertForbidden()

	target, err := model.Query[models.User]().WhereEq("email", "viewer@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&manager).Delete("/users/" + strconv.FormatInt(target.ID, 10)).AssertForbidden()
}

func TestAccountWithoutRoleIsDeniedProtectedPages(t *testing.T) {
	client := tests.New(t)
	client.Seed("database")

	password, err := hash.Make(client.Context(), "password")
	if err != nil {
		t.Fatal(err)
	}
	roleless := models.User{Name: "Roleless", Email: "roleless@example.com", Password: password}
	if err := model.Create(client.Context(), &roleless); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&roleless).Get("/users").AssertForbidden()
	client.ActingAs(&roleless).Get("/activity").AssertForbidden()
	client.ActingAs(&roleless).Get("/users/export/pdf").AssertForbidden()
}

func TestAdministratorCanOpenProtectedPagesAndCreateUsers(t *testing.T) {
	client := tests.New(t)
	client.Seed("database")

	admin, err := model.Query[models.User]().WhereEq("email", "admin@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Get("/users").AssertOK()
	client.ActingAs(&admin).Get("/users/create").AssertOK()
	client.ActingAs(&admin).Get("/activity").AssertOK()
}
