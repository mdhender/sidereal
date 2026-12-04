package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/about"
	"app/handlers/admindashboard"
	"app/handlers/adminusers"
	"app/handlers/dashboard"
	"app/handlers/games"
	"app/handlers/gameusers"
	"app/handlers/impersonations"
	"app/handlers/invitationacceptances"
	"app/handlers/invitations"
	"app/handlers/sessions"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	route.Get("/about", about.Show).Name("about")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)

		route.Get("/invitations/{token}", invitationacceptances.Show).Name("invitations.accept")
		route.Post("/invitations/{token}", invitationacceptances.Store).Name("invitations.accept.store")
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Get("/dashboard", dashboard.Show).Name("dashboard")

		route.Delete("/impersonation", impersonations.Destroy).Name("impersonation.destroy")

		route.Get("/games", games.Index).Name("games.index")
		route.Get("/games/create", games.Create).Name("games.create")
		route.Post("/games", games.Store).Name("games.store")
		route.Get("/games/{game}", games.Show).Name("games.show")
		route.Get("/games/{game}/edit", games.Edit).Name("games.edit")
		route.Patch("/games/{game}", games.Update).Name("games.update")
		route.Delete("/games/{game}", games.Destroy).Name("games.destroy")

		route.Post("/games/{game}/users", gameusers.Store).Name("games.users.store")
		route.Patch("/games/{game}/users/{user}", gameusers.Update).Name("games.users.update")
		route.Delete("/games/{game}/users/{user}", gameusers.Destroy).Name("games.users.destroy")

		route.Get("/admin", admindashboard.Show).Name("admin.show")
		route.Get("/admin/users", adminusers.Index).Name("admin.users.index")
		route.Patch("/admin/users/{user}", adminusers.Update).Name("admin.users.update")
		route.Post("/admin/users/{user}/impersonate", impersonations.Store).Name("admin.users.impersonate")

		route.Get("/admin/invitations", invitations.Index).Name("admin.invitations.index")
		route.Post("/admin/invitations", invitations.Store).Name("admin.invitations.store")
		route.Delete("/admin/invitations/{invitation}", invitations.Destroy).Name("admin.invitations.destroy")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
