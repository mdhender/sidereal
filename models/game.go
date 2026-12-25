package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type GameStatus string

const (
	GameActive   GameStatus = "active"
	GameArchived GameStatus = "archived"
)

func (s GameStatus) IsValid() bool {
	switch s {
	case GameActive, GameArchived:
		return true
	default:
		return false
	}
}

type GameRole string

const (
	GameRoleMaster GameRole = "game_master"
	GameRolePlayer GameRole = "player"
)

func (r GameRole) IsValid() bool {
	switch r {
	case GameRoleMaster, GameRolePlayer:
		return true
	default:
		return false
	}
}

type Game struct {
	model.Model

	ID                int64      `json:"id"`
	Name              string     `json:"name"`
	Description       *string    `json:"description"`
	Status            GameStatus `json:"status" db:",default"`
	Seed              *string    `json:"seed"`
	SpeciesCapacity   int        `json:"species_capacity" db:",default"`
	SpeciesRadius     int        `json:"species_radius" db:",default"`
	GalaxyRadius      int        `json:"galaxy_radius" db:",default"`
	StarCount         int        `json:"star_count" db:",default"`
	TurnSchedule      *string    `json:"turn_schedule"`
	GalaxyCommittedAt *time.Time `json:"galaxy_committed_at"`
	LaunchedAt        *time.Time `json:"launched_at"`
	CreatedBy         int64      `json:"created_by"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	DeletedAt         *time.Time `json:"deleted_at"`

	Creator *User      `json:"creator,omitzero" model:"belongs_to,foreign_key=created_by"`
	Members []GameUser `json:"members,omitzero" model:"has_many"`
}

func (g *Game) IsGalaxyCommitted() bool {
	return g.GalaxyCommittedAt != nil
}

func (g *Game) IsLaunched() bool {
	return g.LaunchedAt != nil
}

func (g *Game) CanModifyGalaxy() bool {
	return !g.IsGalaxyCommitted() && !g.IsLaunched()
}

type GameUser struct {
	model.Model

	ID        int64     `json:"id"`
	GameID    int64     `json:"game_id"`
	UserID    int64     `json:"user_id"`
	Role      GameRole  `json:"role" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Game *Game `json:"game,omitzero" model:"belongs_to"`
	User *User `json:"user,omitzero" model:"belongs_to"`
}

func CreateGame() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.CanCreateGames())
	}
}

func ViewGame(game *Game) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if user.IsAdmin() {
			return nil
		}

		member, err := model.Query[GameUser]().
			WhereEq("game_id", game.ID).
			WhereEq("user_id", user.ID).
			Exists(ctx)
		if err != nil {
			return err
		}
		if !member {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

func ManageGame(game *Game) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if user.IsAdmin() {
			return nil
		}

		master, err := isGameMasterOf(ctx, game.ID, user.ID)
		if err != nil {
			return err
		}

		return auth.Allow(master)
	}
}

func ManageGameUsers(game *Game) auth.Ability[User] {
	return ManageGame(game)
}

func isGameMasterOf(ctx context.Context, gameID, userID int64) (bool, error) {
	return model.Query[GameUser]().
		WhereEq("game_id", gameID).
		WhereEq("user_id", userID).
		WhereEq("role", GameRoleMaster).
		Exists(ctx)
}
