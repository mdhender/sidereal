package gameturnlocks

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

	user := models.CurrentUser(r)
	run, err := actions.LockCurrentTurn(r, &game, user.ID)
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrTurnNotReady):
			return web.Invalid("turn", "Commit the galaxy before locking Turn 0.")
		case errors.Is(err, actions.ErrNoOpenTurn):
			return web.Invalid("turn", "No open turn is available to lock.")
		case errors.Is(err, actions.ErrTurnAlreadyLocked):
			return web.Invalid("turn", "The current turn is already locked for processing.")
		case errors.Is(err, actions.ErrInvalidTurnSeed):
			return web.Invalid("turn", "The current turn has an invalid random seed.")
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Turn %d locked. Ready to run turn stages.", run.TurnNo))

	return web.RedirectRoute("games.turns.show", "game", &game)
}

func Destroy(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r, "game")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	if err := actions.UnlockCurrentTurn(r, &game); err != nil {
		switch {
		case errors.Is(err, actions.ErrNoOpenTurn), errors.Is(err, actions.ErrNoActiveTurnRun):
			return web.Invalid("turn", "There is no locked turn run to unlock.")
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Turn unlocked. Processing run cancelled.")

	return web.RedirectRoute("games.turns.show", "game", &game)
}
