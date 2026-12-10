package games

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type StoreGame struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

func (StoreGame) Authorize(r *web.Request) error {
	return auth.Authorize(r, models.CreateGame())
}

func (f *StoreGame) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(2000)),
	)
}

type UpdateGame struct {
	Name        string            `json:"name"`
	Description *string           `json:"description"`
	Status      models.GameStatus `json:"status"`
}

func (f *UpdateGame) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(2000)),
		rule.Field(&f.Status, rule.Required, rule.In(models.GameActive, models.GameArchived)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	var (
		games []models.Game
		err   error
	)
	if user.IsAdmin() {
		games, err = model.Query[models.Game]().
			With("creator").
			Latest("created_at").
			OrderByDesc("id").
			Get(r)
	} else {
		games, err = memberGames(r, user.ID)
	}
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Games/Index", inertia.Props{
		"games": games,
	})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.CreateGame()); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Games/Create")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreGame]()
	if err != nil {
		return web.Fail(err)
	}

	creator := models.CurrentUser(r)
	game, err := db.TransactionValue(r, func(ctx context.Context) (models.Game, error) {
		game := models.Game{
			Name:        form.Name,
			Description: form.Description,
			Status:      models.GameActive,
			CreatedBy:   creator.ID,
		}
		if err := model.Create(ctx, &game); err != nil {
			return models.Game{}, err
		}

		membership := models.GameUser{
			GameID: game.ID,
			UserID: creator.ID,
			Role:   models.GameRoleMaster,
		}
		if err := model.Create(ctx, &membership); err != nil {
			return models.Game{}, err
		}

		return game, nil
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Game created.")

	return web.RedirectRoute("games.show", "game", &game)
}

func Show(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r, "game")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewGame(&game)); err != nil {
		return web.Fail(err)
	}

	memberCount, err := model.Query[models.GameUser]().
		WhereEq("game_id", game.ID).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	canManage, err := auth.Can(r, models.ManageGame(&game))
	if err != nil {
		return web.Fail(err)
	}

	galaxySummary, _, err := actions.LoadGalaxyState(r, &game)
	if err != nil {
		return web.Fail(err)
	}

	turnSummary, err := actions.LoadTurnSummary(r, &game)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	playerSpecies, err := actions.FindPlayerSpecies(r, game.ID, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	playerTurnReports, err := actions.LoadPlayerTurnHistory(r, &game, playerSpecies)
	if err != nil {
		return web.Fail(err)
	}

	playerOrderSummary, err := actions.LoadPlayerOrderSummary(r, &game, playerSpecies)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Games/Show", inertia.Props{
		"game":               game,
		"memberCount":        memberCount,
		"canManage":          canManage,
		"galaxySummary":      galaxySummary,
		"turnSummary":        turnSummary,
		"playerSpecies":      playerSpecies,
		"playerTurnReports":  playerTurnReports,
		"playerOrderSummary": playerOrderSummary,
	})
}

func Edit(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r, "game")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Games/Edit", inertia.Props{
		"game": game,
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

	form, err := r.Validate[UpdateGame]()
	if err != nil {
		return web.Fail(err)
	}

	game.Name = form.Name
	game.Description = form.Description
	game.Status = form.Status
	if err := model.Save(r, &game); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Game updated.")

	return web.RedirectRoute("games.show", "game", &game)
}

func Destroy(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r, "game")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &game); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Game deleted.")

	return web.RedirectRoute("games.index")
}

func memberGames(r *web.Request, userID int64) ([]models.Game, error) {
	memberships, err := model.Query[models.GameUser]().
		WhereEq("user_id", userID).
		Get(r)
	if err != nil {
		return nil, err
	}
	if len(memberships) == 0 {
		return []models.Game{}, nil
	}

	ids := make([]int64, len(memberships))
	for i, m := range memberships {
		ids[i] = m.GameID
	}

	return model.Query[models.Game]().
		With("creator").
		WhereIn("id", ids).
		Latest("created_at").
		OrderByDesc("id").
		Get(r)
}
