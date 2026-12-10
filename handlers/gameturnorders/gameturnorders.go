package gameturnorders

import (
	"errors"
	"net/http"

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

	turnNo, err := r.PathInt("turnNo")
	if err != nil || turnNo < 1 {
		return web.Abort(http.StatusNotFound)
	}

	species, err := model.FromRoute[models.Species](r, "species")
	if err != nil {
		return web.Fail(err)
	}

	turn, err := actions.FindTurnByNo(r, game.ID, int(turnNo))
	if err != nil {
		if errors.Is(err, actions.ErrTurnNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewSpeciesOrders(&game, &turn, &species)); err != nil {
		return web.Fail(err)
	}

	canEdit := false
	if turn.ReleasedAt == nil {
		canEdit, err = auth.Can(r, models.EditSpeciesOrders(&game, &species))
		if err != nil {
			return web.Fail(err)
		}
	}
	canManage, err := auth.Can(r, models.ManageGame(&game))
	if err != nil {
		return web.Fail(err)
	}

	workbench, err := actions.LoadOrderWorkbench(r, &game, &turn, &species, canEdit)
	if err != nil {
		if errors.Is(err, actions.ErrSpeciesNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	return inertia.Render("Games/Orders", inertia.Props{
		"game":      game,
		"workbench": workbench,
		"canManage": canManage,
	})
}
