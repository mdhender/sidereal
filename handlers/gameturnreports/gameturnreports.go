package gameturnreports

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
	if err != nil || turnNo < 0 {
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

	if err := auth.Authorize(r, models.ViewTurnReport(&game, &turn, &species)); err != nil {
		return web.Fail(err)
	}

	report, err := actions.LoadTurnReport(r, &game, &turn, &species)
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrTurnReportNotReady),
			errors.Is(err, actions.ErrSpeciesNotFound),
			errors.Is(err, actions.ErrSpeciesNotAssigned):
			return web.Abort(http.StatusNotFound)
		default:
			return web.Fail(err)
		}
	}

	canManage, err := auth.Can(r, models.ManageGame(&game))
	if err != nil {
		return web.Fail(err)
	}

	speciesLinks := []actions.ReportSpeciesLink{}
	if canManage {
		speciesLinks, err = actions.ListReportableSpecies(r, game.ID, turn.TurnNo)
		if err != nil {
			return web.Fail(err)
		}
	}

	var openOrderTurnNo *int
	user := models.CurrentUser(r)
	if game.IsLaunched() && species.UserID != nil && *species.UserID == user.ID {
		if openTurn, openErr := actions.FindOpenTurn(r, game.ID); openErr == nil && openTurn.TurnNo > 0 {
			n := openTurn.TurnNo
			openOrderTurnNo = &n
		}
	}

	return inertia.Render("Games/TurnReport", inertia.Props{
		"game":            game,
		"report":          report,
		"canManage":       canManage,
		"speciesLinks":    speciesLinks,
		"openOrderTurnNo": openOrderTurnNo,
	})
}
