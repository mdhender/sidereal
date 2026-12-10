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
	"app/handlers/gamegalaxies"
	"app/handlers/gamegalaxycommits"
	"app/handlers/gamegalaxytemplates"
	"app/handlers/gameorders"
	"app/handlers/games"
	"app/handlers/gamespecies"
	"app/handlers/gameturnlocks"
	"app/handlers/gameturnorders"
	"app/handlers/gameturnreleases"
	"app/handlers/gameturnreports"
	"app/handlers/gameturns"
	"app/handlers/gameturnstageruns"
	"app/handlers/gameturnstages"
	"app/handlers/gameusers"
	"app/handlers/impersonations"
	"app/handlers/invitationacceptances"
	"app/handlers/invitations"
	"app/handlers/orderdrafts"
	"app/handlers/ordersubmissions"
	"app/handlers/sessions"
	"app/handlers/speciesassignmentpreviews"
	"app/handlers/speciesassignments"
	"app/handlers/templateregenerations"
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

		route.Get("/games/{game}/members", gameusers.Index).Name("games.users.index")
		route.Post("/games/{game}/users", gameusers.Store).Name("games.users.store")
		route.Patch("/games/{game}/users/{user}", gameusers.Update).Name("games.users.update")
		route.Delete("/games/{game}/users/{user}", gameusers.Destroy).Name("games.users.destroy")

		route.Get("/games/{game}/galaxy", gamegalaxies.Show).Name("games.galaxy.show")
		route.Post("/games/{game}/galaxy", gamegalaxies.Store).Name("games.galaxy.store")
		route.Delete("/games/{game}/galaxy", gamegalaxies.Destroy).Name("games.galaxy.destroy")
		route.Post("/games/{game}/galaxy/commit", gamegalaxycommits.Store).Name("games.galaxy.commit")
		route.Get("/games/{game}/galaxy/templates", gamegalaxytemplates.Index).Name("games.galaxy.templates.index")
		route.Patch("/games/{game}/galaxy/templates/{numPlanets}/{orbit}", gamegalaxytemplates.Update).Name("games.galaxy.templates.update")
		route.Post("/games/{game}/galaxy/templates/{numPlanets}/regenerate", templateregenerations.Store).Name("games.galaxy.templates.regenerate")

		route.Get("/games/{game}/species", gamespecies.Index).Name("games.species.index")
		route.Post("/games/{game}/species/{species}/assignment/preview", speciesassignmentpreviews.Store).Name("games.species.assignment.preview")
		route.Post("/games/{game}/species/{species}/assignment", speciesassignments.Store).Name("games.species.assignment.store")
		route.Get("/games/{game}/species/{species}/edit", gamespecies.Edit).Name("games.species.edit")
		route.Patch("/games/{game}/species/{species}", gamespecies.Update).Name("games.species.update")

		route.Get("/games/{game}/turns", gameturns.Show).Name("games.turns.show")
		route.Post("/games/{game}/turns/lock", gameturnlocks.Store).Name("games.turns.lock.store")
		route.Delete("/games/{game}/turns/lock", gameturnlocks.Destroy).Name("games.turns.lock.destroy")
		route.Post("/games/{game}/turns/stages", gameturnstages.Store).Name("games.turns.stages.store")
		route.Post("/games/{game}/turns/stages/all", gameturnstageruns.Store).Name("games.turns.stages.all.store")
		route.Post("/games/{game}/turns/release", gameturnreleases.Store).Name("games.turns.release.store")
		route.Get("/games/{game}/turns/{turnNo}/reports/{species}", gameturnreports.Show).Name("games.turns.reports.show")
		route.Get("/games/{game}/turns/{turnNo}/orders/{species}", gameturnorders.Show).Name("games.turns.orders.show")

		route.Get("/games/{game}/orders", gameorders.Show).Name("games.orders.show")
		route.Post("/games/{game}/orders/draft", orderdrafts.Store).Name("games.orders.draft.store")
		route.Put("/games/{game}/orders/draft", orderdrafts.Update).Name("games.orders.draft.update")
		route.Delete("/games/{game}/orders/draft", orderdrafts.Destroy).Name("games.orders.draft.destroy")
		route.Post("/games/{game}/orders/submission", ordersubmissions.Store).Name("games.orders.submission.store")
		route.Delete("/games/{game}/orders/submission", ordersubmissions.Destroy).Name("games.orders.submission.destroy")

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
