package gameturnreleases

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

	nextTurn, err := actions.ApproveAndReleaseTurn(r, &game)
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrNoOpenTurn), errors.Is(err, actions.ErrNoActiveTurnRun):
			return web.Invalid("turn", "Lock and process the current turn before approving and releasing.")
		case errors.Is(err, actions.ErrStagesIncomplete):
			return web.Invalid("turn", fmt.Sprintf("Complete all %d stages before approving and releasing the next turn.", len(models.TurnStages)))
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Turn %d approved and released. Players are now unlocked.", nextTurn.TurnNo))

	return web.RedirectRoute("games.turns.show", "game", &game)
}
