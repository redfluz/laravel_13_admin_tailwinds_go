package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/activity"
	authhandler "app/handlers/auth"
	"app/handlers/dashboard"
	"app/handlers/messages"
	"app/handlers/pagepermissions"
	"app/handlers/pages"
	"app/handlers/profile"
	"app/handlers/roles"
	"app/handlers/users"
	"app/middleware"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", authhandler.ShowLogin).Name("login")
		route.Post("/login", authhandler.Login)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", authhandler.Logout)
		route.Get("/profile", profile.Edit)
		route.Patch("/profile/email", profile.UpdateEmail)
		route.Patch("/profile/password", profile.UpdatePassword)
		route.Get("/", func(*web.Request) *web.Response {
			return web.Redirect("/dashboard")
		})
		route.Get("/dashboard", dashboard.Index)

		route.Get("/users/export/pdf", users.Export).Middleware(middleware.RequirePagePermission{Action: middleware.Read})

		route.Get("/users", users.Index).Middleware(middleware.RequirePagePermission{Action: middleware.Read})
		route.Get("/users/create", users.Create).Middleware(middleware.RequirePagePermission{Action: middleware.Add})
		route.Post("/users", users.Store).Middleware(middleware.RequirePagePermission{Action: middleware.Add})
		route.Get("/users/{user}/edit", users.Edit).Middleware(middleware.RequirePagePermission{Action: middleware.Update})
		route.Put("/users/{user}", users.Update).Middleware(middleware.RequirePagePermission{Action: middleware.Update})
		route.Patch("/users/{user}", users.Update).Middleware(middleware.RequirePagePermission{Action: middleware.Update})
		route.Delete("/users/{user}", users.Destroy).Middleware(middleware.RequirePagePermission{Action: middleware.Remove})

		route.Get("/roles", roles.Index).Middleware(middleware.RequirePagePermission{Action: middleware.Read})
		route.Get("/roles/create", roles.Create).Middleware(middleware.RequirePagePermission{Action: middleware.Add})
		route.Post("/roles", roles.Store).Middleware(middleware.RequirePagePermission{Action: middleware.Add})
		route.Get("/roles/{role}/edit", roles.Edit).Middleware(middleware.RequirePagePermission{Action: middleware.Update})
		route.Put("/roles/{role}", roles.Update).Middleware(middleware.RequirePagePermission{Action: middleware.Update})
		route.Patch("/roles/{role}", roles.Update).Middleware(middleware.RequirePagePermission{Action: middleware.Update})
		route.Delete("/roles/{role}", roles.Destroy).Middleware(middleware.RequirePagePermission{Action: middleware.Remove})

		route.Get("/pages", pages.Index).Middleware(middleware.RequirePagePermission{Action: middleware.Read})
		route.Get("/pages/create", pages.Create).Middleware(middleware.RequirePagePermission{Action: middleware.Add})
		route.Post("/pages", pages.Store).Middleware(middleware.RequirePagePermission{Action: middleware.Add})
		route.Get("/pages/{page}/edit", pages.Edit).Middleware(middleware.RequirePagePermission{Action: middleware.Update})
		route.Put("/pages/{page}", pages.Update).Middleware(middleware.RequirePagePermission{Action: middleware.Update})
		route.Patch("/pages/{page}", pages.Update).Middleware(middleware.RequirePagePermission{Action: middleware.Update})
		route.Delete("/pages/{page}", pages.Destroy).Middleware(middleware.RequirePagePermission{Action: middleware.Remove})

		route.Get("/page-permissions", pagepermissions.Index).Middleware(middleware.RequirePagePermission{Action: middleware.Read})
		route.Put("/page-permissions", pagepermissions.Update).Middleware(middleware.RequirePagePermission{Action: middleware.Update})

		route.Get("/activity", activity.Index).Middleware(middleware.RequirePagePermission{Action: middleware.Read})

		route.Get("/messages", messages.Index).Name("messages.index")
		route.Get("/messages/{user}", messages.Show).Name("messages.show")
		route.Post("/messages/{user}/send", messages.Send).Name("messages.send")
		route.Post("/messages/{user}/mark-read", messages.MarkAsRead).Name("messages.mark-read")
		route.Delete("/messages/{message}", messages.Destroy).Name("messages.destroy")
		route.Delete("/messages/{user}/conversation", messages.DestroyConversation).Name("messages.destroy-conversation")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
