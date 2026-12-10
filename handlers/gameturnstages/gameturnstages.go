package gameturnstages

import (
	"errors"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r, "game")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	step, err := actions.AdvanceTurnStage(r, &game)
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrNoOpenTurn), errors.Is(err, actions.ErrNoActiveTurnRun):
			return web.Invalid("turn", "Lock the current turn before running turn stages.")
		case errors.Is(err, actions.ErrAllStagesCompleted):
			return web.Invalid("turn", "All turn stages have already been completed.")
		case errors.Is(err, actions.ErrInvalidTurnSeed):
			return web.Invalid("turn", "The active turn run has an invalid random seed.")
		default:
			return web.Fail(err)
		}
	}

	stageLabel := step.Name
	for _, s := range models.TurnStages {
		if s.Key == step.Name {
			stageLabel = s.Label
			break
		}
	}

	inertia.Flash(r, "toast", fmt.Sprintf("%s stage completed.", stageLabel))

	return web.RedirectRoute("games.turns.show", "game", &game)
}
