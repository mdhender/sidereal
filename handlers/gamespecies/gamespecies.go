package gamespecies

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"unicode"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type UpdateSpecies struct {
	Name          string `json:"name"`
	GovtName      string `json:"govt_name"`
	GovtType      string `json:"govt_type"`
	HomeworldName string `json:"homeworld_name"`
	ML            int    `json:"ml"`
	GV            int    `json:"gv"`
	LS            int    `json:"ls"`
	BI            int    `json:"bi"`
}

func (f *UpdateSpecies) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(5), rule.Max(31), rule.Func(validateGameName)),
		rule.Field(&f.GovtName, rule.Required, rule.Min(5), rule.Max(31), rule.Func(validateGameName)),
		rule.Field(&f.GovtType, rule.Required, rule.Min(5), rule.Max(31), rule.Func(validateGameName)),
		rule.Field(&f.HomeworldName, rule.Required, rule.Min(5), rule.Max(31), rule.Func(validateGameName)),
		rule.Field(&f.ML, rule.Between(0, 15)),
		rule.Field(&f.GV, rule.Between(0, 15)),
		rule.Field(&f.LS, rule.Between(0, 15)),
		rule.Field(&f.BI, rule.Between(0, 15), rule.Func(f.validateTechTotal)),
	)
}

func (f *UpdateSpecies) validateTechTotal(_ context.Context, field validation.Field) error {
	if f.ML+f.GV+f.LS+f.BI > 15 {
		return field.Fail("Starting tech levels ML + GV + LS + BI may not exceed 15.")
	}
	return nil
}

func validateGameName(_ context.Context, field validation.Field) error {
	val := strings.TrimSpace(field.String())
	if val == "" {
		return nil
	}
	if unicode.IsDigit(rune(val[0])) {
		return field.Fail("The :attribute may not start with a digit.")
	}
	if strings.ContainsAny(val, ",;\t$!\"") {
		return field.Fail("The :attribute contains invalid characters (, ; tab $ ! \").")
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

	roster, unassignedPlayers, unclaimedSystems, err := actions.LoadGameSpeciesOverview(r, &game)
	if err != nil {
		return web.Fail(err)
	}

	turnZeroLocked, err := models.IsTurnZeroLocked(r, game.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Games/Species", inertia.Props{
		"game":              game,
		"species":           roster,
		"unassignedPlayers": unassignedPlayers,
		"unclaimedSystems":  unclaimedSystems,
		"canAssign":         game.IsGalaxyCommitted() && !game.IsLaunched() && !turnZeroLocked,
		"turnZeroLocked":    turnZeroLocked,
	})
}

func Edit(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r, "game")
	if err != nil {
		return web.Fail(err)
	}

	species, err := model.FromRoute[models.Species](r, "species")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.EditSpecies(&game, &species)); err != nil {
		return web.Fail(err)
	}

	detail, homeSystem, err := actions.LoadSpeciesDetail(r, &game, &species)
	if err != nil {
		if errors.Is(err, actions.ErrSpeciesNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if !detail.Assigned {
		return web.Abort(http.StatusForbidden)
	}

	return inertia.Render("Games/SpeciesEdit", inertia.Props{
		"game":       game,
		"species":    detail,
		"homeSystem": homeSystem,
	})
}

func Update(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r, "game")
	if err != nil {
		return web.Fail(err)
	}

	species, err := model.FromRoute[models.Species](r, "species")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.EditSpecies(&game, &species)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateSpecies]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.UpdateSpeciesProfile(r, &game, &species, actions.UpdateSpeciesProfileInput{
		Name:          strings.TrimSpace(form.Name),
		GovtName:      strings.TrimSpace(form.GovtName),
		GovtType:      strings.TrimSpace(form.GovtType),
		HomeworldName: strings.TrimSpace(form.HomeworldName),
		ML:            form.ML,
		GV:            form.GV,
		LS:            form.LS,
		BI:            form.BI,
	})
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrGameLaunched):
			return web.Invalid("name", "Species configuration is locked after the game launches.")
		case errors.Is(err, actions.ErrTurnLocked):
			return web.Invalid("name", "Species configuration is locked while Turn 0 is being processed.")
		case errors.Is(err, actions.ErrSpeciesNotFound):
			return web.Abort(http.StatusNotFound)
		case errors.Is(err, actions.ErrSpeciesNotAssigned):
			return web.Invalid("name", "Your species must be assigned a homeworld before editing.")
		case errors.Is(err, actions.ErrSpeciesNameTaken):
			return web.Invalid("name", "Another species in this game already uses that name.")
		case errors.Is(err, actions.ErrTechPointsExceeded):
			return web.Invalid("bi", "Starting tech levels ML + GV + LS + BI may not exceed 15.")
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Species configuration saved.")

	return web.RedirectRoute("games.species.edit", "game", &game, "species", &species)
}
