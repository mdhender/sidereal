package gamegalaxytemplates

import (
	"context"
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

type UpdateTemplatePlanet struct {
	TemperatureClass int                        `json:"temperature_class"`
	PressureClass    int                        `json:"pressure_class"`
	Diameter         int                        `json:"diameter"`
	Gravity          int                        `json:"gravity"`
	MiningDifficulty int                        `json:"mining_difficulty"`
	EconEfficiency   int                        `json:"econ_efficiency"`
	IsHome           bool                       `json:"is_home"`
	Gases            []actions.TemplateGasInput `json:"gases"`
}

func (f *UpdateTemplatePlanet) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TemperatureClass, rule.Between(1, 30)),
		rule.Field(&f.PressureClass, rule.Between(0, 29)),
		rule.Field(&f.Diameter, rule.Between(3, 250)),
		rule.Field(&f.Gravity, rule.Between(1, 2000)),
		rule.Field(&f.MiningDifficulty, rule.Between(1, 2000)),
		rule.Field(&f.EconEfficiency, rule.Between(0, 200)),
		rule.Field(&f.Gases, rule.Func(f.validateGases)),
	)
}

func (f *UpdateTemplatePlanet) validateGases(_ context.Context, field validation.Field) error {
	if f.PressureClass == 0 || len(f.Gases) == 0 {
		if f.IsHome {
			return field.Fail("The home planet must have an atmosphere containing oxygen (O2).")
		}
		return nil
	}
	if len(f.Gases) > 4 {
		return field.Fail("A planet may have at most 4 atmospheric gases.")
	}

	seen := make(map[int]bool, len(f.Gases))
	total := 0
	hasO2 := false
	for _, g := range f.Gases {
		if g.Gas < 1 || g.Gas > 13 {
			return field.Fail("Each gas code must be between 1 and 13.")
		}
		if g.Percent < 1 || g.Percent > 100 {
			return field.Fail("Each gas percentage must be between 1 and 100.")
		}
		if seen[g.Gas] {
			return field.Fail("Duplicate gases are not allowed on the same planet.")
		}
		seen[g.Gas] = true
		if g.Gas == galaxy.GasO2 {
			hasO2 = true
		}
		total += g.Percent
	}

	if total != 100 {
		return field.Fail("Atmospheric gas percentages must sum to 100%.")
	}
	if f.IsHome && !hasO2 {
		return field.Fail("The home planet must have an atmosphere containing oxygen (O2).")
	}

	return nil
}

func Index(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r, "game")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	templates, err := actions.LoadHomeTemplates(r, game.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Games/GalaxyTemplates", inertia.Props{
		"game":          game,
		"templates":     templates,
		"canEdit":       game.CanModifyGalaxy(),
		"suggestedSeed": actions.RandomGalaxySeed(),
	})
}

func Update(r *web.Request) *web.Response {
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
	orbit, err := r.PathInt("orbit")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[UpdateTemplatePlanet]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.UpdateTemplatePlanet(r, &game, int(numPlanets), int(orbit), actions.TemplatePlanetUpdate{
		TemperatureClass: form.TemperatureClass,
		PressureClass:    form.PressureClass,
		Diameter:         form.Diameter,
		Gravity:          form.Gravity,
		MiningDifficulty: form.MiningDifficulty,
		EconEfficiency:   form.EconEfficiency,
		IsHome:           form.IsHome,
		Gases:            form.Gases,
	})
	if err != nil {
		if errors.Is(err, actions.ErrGalaxyLocked) {
			return web.Invalid("template", "Home system templates are locked after the galaxy is committed.")
		}
		if errors.Is(err, actions.ErrTemplatePlanetNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, actions.ErrHomePlanetRequiresOxygen) {
			return web.Invalid("gases", "The home planet must have an atmosphere containing oxygen (O2).")
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Template planet updated.")

	return web.RedirectRoute("games.galaxy.templates.index", "game", &game)
}
