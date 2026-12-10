package orderdrafts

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

type SaveDraftInput struct {
	Orders *[]actions.OrderEntry `json:"orders"`
}

func Store(r *web.Request) *web.Response {
	game, species, turn, resp := resolveEditableOrderTarget(r)
	if resp != nil {
		return resp
	}

	var input SaveDraftInput
	if r.Request.ContentLength != 0 {
		bound, err := r.Bind[SaveDraftInput]()
		if err != nil {
			return web.Fail(err)
		}
		input = bound
	}

	user := models.CurrentUser(r)
	if input.Orders != nil {
		rev, validation, err := actions.SaveOrderDraft(r, &game, &turn, species, user.ID, *input.Orders)
		if err != nil {
			return handleDraftError(err)
		}
		if validation.Valid {
			inertia.Flash(r, "toast", fmt.Sprintf("Draft revision #%d saved.", rev.RevisionNo))
		} else {
			inertia.Flash(r, "toast", fmt.Sprintf("Draft revision #%d saved with %d validation errors.", rev.RevisionNo, len(validation.Errors)))
		}
		return web.RedirectRoute("games.orders.show", "game", &game)
	}

	rev, err := actions.StartOrderDraft(r, &game, &turn, species, user.ID)
	if err != nil {
		return handleDraftError(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Started draft revision #%d. Your previous submission remains active until you submit.", rev.RevisionNo))

	return web.RedirectRoute("games.orders.show", "game", &game)
}

func Update(r *web.Request) *web.Response {
	game, species, turn, resp := resolveEditableOrderTarget(r)
	if resp != nil {
		return resp
	}

	input, err := r.Bind[SaveDraftInput]()
	if err != nil {
		return web.Fail(err)
	}

	orders := []actions.OrderEntry{}
	if input.Orders != nil {
		orders = *input.Orders
	}

	user := models.CurrentUser(r)
	rev, validation, err := actions.SaveOrderDraft(r, &game, &turn, species, user.ID, orders)
	if err != nil {
		return handleDraftError(err)
	}

	if validation.Valid {
		inertia.Flash(r, "toast", fmt.Sprintf("Draft revision #%d saved.", rev.RevisionNo))
	} else {
		inertia.Flash(r, "toast", fmt.Sprintf("Draft revision #%d saved with %d validation errors.", rev.RevisionNo, len(validation.Errors)))
	}

	return web.RedirectRoute("games.orders.show", "game", &game)
}

func Destroy(r *web.Request) *web.Response {
	game, species, turn, resp := resolveEditableOrderTarget(r)
	if resp != nil {
		return resp
	}

	if err := actions.DiscardOrderDraft(r, &game, &turn, species); err != nil {
		return handleDraftError(err)
	}

	inertia.Flash(r, "toast", "Draft discarded.")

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

func handleDraftError(err error) *web.Response {
	switch {
	case errors.Is(err, actions.ErrGameNotLaunched):
		return web.Invalid("orders", "Orders are not available until the game has launched.")
	case errors.Is(err, actions.ErrOrdersLocked):
		return web.Invalid("orders", "Orders are locked while the current turn is being processed.")
	default:
		return web.Fail(err)
	}
}
