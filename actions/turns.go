package actions

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const turnEngineVersion = "0.1.0-noop"

var (
	ErrTurnNotReady       = errors.New("commit the galaxy before locking a turn")
	ErrNoOpenTurn         = errors.New("no open turn exists for this game")
	ErrTurnAlreadyLocked  = errors.New("current turn is already locked for processing")
	ErrNoActiveTurnRun    = errors.New("lock the current turn before running turn stages")
	ErrAllStagesCompleted = errors.New("all turn stages have already been completed")
	ErrStagesIncomplete   = errors.New("complete all turn stages before approving and releasing")
)

type TurnStageView struct {
	Seq         int                 `json:"seq"`
	Key         string              `json:"key"`
	Label       string              `json:"label"`
	Description string              `json:"description"`
	Status      string              `json:"status"`
	Step        *models.TurnRunStep `json:"step"`
}

type TurnSummary struct {
	HasOpenTurn          bool   `json:"has_open_turn"`
	CurrentTurnNo        int    `json:"current_turn_no"`
	LatestReleasedTurnNo *int   `json:"latest_released_turn_no"`
	IsLocked             bool   `json:"is_locked"`
	ActiveRunStatus      string `json:"active_run_status"`
	CompletedStages      int    `json:"completed_stages"`
	TotalStages          int    `json:"total_stages"`
	NextStageLabel       string `json:"next_stage_label"`
	CanLock              bool   `json:"can_lock"`
	CanApproveRelease    bool   `json:"can_approve_release"`
}

type TurnWorkflowState struct {
	CurrentTurn           *models.Turn        `json:"current_turn"`
	ActiveRun             *models.TurnRun     `json:"active_run"`
	Stages                []TurnStageView     `json:"stages"`
	CompletedStages       int                 `json:"completed_stages"`
	TotalStages           int                 `json:"total_stages"`
	NextStage             *TurnStageView      `json:"next_stage"`
	CanLock               bool                `json:"can_lock"`
	CanAdvance            bool                `json:"can_advance"`
	CanApproveRelease     bool                `json:"can_approve_release"`
	CanUnlock             bool                `json:"can_unlock"`
	ReportSpecies         []ReportSpeciesLink `json:"report_species"`
	ReleasedReportSpecies []ReportSpeciesLink `json:"released_report_species"`
	PastTurns             []models.Turn       `json:"past_turns"`
	PastRuns              []models.TurnRun    `json:"past_runs"`
}

func LoadTurnSummary(ctx context.Context, game *models.Game) (TurnSummary, error) {
	summary := TurnSummary{
		TotalStages: len(models.TurnStages),
	}

	latestReleased, err := model.Query[models.Turn]().
		WhereEq("game_id", game.ID).
		WhereNotNull("released_at").
		OrderByDesc("turn_no").
		First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return TurnSummary{}, fmt.Errorf("load latest released turn: %w", err)
	}
	if err == nil {
		turnNo := latestReleased.TurnNo
		summary.LatestReleasedTurnNo = &turnNo
	}

	openTurn, err := findOpenTurn(ctx, game.ID)
	if err != nil {
		if errors.Is(err, ErrNoOpenTurn) {
			return summary, nil
		}
		return TurnSummary{}, err
	}

	summary.HasOpenTurn = true
	summary.CurrentTurnNo = openTurn.TurnNo

	activeRun, err := findActiveTurnRun(ctx, game.ID, openTurn.TurnNo)
	if err != nil {
		if errors.Is(err, ErrNoActiveTurnRun) {
			summary.CanLock = game.IsGalaxyCommitted()
			return summary, nil
		}
		return TurnSummary{}, err
	}

	steps, err := loadTurnRunSteps(ctx, &activeRun)
	if err != nil {
		return TurnSummary{}, err
	}

	summary.IsLocked = true
	summary.ActiveRunStatus = string(activeRun.Status)
	summary.CompletedStages = len(steps)
	if len(steps) < len(models.TurnStages) {
		summary.NextStageLabel = models.TurnStages[len(steps)].Label
	}
	summary.CanApproveRelease = len(steps) == len(models.TurnStages)

	return summary, nil
}

