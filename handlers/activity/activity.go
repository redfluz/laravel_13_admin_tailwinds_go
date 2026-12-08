package activity

import (
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/authorization"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	user := r.User[models.User]()

	query := model.Query[models.ActivityLog]().
		OrderByDesc("created_at").
		Limit(100)

	role, err := authorization.FirstRole(r, user)
	if err != nil {
		return web.Fail(err)
	}
	if role == nil || !role.IsAdmin {
		query = query.WhereEq("causer_id", strconv.FormatInt(user.ID, 10))
	}

	activities, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	users, err := model.Query[models.User]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	causers := make(map[string]string, len(users))
	for _, user := range users {
		causers[strconv.FormatInt(user.ID, 10)] = user.Name
	}

	return inertia.Render("Activity/Index", inertia.Props{
		"activities": activities,
		"causers":    causers,
	})
}
