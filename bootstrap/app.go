package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/authorization"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver, sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
		"error":  r.Session().Get("error"),
	}

	var user *models.User
	roles := []string{}
	nav := []authorization.NavPage{}
	unreadMessageCount := 0

	if auth.Check(r) {
		user = auth.User[models.User](r.Context())
		var err error
		unreadMessageCount, err = model.Query[models.Message]().
			WhereEq("receiver_id", user.ID).
			WhereEq("is_read", false).
			Count(r)
		if err != nil {
			return nil, err
		}

		userRoles, err := authorization.RolesFor(r, user)
		if err != nil {
			return nil, err
		}
		for _, role := range userRoles {
			roles = append(roles, role.Name)
		}

		pages, err := authorization.PagesFor(r, user)
		if err != nil {
			return nil, err
		}
		nav = pages
	}

	props["auth"] = inertia.Props{
		"user":                 user,
		"abilities":            []string{},
		"roles":                roles,
		"nav":                  nav,
		"unread_message_count": unreadMessageCount,
	}

	return props, nil
}
