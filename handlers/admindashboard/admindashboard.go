package admindashboard

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Stats struct {
	Accounts           int `json:"accounts"`
	PendingInvitations int `json:"pending_invitations"`
	Games              int `json:"games"`
	ActiveGames        int `json:"active_games"`
	QueuedJobs         int `json:"queued_jobs"`
	FailedJobs         int `json:"failed_jobs"`
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageApp()); err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)

	accounts, err := model.Query[models.User]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	pendingInvitations, err := model.Query[models.Invitation]().
		WhereNull("accepted_at").
		WhereGt("expires_at", now).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	games, err := model.Query[models.Game]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	activeGames, err := model.Query[models.Game]().
		WhereEq("status", models.GameActive).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	queuedJobs, err := db.Table("jobs").Count(r)
	if err != nil {
		return web.Fail(err)
	}

	failedJobs, err := db.Table("failed_jobs").Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Show", inertia.Props{
		"stats": Stats{
			Accounts:           accounts,
			PendingInvitations: pendingInvitations,
			Games:              games,
			ActiveGames:        activeGames,
			QueuedJobs:         queuedJobs,
			FailedJobs:         failedJobs,
		},
	})
}
