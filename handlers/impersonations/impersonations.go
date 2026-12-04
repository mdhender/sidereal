package impersonations

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const SessionKey = "impersonator_id"

func Store(r *web.Request) *web.Response {
	if r.Session().Has(SessionKey) {
		return web.Abortf(http.StatusForbidden, "Stop impersonating the current user first.")
	}

	target, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ImpersonateUser(&target)); err != nil {
		return web.Fail(err)
	}

	admin := models.CurrentUser(r)
	r.Session().Put(SessionKey, admin.ID)

	if err := auth.Login(r, &target, false); err != nil {
		r.Session().Forget(SessionKey)

		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Now impersonating "+target.Name+".")

	return web.RedirectRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	impersonatorID, ok := r.Session().Value[int64](SessionKey)
	if !ok || impersonatorID == 0 {
		return web.Abort(http.StatusForbidden)
	}

	admin, err := model.Find[models.User](r, impersonatorID)
	if err != nil {
		return web.Fail(err)
	}

	r.Session().Forget(SessionKey)

	if err := auth.Login(r, &admin, false); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Stopped impersonating.")

	return web.RedirectRoute("admin.users.index")
}
