package gameorders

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

	if err := auth.Authorize(r, models.ViewGame(&game)); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	species, err := actions.FindPlayerSpecies(r, game.ID, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if species == nil {
		return web.Abort(http.StatusForbidden)
	}

	turn, err := actions.FindOpenTurn(r, game.ID)
	if err != nil {
		if errors.Is(err, actions.ErrNoOpenTurn) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewSpeciesOrders(&game, &turn, species)); err != nil {
		return web.Fail(err)
	}

	canEdit, err := auth.Can(r, models.EditSpeciesOrders(&game, species))
	if err != nil {
		return web.Fail(err)
	}
	canManage, err := auth.Can(r, models.ManageGame(&game))
	if err != nil {
		return web.Fail(err)
	}

	workbench, err := actions.LoadOrderWorkbench(r, &game, &turn, species, canEdit)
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
