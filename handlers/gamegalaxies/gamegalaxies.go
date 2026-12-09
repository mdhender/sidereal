package gamegalaxies

import (
	"context"
	"errors"
	"strconv"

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

type StoreGalaxy struct {
	Seed            string `json:"seed"`
	GalaxyRadius    *int   `json:"galaxy_radius"`
	StarCount       *int   `json:"star_count"`
	SpeciesCapacity int    `json:"species_capacity"`
	SpeciesRadius   int    `json:"species_radius"`
	LessCrowded     bool   `json:"less_crowded"`
}

func (f *StoreGalaxy) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Seed, rule.Required, rule.Max(20), rule.Func(validateSeed)),
		rule.Field(&f.GalaxyRadius, rule.Func(validateOptionalRange(galaxy.MinRadius, galaxy.MaxRadius))),
		rule.Field(&f.StarCount, rule.Func(validateOptionalRange(galaxy.MinStars, galaxy.MaxStars))),
		rule.Field(&f.SpeciesCapacity, rule.Required, rule.Between(galaxy.MinSpecies, galaxy.MaxSpecies)),
		rule.Field(&f.SpeciesRadius, rule.Required, rule.Between(galaxy.MinSpeciesRadius, galaxy.MaxRadius/2)),
	)
}

func Show(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r, "game")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	summary, systems, err := actions.LoadGalaxyState(r, &game)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Games/Galaxy", inertia.Props{
		"game":          game,
		"summary":       summary,
		"systems":       systems,
		"suggestedSeed": actions.RandomGalaxySeed(),
	})
}

func Store(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r, "game")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreGalaxy]()
	if err != nil {
		return web.Fail(err)
	}

	radius := 0
	if form.GalaxyRadius != nil {
		radius = *form.GalaxyRadius
	}
	stars := 0
	if form.StarCount != nil {
		stars = *form.StarCount
	}

	err = actions.GenerateGalaxyPreview(r, &game, actions.GalaxyParams{
		Seed:            form.Seed,
		GalaxyRadius:    radius,
		StarCount:       stars,
		SpeciesCapacity: form.SpeciesCapacity,
		SpeciesRadius:   form.SpeciesRadius,
		LessCrowded:     form.LessCrowded,
	})
	if err != nil {
		var placementErr *galaxy.HomeSystemPlacementError
		switch {
		case errors.Is(err, actions.ErrGalaxyLocked):
			return web.Invalid("seed", "This galaxy has already been committed and cannot be regenerated.")
		case errors.Is(err, galaxy.ErrSeedZero):
			return web.Invalid("seed", "The seed must be a positive integer.")
		case errors.Is(err, galaxy.ErrSpeciesOutOfRange):
			return web.Invalid("species_capacity", "Species capacity must be between 1 and 100.")
		case errors.Is(err, galaxy.ErrSpeciesRadiusOutOfRange):
			return web.Invalid("species_radius", "Minimum distance between home systems must be between 1 and half the galaxy radius.")
		case errors.Is(err, galaxy.ErrStarsOutOfRange):
			return web.Invalid("star_count", "Star count must be between 12 and 1000.")
		case errors.Is(err, galaxy.ErrRadiusOutOfRange):
			return web.Invalid("galaxy_radius", "Galaxy radius must be between 6 and 50 parsecs.")
		case errors.Is(err, galaxy.ErrTooCrowded):
			return web.Invalid("star_count", "Too crowded: increase the galaxy radius or reduce the star count (volume/stars must be at least 50).")
		case errors.Is(err, galaxy.ErrTooSparse):
			return web.Invalid("star_count", "Too sparse: reduce the galaxy radius or increase the star count (volume/stars must be at most 3200).")
		case errors.As(err, &placementErr):
			return web.Invalid("species_radius", placementErr.Error()+". Lower the minimum distance, reduce species capacity, increase star count, or try another seed.")
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Galaxy preview generated.")

	return web.RedirectRoute("games.galaxy.show", "game", &game)
}

func Destroy(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r, "game")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	if err := actions.ResetGalaxy(r, &game); err != nil {
		if errors.Is(err, actions.ErrGalaxyLocked) {
			return web.Invalid("seed", "This galaxy has already been committed and cannot be reset.")
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Galaxy preview cleared.")

	return web.RedirectRoute("games.galaxy.show", "game", &game)
}

func validateSeed(_ context.Context, field validation.Field) error {
	raw := field.String()
	if raw == "" {
		return nil
	}

	val, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || val == 0 {
		return field.Fail("The :attribute must be a positive integer.")
	}

	return nil
}

func validateOptionalRange(minVal, maxVal int) func(context.Context, validation.Field) error {
	return func(_ context.Context, field validation.Field) error {
		if field.Value == nil {
			return nil
		}

		val, ok := field.Number()
		if !ok || val == 0 {
			return nil
		}
		if val < float64(minVal) || val > float64(maxVal) {
			return field.Fail("The :attribute must be between " + strconv.Itoa(minVal) + " and " + strconv.Itoa(maxVal) + ".")
		}

		return nil
	}
}
