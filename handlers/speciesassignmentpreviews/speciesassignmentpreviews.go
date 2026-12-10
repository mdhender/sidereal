package speciesassignmentpreviews

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/engine/galaxy"
	"app/models"
)

type StorePreview struct {
	UserID        int64  `json:"user_id"`
	SelectionMode string `json:"selection_mode"`
	X             *int   `json:"x"`
	Y             *int   `json:"y"`
	Z             *int   `json:"z"`
	Seed          string `json:"seed"`
}

func (f *StorePreview) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, rule.Required, rule.Min(1)),
		rule.Field(&f.SelectionMode, rule.Required, rule.In("direct", "random")),
	)
}

func Store(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r, "game")
	if err != nil {
		return web.Fail(err)
	}

	species, err := model.FromRoute[models.Species](r, "species")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StorePreview]()
	if err != nil {
		return web.Fail(err)
	}

	preview, err := actions.PreviewSpeciesAssignment(r, &game, &species, actions.PreviewSpeciesAssignmentParams{
		UserID:        form.UserID,
		SelectionMode: form.SelectionMode,
		X:             form.X,
		Y:             form.Y,
		Z:             form.Z,
		Seed:          form.Seed,
	})
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrGalaxyNotCommitted):
			return web.Invalid("species", "Commit the galaxy before assigning players to species.")
		case errors.Is(err, actions.ErrGameLaunched):
			return web.Invalid("species", "Species assignments are locked after the game launches.")
		case errors.Is(err, actions.ErrTurnLocked):
			return web.Invalid("species", "Species assignments are locked while Turn 0 is being processed.")
		case errors.Is(err, actions.ErrSpeciesNotFound):
			return web.Abort(http.StatusNotFound)
		case errors.Is(err, actions.ErrSpeciesAlreadyAssigned):
			return web.Invalid("species", "This species has already been assigned.")
		case errors.Is(err, actions.ErrPlayerNotEligible):
			return web.Invalid("user_id", "Selected user is not a player in this game.")
		case errors.Is(err, actions.ErrPlayerAlreadyAssigned):
			return web.Invalid("user_id", "Selected player is already assigned to another species.")
		case errors.Is(err, actions.ErrHomeSystemUnavailable):
			return web.Invalid("system", "Selected star system is not an unclaimed potential home system.")
		case errors.Is(err, actions.ErrNoUnclaimedHomeSystems):
			return web.Invalid("system", "No unclaimed potential home systems remain.")
		case errors.Is(err, galaxy.ErrSeedZero):
			return web.Invalid("seed", "The seed must be a positive integer.")
		case errors.Is(err, galaxy.ErrTemplateMissingHome), errors.Is(err, galaxy.ErrHomePlanetMissingOxygen):
			return web.Invalid("system", "The matching home system template is missing an oxygen-bearing home planet.")
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "assignmentPreview", preview)

	return web.RedirectRoute("games.species.index", "game", &game)
}