func LoadTurnWorkflowState(ctx context.Context, game *models.Game) (TurnWorkflowState, error) {
	state := TurnWorkflowState{
		TotalStages:           len(models.TurnStages),
		ReportSpecies:         []ReportSpeciesLink{},
		ReleasedReportSpecies: []ReportSpeciesLink{},
		PastTurns:             []models.Turn{},
		PastRuns:              []models.TurnRun{},
	}

	pastTurns, err := model.Query[models.Turn]().
		WhereEq("game_id", game.ID).
		WhereNotNull("released_at").
		OrderByDesc("turn_no").
		Get(ctx)
	if err != nil {
		return TurnWorkflowState{}, fmt.Errorf("load released turns: %w", err)
	}
	state.PastTurns = pastTurns

	openTurn, err := findOpenTurn(ctx, game.ID)
	if err != nil && !errors.Is(err, ErrNoOpenTurn) {
		return TurnWorkflowState{}, err
	}

	var (
		activeRun *models.TurnRun
		steps     []models.TurnRunStep
	)

	if err == nil {
		state.CurrentTurn = &openTurn

		run, runErr := findActiveTurnRun(ctx, game.ID, openTurn.TurnNo)
		if runErr != nil && !errors.Is(runErr, ErrNoActiveTurnRun) {
			return TurnWorkflowState{}, runErr
		}
		if runErr == nil {
			activeRun = &run
			state.ActiveRun = activeRun

			steps, err = loadTurnRunSteps(ctx, activeRun)
			if err != nil {
				return TurnWorkflowState{}, err
			}
		}

		pastRuns, err := model.Query[models.TurnRun]().
			WhereEq("game_id", game.ID).
			WhereEq("turn_no", openTurn.TurnNo).
			WhereNotNull("ended_at").
			OrderByDesc("run_no").
			Get(ctx)
		if err != nil {
			return TurnWorkflowState{}, fmt.Errorf("load previous turn runs: %w", err)
		}
		state.PastRuns = pastRuns
	}

	stepsBySeq := make(map[int]models.TurnRunStep, len(steps))
	for _, step := range steps {
		stepsBySeq[step.Seq] = step
	}

	stages := make([]TurnStageView, len(models.TurnStages))
	nextIndex := len(steps)
	for i, stage := range models.TurnStages {
		seq := i + 1
		view := TurnStageView{
			Seq:         seq,
			Key:         stage.Key,
			Label:       stage.Label,
			Description: stage.Description,
			Status:      "pending",
		}
		if step, ok := stepsBySeq[seq]; ok {
			stepCopy := step
			view.Status = "completed"
			view.Step = &stepCopy
		} else if activeRun != nil && i == nextIndex {
			view.Status = "next"
		}
		stages[i] = view
	}

	state.Stages = stages
	state.CompletedStages = len(steps)
	if activeRun != nil && nextIndex < len(stages) {
		next := stages[nextIndex]
		state.NextStage = &next
	}

	state.CanLock = game.IsGalaxyCommitted() && state.CurrentTurn != nil && activeRun == nil
	state.CanAdvance = activeRun != nil && nextIndex < len(stages)
	state.CanApproveRelease = activeRun != nil && nextIndex == len(stages)
	state.CanUnlock = activeRun != nil

	if state.CurrentTurn != nil && state.CanApproveRelease {
		if err := ensureTurnWorldSnapshot(ctx, game.ID, state.CurrentTurn.TurnNo); err != nil {
			return TurnWorkflowState{}, err
		}
		links, err := ListReportableSpecies(ctx, game.ID, state.CurrentTurn.TurnNo)
		if err != nil {
			return TurnWorkflowState{}, err
		}
		state.ReportSpecies = links
	}

	if len(state.PastTurns) > 0 {
		links, err := ListReportableSpecies(ctx, game.ID, state.PastTurns[0].TurnNo)
		if err != nil {
			return TurnWorkflowState{}, err
		}
		state.ReleasedReportSpecies = links
	}

	return state, nil
}

