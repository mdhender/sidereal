package templateregenerations

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/engine/galaxy"
	"app/models"
)

type RegenerateTemplate struct {
	Seed *string `json:"seed"`
}

func Store(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r, "game")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	numPlanets, err := r.PathInt("numPlanets")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Bind[RegenerateTemplate]()
	if err != nil {
		return web.Fail(err)
	}

	seedStr := actions.RandomGalaxySeed()
	if form.Seed != nil && *form.Seed != "" {
		seedStr = *form.Seed
	}

	seed, err := strconv.ParseUint(seedStr, 10, 64)
	if err != nil || seed == 0 {
		return web.Invalid("seed", "The seed must be a positive integer.")
	}

	if err := actions.RegenerateHomeTemplate(r, &game, int(numPlanets), seed); err != nil {
		if errors.Is(err, actions.ErrGalaxyLocked) {
			return web.Invalid("template", "Home system templates are locked after the galaxy is committed.")
		}
		if errors.Is(err, galaxy.ErrTemplatePlanetsRange) {
			return web.Abort(http.StatusNotFound)
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Home system template regenerated.")

	return web.RedirectRoute("games.galaxy.templates.index", "game", &game)
}
