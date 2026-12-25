package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type TurnRunStatus string

const (
	TurnRunRunning   TurnRunStatus = "running"
	TurnRunReady     TurnRunStatus = "ready"
	TurnRunCompleted TurnRunStatus = "completed"
	TurnRunCancelled TurnRunStatus = "cancelled"
)

type TurnStage struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Description string `json:"description"`
}

var TurnStages = []TurnStage{
	{
		Key:         "corrections",
		Label:       "GM Corrections",
		Description: "Apply active GM corrections to species before the turn runs.",
	},
	{
		Key:         "default_orders",
		Label:       "Default Orders",
		Description: "Generate default orders for species that did not submit orders.",
	},
	{
		Key:         "locations",
		Label:       "Locations",
		Description: "Recompute economic efficiency and rebuild the locations index.",
	},
	{
		Key:         "combat",
		Label:       "Combat",
		Description: "Resolve space and planetary combat.",
	},
	{
		Key:         "pre_departure",
		Label:       "Pre-Departure",
		Description: "Execute pre-departure orders and fleet preparations.",
	},
	{
		Key:         "jumps",
		Label:       "Jumps",
		Description: "Move fleets between star systems.",
	},
	{
		Key:         "production",
		Label:       "Production",
		Description: "Run planetary production, mining, and construction.",
	},
	{
		Key:         "post_arrival",
		Label:       "Post-Arrival",
		Description: "Execute post-arrival orders, landings, and transfers.",
	},
	{
		Key:         "strike_locations",
		Label:       "Strike Locations",
		Description: "Recompute economic efficiency and rebuild the locations index after jumps.",
	},
	{
		Key:         "strikes",
		Label:       "Strikes",
		Description: "Resolve planetary strikes and bombardments.",
	},
	{
		Key:         "housekeeping",
		Label:       "Housekeeping",
		Description: "Run the end-of-turn finish phase.",
	},
	{
		Key:         "reports",
		Label:       "Generate Turn Reports",
		Description: "Render and store each species' turn report for GM review.",
	},
}

type TurnRun struct {
	model.Model

	ID             int64         `json:"id"`
	GameID         int64         `json:"game_id"`
	TurnNo         int           `json:"turn_no"`
	RunNo          int           `json:"run_no"`
	StartedBy      *int64        `json:"started_by"`
	Seed           string        `json:"seed"`
	EngineVersion  string        `json:"engine_version"`
	StopAfterStage *string       `json:"stop_after_stage"`
	Status         TurnRunStatus `json:"status" db:",default"`
	IsActive       bool          `json:"is_active" db:",default"`
	StartedAt      time.Time     `json:"started_at"`
	EndedAt        *time.Time    `json:"ended_at"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}

type TurnRunStep struct {
	model.Model

	ID        int64      `json:"id"`
	GameID    int64      `json:"game_id"`
	TurnNo    int        `json:"turn_no"`
	RunNo     int        `json:"run_no"`
	Seq       int        `json:"seq"`
	Name      string     `json:"name"`
	Output    string     `json:"output"`
	Error     *string    `json:"error"`
	StartedAt time.Time  `json:"started_at"`
	EndedAt   *time.Time `json:"ended_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type TurnRunOrder struct {
	model.Model

	ID              int64     `json:"id"`
	GameID          int64     `json:"game_id"`
	TurnNo          int       `json:"turn_no"`
	RunNo           int       `json:"run_no"`
	SpeciesID       int64     `json:"species_id"`
	OrderRevisionID *int64    `json:"order_revision_id"`
	DefaultBody     *string   `json:"default_body"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type TurnCorrection struct {
	model.Model

	ID        int64     `json:"id"`
	GameID    int64     `json:"game_id"`
	TurnNo    int       `json:"turn_no"`
	SpeciesID int64     `json:"species_id"`
	CreatedBy *int64    `json:"created_by"`
	Field     string    `json:"field"`
	Value     string    `json:"value"`
	IsActive  bool      `json:"is_active" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func IsTurnZeroLocked(ctx context.Context, gameID int64) (bool, error) {
	return model.Query[TurnRun]().
		WhereEq("game_id", gameID).
		WhereEq("turn_no", 0).
		WhereEq("is_active", true).
		WhereNull("ended_at").
		Exists(ctx)
}

func IsCurrentTurnLocked(ctx context.Context, gameID int64) (bool, error) {
	return model.Query[TurnRun]().
		WhereEq("game_id", gameID).
		WhereEq("is_active", true).
		WhereNull("ended_at").
		Exists(ctx)
}

func ViewTurnReport(game *Game, turn *Turn, species *Species) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if turn.GameID != game.ID || species.GameID != game.ID {
			return auth.DenyAsNotFound()
		}
		if user.IsAdmin() {
			return nil
		}

		master, err := isGameMasterOf(ctx, game.ID, user.ID)
		if err != nil {
			return err
		}
		if master {
			return nil
		}

		if species.UserID == nil || *species.UserID != user.ID {
			return auth.DenyAsNotFound()
		}
		if turn.ReleasedAt == nil {
			return auth.Deny("Turn report is not available until the turn is released.")
		}

		return nil
	}
}