func LockCurrentTurn(ctx context.Context, game *models.Game, actorID int64) (models.TurnRun, error) {
	if !game.IsGalaxyCommitted() {
		return models.TurnRun{}, ErrTurnNotReady
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.TurnRun, error) {
		openTurn, err := findOpenTurn(ctx, game.ID)
		if err != nil {
			return models.TurnRun{}, err
		}

		_, err = findActiveTurnRun(ctx, game.ID, openTurn.TurnNo)
		if err == nil {
			return models.TurnRun{}, ErrTurnAlreadyLocked
		}
		if !errors.Is(err, ErrNoActiveTurnRun) {
			return models.TurnRun{}, err
		}

		nextRunNo := 1
		latestRun, err := model.Query[models.TurnRun]().
			WhereEq("game_id", game.ID).
			WhereEq("turn_no", openTurn.TurnNo).
			OrderByDesc("run_no").
			First(ctx)
		if err != nil && !db.IsNotFound(err) {
			return models.TurnRun{}, fmt.Errorf("load latest turn run: %w", err)
		}
		if err == nil {
			nextRunNo = latestRun.RunNo + 1
		}

		seed := RandomGalaxySeed()
		if game.Seed != nil && *game.Seed != "" {
			seed = *game.Seed
		}

		now := date.Now(ctx)
		run := models.TurnRun{
			GameID:        game.ID,
			TurnNo:        openTurn.TurnNo,
			RunNo:         nextRunNo,
			StartedBy:     &actorID,
			Seed:          seed,
			EngineVersion: turnEngineVersion,
			Status:        models.TurnRunRunning,
			IsActive:      true,
			StartedAt:     now,
		}
		if err := model.Create(ctx, &run); err != nil {
			return models.TurnRun{}, fmt.Errorf("create turn run: %w", err)
		}

		return run, nil
	})
}

func UnlockCurrentTurn(ctx context.Context, game *models.Game) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		openTurn, err := findOpenTurn(ctx, game.ID)
		if err != nil {
			return err
		}

		run, err := findActiveTurnRun(ctx, game.ID, openTurn.TurnNo)
		if err != nil {
			return err
		}

		now := date.Now(ctx)
		run.IsActive = false
		run.Status = models.TurnRunCancelled
		run.EndedAt = &now

		if err := model.Save(ctx, &run); err != nil {
			return fmt.Errorf("unlock turn run: %w", err)
		}

		return nil
	})
}

func AdvanceTurnStage(ctx context.Context, game *models.Game) (models.TurnRunStep, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.TurnRunStep, error) {
		openTurn, err := findOpenTurn(ctx, game.ID)
		if err != nil {
			return models.TurnRunStep{}, err
		}

		run, err := findActiveTurnRun(ctx, game.ID, openTurn.TurnNo)
		if err != nil {
			return models.TurnRunStep{}, err
		}

		steps, err := loadTurnRunSteps(ctx, &run)
		if err != nil {
			return models.TurnRunStep{}, err
		}

		nextIndex := len(steps)
		if nextIndex >= len(models.TurnStages) {
			return models.TurnRunStep{}, ErrAllStagesCompleted
		}

		stage := models.TurnStages[nextIndex]
		output := noOpStageOutput(stage, run.TurnNo)
		if stage.Key == "housekeeping" {
			if err := ensureTurnWorldSnapshot(ctx, game.ID, run.TurnNo); err != nil {
				return models.TurnRunStep{}, err
			}
			links, err := ListReportableSpecies(ctx, game.ID, run.TurnNo)
			if err != nil {
				return models.TurnRunStep{}, err
			}
			output = fmt.Sprintf("Housekeeping complete: turn reports ready for %d assigned species on Turn %d. Ready for GM review and approval.", len(links), run.TurnNo)
		}

		now := date.Now(ctx)
		step := models.TurnRunStep{
			GameID:    run.GameID,
			TurnNo:    run.TurnNo,
			RunNo:     run.RunNo,
			Seq:       nextIndex + 1,
			Name:      stage.Key,
			Output:    output,
			StartedAt: now,
			EndedAt:   &now,
		}
		if err := model.Create(ctx, &step); err != nil {
			return models.TurnRunStep{}, fmt.Errorf("record turn stage %s: %w", stage.Key, err)
		}

		if nextIndex+1 == len(models.TurnStages) {
			run.Status = models.TurnRunReady
			if err := model.Save(ctx, &run); err != nil {
				return models.TurnRunStep{}, fmt.Errorf("mark turn run ready: %w", err)
			}
		}

		return step, nil
	})
}

