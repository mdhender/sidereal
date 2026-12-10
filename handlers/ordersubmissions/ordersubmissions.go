package ordersubmissions

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type SubmitOrdersInput struct {
	Orders *[]actions.OrderEntry `json:"orders"`
}

func Store(r *web.Request) *web.Response {
	game, species, turn, resp := resolveEditableOrderTarget(r)
	if resp != nil {
		return resp
	}

	var input SubmitOrdersInput
	if r.Request.ContentLength != 0 {
		bound, err := r.Bind[SubmitOrdersInput]()
		if err != nil {
			return web.Fail(err)
		}
		input = bound
	}

	user := models.CurrentUser(r)
	rev, validation, err := actions.SubmitOrderDraft(r, &game, &turn, species, user.ID, input.Orders)
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrOrderValidationFailed):
			return web.Invalid("orders", fmt.Sprintf("Resolve %d validation error(s) before submitting orders.", len(validation.Errors)))
		case errors.Is(err, actions.ErrNoDraftToSubmit):
			return web.Invalid("orders", "Save a draft before submitting orders.")
		case errors.Is(err, actions.ErrGameNotLaunched):
			return web.Invalid("orders", "Orders are not available until the game has launched.")
		case errors.Is(err, actions.ErrOrdersLocked):
			return web.Invalid("orders", "Orders are locked while the current turn is being processed.")
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Turn %d orders submitted (Revision #%d).", turn.TurnNo, rev.RevisionNo))

	return web.RedirectRoute("games.orders.show", "game", &game)
}

func Destroy(r *web.Request) *web.Response {
	game, species, turn, resp := resolveEditableOrderTarget(r)
	if resp != nil {
		return resp
	}

	rev, err := actions.WithdrawOrderSubmission(r, &game, &turn, species)
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrNoActiveSubmission):
			return web.Invalid("orders", "There is no active submitted revision to withdraw.")
		case errors.Is(err, actions.ErrGameNotLaunched):
			return web.Invalid("orders", "Orders are not available until the game has launched.")
		case errors.Is(err, actions.ErrOrdersLocked):
			return web.Invalid("orders", "Orders are locked while the current turn is being processed.")
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Withdrew Turn %d submission (Revision #%d). Default orders will run unless you submit again.", turn.TurnNo, rev.RevisionNo))

	return web.RedirectRoute("games.orders.show", "game", &game)
}

func resolveEditableOrderTarget(r *web.Request) (models.Game, *models.Species, models.Turn, *web.Response) {
	game, err := model.FromRoute[models.Game](r, "game")
	if err != nil {
		return models.Game{}, nil, models.Turn{}, web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewGame(&game)); err != nil {
		return models.Game{}, nil, models.Turn{}, web.Fail(err)
	}

	user := models.CurrentUser(r)
	species, err := actions.FindPlayerSpecies(r, game.ID, user.ID)
	if err != nil {
		return models.Game{}, nil, models.Turn{}, web.Fail(err)
	}
	if species == nil {
		return models.Game{}, nil, models.Turn{}, web.Abort(http.StatusForbidden)
	}

	if err := auth.Authorize(r, models.EditSpeciesOrders(&game, species)); err != nil {
		return models.Game{}, nil, models.Turn{}, web.Fail(err)
	}

	turn, err := actions.FindOpenTurn(r, game.ID)
	if err != nil {
		if errors.Is(err, actions.ErrNoOpenTurn) {
			return models.Game{}, nil, models.Turn{}, web.Abort(http.StatusNotFound)
		}
		return models.Game{}, nil, models.Turn{}, web.Fail(err)
	}

	return game, species, turn, nil
}
