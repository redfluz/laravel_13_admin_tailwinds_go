package pages

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/authorization"
	"app/models"
)

type StoreForm struct {
	Name      string `json:"name"`
	RoutePath string `json:"route_path"`
	Icon      string `json:"icon"`
	Order     int64  `json:"order"`
}

func (f *StoreForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(1), rule.Max(100)),
		rule.Field(&f.RoutePath, rule.Required, rule.Min(1), rule.Max(200), rule.StartsWith("/"), rule.Unique("pages", "route_path")),
		rule.Field(&f.Icon, rule.Max(100)),
	)
}

type UpdateForm struct {
	Name      string `json:"name"`
	RoutePath string `json:"route_path"`
	Icon      string `json:"icon"`
	Order     int64  `json:"order"`

	pageID int64
}

func (f *UpdateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(1), rule.Max(100)),
		rule.Field(&f.RoutePath, rule.Required, rule.Min(1), rule.Max(200), rule.StartsWith("/"), rule.Unique("pages", "route_path").Ignore(f.pageID)),
		rule.Field(&f.Icon, rule.Max(100)),
	)
}

func Index(r *web.Request) *web.Response {
	pages, err := model.Query[models.Page]().OrderBy("order").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Pages/Index", inertia.Props{"pages": pages})
}

func Create(*web.Request) *web.Response {
	return inertia.Render("Pages/Create", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreForm]()
	if err != nil {
		return web.Fail(err)
	}

	page := models.Page{
		Name:      form.Name,
		RoutePath: form.RoutePath,
		Icon:      form.Icon,
		Order:     form.Order,
	}
	if page.Icon == "" {
		page.Icon = "layout-list"
	}

	if err := model.Create(r, &page); err != nil {
		return web.Fail(err)
	}

	if err := authorization.SeedPermissionsForPage(r, &page); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/pages").With("status", "Page added. Go to Page Permissions to open access for each role.")
}

func Edit(r *web.Request) *web.Response {
	page, err := model.FromRoute[models.Page](r, "page")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Pages/Edit", inertia.Props{"page": page})
}

func Update(r *web.Request) *web.Response {
	page, err := model.FromRoute[models.Page](r, "page")
	if err != nil {
		return web.Fail(err)
	}

	form := UpdateForm{pageID: page.ID}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	page.Name = form.Name
	page.RoutePath = form.RoutePath
	page.Icon = form.Icon
	page.Order = form.Order

	if err := model.Save(r, &page); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/pages").With("status", "Page saved.")
}

func Destroy(r *web.Request) *web.Response {
	page, err := model.FromRoute[models.Page](r, "page")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &page); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/pages").With("status", "Page removed.")
}