func ApproveAndReleaseTurn(ctx context.Context, game *models.Game) (models.Turn, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Turn, error) {
		openTurn, err := findOpenTurn(ctx, game.ID)
		if err != nil {
			return models.Turn{}, err
		}

		run, err := findActiveTurnRun(ctx, game.ID, openTurn.TurnNo)
		if err != nil {
			return models.Turn{}, err
		}

		steps, err := loadTurnRunSteps(ctx, &run)
		if err != nil {
			return models.Turn{}, err
		}
		if len(steps) < len(models.TurnStages) {
			return models.Turn{}, ErrStagesIncomplete
		}

		now := date.Now(ctx)
		run.Status = models.TurnRunCompleted
		run.EndedAt = &now
		if err := model.Save(ctx, &run); err != nil {
			return models.Turn{}, fmt.Errorf("complete turn run: %w", err)
		}

		openTurn.ReleasedAt = &now
		if err := model.Save(ctx, &openTurn); err != nil {
			return models.Turn{}, fmt.Errorf("release turn %d: %w", openTurn.TurnNo, err)
		}

		nextTurn := models.Turn{
			GameID: game.ID,
			TurnNo: openTurn.TurnNo + 1,
		}
		if err := model.Create(ctx, &nextTurn); err != nil {
			return models.Turn{}, fmt.Errorf("create turn %d: %w", nextTurn.TurnNo, err)
		}

		if err := copyTurnWorldSnapshot(ctx, game.ID, openTurn.TurnNo, nextTurn.TurnNo); err != nil {
			return models.Turn{}, err
		}

		if openTurn.TurnNo == 0 && !game.IsLaunched() {
			game.LaunchedAt = &now
			if err := model.Save(ctx, game); err != nil {
				return models.Turn{}, fmt.Errorf("launch game: %w", err)
			}
		}

		return nextTurn, nil
	})
}

func findOpenTurn(ctx context.Context, gameID int64) (models.Turn, error) {
	turn, err := model.Query[models.Turn]().
		WhereEq("game_id", gameID).
		WhereNull("released_at").
		OrderByDesc("turn_no").
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return models.Turn{}, ErrNoOpenTurn
		}
		return models.Turn{}, fmt.Errorf("load open turn: %w", err)
	}

	return turn, nil
}

func findActiveTurnRun(ctx context.Context, gameID int64, turnNo int) (models.TurnRun, error) {
	run, err := model.Query[models.TurnRun]().
		WhereEq("game_id", gameID).
		WhereEq("turn_no", turnNo).
		WhereEq("is_active", true).
		WhereNull("ended_at").
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return models.TurnRun{}, ErrNoActiveTurnRun
		}
		return models.TurnRun{}, fmt.Errorf("load active turn run: %w", err)
	}

	return run, nil
}

func loadTurnRunSteps(ctx context.Context, run *models.TurnRun) ([]models.TurnRunStep, error) {
	steps, err := model.Query[models.TurnRunStep]().
		WhereEq("game_id", run.GameID).
		WhereEq("turn_no", run.TurnNo).
		WhereEq("run_no", run.RunNo).
		OrderBy("seq").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load turn run steps: %w", err)
	}

	return steps, nil
}

