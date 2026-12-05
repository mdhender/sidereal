package gamegalaxycommits

import (
	"errors"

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

	if err := actions.CommitGalaxy(r, &game); err != nil {
		if errors.Is(err, actions.ErrGalaxyLocked) {
			return web.Invalid("galaxy", "This galaxy has already been committed.")
		}
		if errors.Is(err, actions.ErrGalaxyNotReady) {
			return web.Invalid("galaxy", "Generate star systems before committing the galaxy.")
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Galaxy committed for Turn 0.")

	return web.RedirectRoute("games.galaxy.show", "game", &game)
}
