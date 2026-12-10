package gameturns

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r, "game")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	workflow, err := actions.LoadTurnWorkflowState(r, &game)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Games/Turns", inertia.Props{
		"game":     game,
		"workflow": workflow,
	})
}