func noOpStageOutput(stage models.TurnStage, turnNo int) string {
	if stage.Key == "housekeeping" {
		return fmt.Sprintf("No-op: Turn %d reports placeholder generated. Ready for GM review and approval.", turnNo)
	}

	return fmt.Sprintf("No-op: %s stage completed for Turn %d.", stage.Label, turnNo)
}

func ensureTurnWorldSnapshot(ctx context.Context, gameID int64, turnNo int) error {
	if turnNo <= 0 {
		return nil
	}

	exists, err := db.Table("world_species").
		WhereEq("game_id", gameID).
		WhereEq("turn_no", turnNo).
		Exists(ctx)
	if err != nil {
		return fmt.Errorf("check world snapshot for turn %d: %w", turnNo, err)
	}
	if exists {
		return nil
	}

	prevExists, err := db.Table("world_species").
		WhereEq("game_id", gameID).
		WhereEq("turn_no", turnNo-1).
		Exists(ctx)
	if err != nil {
		return fmt.Errorf("check world snapshot for turn %d: %w", turnNo-1, err)
	}
	if !prevExists {
		return nil
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		return copyTurnWorldSnapshot(ctx, gameID, turnNo-1, turnNo)
	})
}

func copyTurnWorldSnapshot(ctx context.Context, gameID int64, fromTurn, toTurn int) error {
	statements := []struct {
		name  string
		query string
		args  []any
	}{
		{
			name: "world_galaxies",
			query: `INSERT INTO world_galaxies (game_id, turn_no, turn_number, num_species, d_num_species, radius)
				SELECT game_id, ?, ?, num_species, d_num_species, radius
				FROM world_galaxies WHERE game_id = ? AND turn_no = ?`,
			args: []any{toTurn, toTurn, gameID, fromTurn},
		},
		{
			name: "world_planets",
			query: `INSERT INTO world_planets (
				game_id, x, y, z, orbit, turn_no,
				temperature_class, pressure_class, special, diameter, gravity,
				mining_difficulty, md_increase, econ_efficiency, message
			)
			SELECT
				game_id, x, y, z, orbit, ?,
				temperature_class, pressure_class, special, diameter, gravity,
				mining_difficulty, md_increase, econ_efficiency, message
			FROM world_planets WHERE game_id = ? AND turn_no = ?`,
			args: []any{toTurn, gameID, fromTurn},
		},
		{
			name: "world_planet_gases",
			query: `INSERT INTO world_planet_gases (game_id, x, y, z, orbit, slot, turn_no, gas, percent)
				SELECT game_id, x, y, z, orbit, slot, ?, gas, percent
				FROM world_planet_gases WHERE game_id = ? AND turn_no = ?`,
			args: []any{toTurn, gameID, fromTurn},
		},
		{
			name: "world_species",
			query: `INSERT INTO world_species (
				game_id, species_id, turn_no, name, govt_name, govt_type,
				x, y, z, pn, required_gas, required_gas_min, required_gas_max,
				auto_orders, hp_original_base, econ_units, fleet_cost, fleet_percent_cost,
				num_namplas, num_ships
			)
			SELECT
				game_id, species_id, ?, name, govt_name, govt_type,
				x, y, z, pn, required_gas, required_gas_min, required_gas_max,
				auto_orders, hp_original_base, econ_units, fleet_cost, fleet_percent_cost,
				num_namplas, num_ships
			FROM world_species WHERE game_id = ? AND turn_no = ?`,
			args: []any{toTurn, gameID, fromTurn},
		},
		{
			name: "world_species_neutral_gases",
			query: `INSERT INTO world_species_neutral_gases (game_id, species_id, slot, turn_no, gas)
				SELECT game_id, species_id, slot, ?, gas
				FROM world_species_neutral_gases WHERE game_id = ? AND turn_no = ?`,
			args: []any{toTurn, gameID, fromTurn},
		},
		{
			name: "world_species_poison_gases",
			query: `INSERT INTO world_species_poison_gases (game_id, species_id, slot, turn_no, gas)
				SELECT game_id, species_id, slot, ?, gas
				FROM world_species_poison_gases WHERE game_id = ? AND turn_no = ?`,
			args: []any{toTurn, gameID, fromTurn},
		},
		{
			name: "world_species_techs",
			query: `INSERT INTO world_species_techs (game_id, species_id, tech, turn_no, level, init_level, knowledge, eps)
				SELECT game_id, species_id, tech, ?, level, level, knowledge, eps
				FROM world_species_techs WHERE game_id = ? AND turn_no = ?`,
			args: []any{toTurn, gameID, fromTurn},
		},
		{
			name: "world_species_allies",
			query: `INSERT INTO world_species_allies (game_id, species_id, ally_id, turn_no, is_active)
				SELECT game_id, species_id, ally_id, ?, is_active
				FROM world_species_allies WHERE game_id = ? AND turn_no = ?`,
			args: []any{toTurn, gameID, fromTurn},
		},
		{
			name: "world_species_enemies",
			query: `INSERT INTO world_species_enemies (game_id, species_id, enemy_id, turn_no, is_active)
				SELECT game_id, species_id, enemy_id, ?, is_active
				FROM world_species_enemies WHERE game_id = ? AND turn_no = ?`,
			args: []any{toTurn, gameID, fromTurn},
		},
		{
			name: "world_namplas",
			query: `INSERT INTO world_namplas (
				game_id, species_id, idx, turn_no, name, x, y, z, pn,
				status, hiding, hidden, siege_eff, shipyards,
				ius_needed, aus_needed, auto_ius, auto_aus, ius_to_install, aus_to_install,
				mi_base, ma_base, pop_units, use_on_ambush, message, special
			)
			SELECT
				game_id, species_id, idx, ?, name, x, y, z, pn,
				status, hiding, hidden, siege_eff, shipyards,
				ius_needed, aus_needed, auto_ius, auto_aus, ius_to_install, aus_to_install,
				mi_base, ma_base, pop_units, use_on_ambush, message, special
			FROM world_namplas WHERE game_id = ? AND turn_no = ?`,
			args: []any{toTurn, gameID, fromTurn},
		},
		{
			name: "world_nampla_items",
			query: `INSERT INTO world_nampla_items (game_id, species_id, idx, item, turn_no, quantity)
				SELECT game_id, species_id, idx, item, ?, quantity
				FROM world_nampla_items WHERE game_id = ? AND turn_no = ?`,
			args: []any{toTurn, gameID, fromTurn},
		},
		{
			name: "world_ships",
			query: `INSERT INTO world_ships (
				game_id, species_id, idx, turn_no, name, x, y, z, pn,
				status, ship_type, dest_x, dest_y, dest_z, just_jumped, arrived_via_wormhole,
				class, tonnage, age, remaining_cost, loading_point, unloading_point, special
			)
			SELECT
				game_id, species_id, idx, ?, name, x, y, z, pn,
				status, ship_type, dest_x, dest_y, dest_z, just_jumped, arrived_via_wormhole,
				class, tonnage, age, remaining_cost, loading_point, unloading_point, special
			FROM world_ships WHERE game_id = ? AND turn_no = ?`,
			args: []any{toTurn, gameID, fromTurn},
		},
		{
			name: "world_ship_items",
			query: `INSERT INTO world_ship_items (game_id, species_id, idx, item, turn_no, quantity)
				SELECT game_id, species_id, idx, item, ?, quantity
				FROM world_ship_items WHERE game_id = ? AND turn_no = ?`,
			args: []any{toTurn, gameID, fromTurn},
		},
	}

	for _, stmt := range statements {
		if _, err := db.Exec(ctx, stmt.query, stmt.args...); err != nil {
			return fmt.Errorf("copy %s from turn %d to %d: %w", stmt.name, fromTurn, toTurn, err)
		}
	}

	return nil
}
