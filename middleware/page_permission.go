package middleware

import (
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/authorization"
	"app/models"
)

type PageAction int

const (
	Read PageAction = iota
	Add
	Update
	Remove
)

type RequirePagePermission struct {
	Action PageAction
}

func (m RequirePagePermission) Handle(r *web.Request, next web.Next) *web.Response {
	if !auth.Check(r) {
		return web.Fail(auth.ErrUnauthenticated)
	}

	user := auth.User[models.User](r.Context())

	role, err := authorization.FirstRole(r, user)
	if err != nil {
		return web.Fail(err)
	}
	if role == nil {
		return web.Abort(http.StatusForbidden)
	}

	if role.IsAdmin {
		return next(r)
	}

	page, err := matchPage(r, r.URL.Path)
	if err != nil {
		return web.Fail(err)
	}
	if page == nil {
		return web.Abort(http.StatusForbidden)
	}

	perm, err := model.Query[models.PagePermission]().
		WhereEq("role_id", role.ID).
		WhereEq("page_id", page.ID).
		First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusForbidden)
	}
	if err != nil {
		return web.Fail(err)
	}

	allowed := false
	switch m.Action {
	case Read:
		allowed = perm.CanRead
	case Add:
		allowed = perm.CanAdd
	case Update:
		allowed = perm.CanUpdate
	case Remove:
		allowed = perm.CanRemove
	}

	if !allowed {
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}

func matchPage(r *web.Request, path string) (*models.Page, error) {
	pages, err := model.Query[models.Page]().Get(r)
	if err != nil {
		return nil, err
	}

	var match *models.Page
	for i := range pages {
		base := strings.TrimRight(pages[i].RoutePath, "/")
		if path == base || strings.HasPrefix(path, base+"/") {
			if match == nil || len(base) > len(strings.TrimRight(match.RoutePath, "/")) {
				match = &pages[i]
			}
		}
	}

	return match, nil
}
