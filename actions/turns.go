package actions

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/engine"
	enginemodel "app/engine/model"
	"app/models"
)

const turnEngineVersion = "0.1.0-fh"

const defaultOrdersNote = "\nNo orders were submitted for this turn; default orders were generated.\n"

var (
	ErrTurnNotReady       = errors.New("commit the galaxy before locking a turn")
	ErrNoOpenTurn         = errors.New("no open turn exists for this game")
	ErrTurnAlreadyLocked  = errors.New("current turn is already locked for processing")
	ErrNoActiveTurnRun    = errors.New("lock the current turn before running turn stages")
	ErrAllStagesCompleted = errors.New("all turn stages have already been completed")
	ErrStagesIncomplete   = errors.New("complete all turn stages before approving and releasing")
	ErrInvalidTurnSeed    = errors.New("turn seed must be a positive 64-bit unsigned integer")
)

func ParseTurnSeed(raw string) (uint64, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, fmt.Errorf("%w: empty seed", ErrInvalidTurnSeed)
	}
	v, err := strconv.ParseUint(s, 10, 64)
	if err != nil || v == 0 {
		return 0, fmt.Errorf("%w: %q", ErrInvalidTurnSeed, raw)
	}
	return v, nil
}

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
	CurrentTurn           *models.Turn            `json:"current_turn"`
	ActiveRun             *models.TurnRun         `json:"active_run"`
	Stages                []TurnStageView         `json:"stages"`
	CompletedStages       int                     `json:"completed_stages"`
	TotalStages           int                     `json:"total_stages"`
	NextStage             *TurnStageView          `json:"next_stage"`
	CanLock               bool                    `json:"can_lock"`
	CanAdvance            bool                    `json:"can_advance"`
	CanApproveRelease     bool                    `json:"can_approve_release"`
	CanUnlock             bool                    `json:"can_unlock"`
	ReportSpecies         []ReportSpeciesLink     `json:"report_species"`
	ReleasedReportSpecies []ReportSpeciesLink     `json:"released_report_species"`
	OrderSubmissions      []OrderSubmissionStatus `json:"order_submissions"`
	PastTurns             []models.Turn           `json:"past_turns"`
	PastRuns              []models.TurnRun        `json:"past_runs"`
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
		OrderSubmissions:      []OrderSubmissionStatus{},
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
		links, err := ListReportableSpecies(ctx, game.ID, state.CurrentTurn.TurnNo)
		if err != nil {
			return TurnWorkflowState{}, err
		}
		state.ReportSpecies = links
	}

	if state.CurrentTurn != nil && state.CurrentTurn.TurnNo > 0 {
		submissions, err := LoadOrderSubmissions(ctx, game.ID, state.CurrentTurn.TurnNo)
		if err != nil {
			return TurnWorkflowState{}, err
		}
		state.OrderSubmissions = submissions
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

		seed := ""
		if openTurn.Seed != nil && strings.TrimSpace(*openTurn.Seed) != "" {
			seed = strings.TrimSpace(*openTurn.Seed)
		} else {
			seed = RandomGalaxySeed()
			openTurn.Seed = &seed
			if err := model.Save(ctx, &openTurn); err != nil {
				return models.TurnRun{}, fmt.Errorf("save turn seed: %w", err)
			}
		}
		if _, err := ParseTurnSeed(seed); err != nil {
			return models.TurnRun{}, err
		}

		if openTurn.TurnNo > 0 {
			if err := DiscardTurn(ctx, game.ID, openTurn.TurnNo); err != nil {
				return models.TurnRun{}, fmt.Errorf("discard prior candidate rows: %w", err)
			}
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

		if openTurn.TurnNo > 0 {
			if err := recordTurnRunOrders(ctx, &run); err != nil {
				return models.TurnRun{}, err
			}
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

		if openTurn.TurnNo > 0 {
			if err := DiscardTurn(ctx, game.ID, openTurn.TurnNo); err != nil {
				return fmt.Errorf("discard cancelled candidate rows: %w", err)
			}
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

		seed, err := ParseTurnSeed(run.Seed)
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
		startedAt := date.Now(ctx)

		var output string
		if run.TurnNo == 0 {
			output, err = runTurnZeroStage(ctx, game, &run, stage)
		} else {
			output, err = runEngineTurnStage(ctx, game, &run, stage, seed)
		}
		if err != nil {
			return models.TurnRunStep{}, err
		}

		endedAt := date.Now(ctx)
		step := models.TurnRunStep{
			GameID:    run.GameID,
			TurnNo:    run.TurnNo,
			RunNo:     run.RunNo,
			Seq:       nextIndex + 1,
			Name:      stage.Key,
			Output:    output,
			StartedAt: startedAt,
			EndedAt:   &endedAt,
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

// RunRemainingTurnStages advances through every stage left in the active run.
// Each stage commits on its own, so a failure keeps the stages before it.
func RunRemainingTurnStages(ctx context.Context, game *models.Game) ([]models.TurnRunStep, error) {
	var steps []models.TurnRunStep
	for {
		step, err := AdvanceTurnStage(ctx, game)
		if errors.Is(err, ErrAllStagesCompleted) && len(steps) > 0 {
			return steps, nil
		}
		if err != nil {
			return steps, err
		}
		steps = append(steps, step)
	}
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

func recordTurnRunOrders(ctx context.Context, run *models.TurnRun) error {
	store := NewWorldStore(run.GameID, run.TurnNo)
	gameIDStr := strconv.FormatInt(run.GameID, 10)
	w, err := store.LoadWorld(ctx, gameIDStr)
	if err != nil {
		return fmt.Errorf("load world for turn run orders: %w", err)
	}

	spIndex, err := loadSpeciesIndex(ctx, run.GameID)
	if err != nil {
		return err
	}

	// Species without a submitted revision get default orders from the
	// default_orders stage, after GM corrections have been applied.
	for _, sp := range w.Species {
		speciesID, ok := spIndex.idByNo[sp.ID]
		if !ok {
			continue
		}

		latestRev, err := model.Query[models.OrderRevision]().
			WhereEq("game_id", run.GameID).
			WhereEq("turn_no", run.TurnNo).
			WhereEq("species_id", speciesID).
			WhereNotNull("submitted_at").
			OrderByDesc("revision_no").
			First(ctx)
		if err != nil && !db.IsNotFound(err) {
			return fmt.Errorf("load latest order revision for species %d: %w", sp.ID, err)
		}

		runOrder := models.TurnRunOrder{
			GameID:    run.GameID,
			TurnNo:    run.TurnNo,
			RunNo:     run.RunNo,
			SpeciesID: speciesID,
		}
		if err == nil && latestRev.WithdrawnAt == nil {
			revID := latestRev.ID
			runOrder.OrderRevisionID = &revID
		}

		if err := model.Create(ctx, &runOrder); err != nil {
			return fmt.Errorf("record turn run orders for species %d: %w", sp.ID, err)
		}
	}

	return nil
}

func applyTurnCorrectionsInMemory(
	ctx context.Context,
	gameID int64,
	turnNo int,
	spIndex speciesIndex,
	w *enginemodel.World,
) ([]string, error) {
	corrections, err := model.Query[models.TurnCorrection]().
		WhereEq("game_id", gameID).
		WhereEq("turn_no", turnNo).
		WhereEq("is_active", true).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load active turn corrections: %w", err)
	}

	var applied []string
	for _, corr := range corrections {
		spNo, ok := spIndex.noByID[corr.SpeciesID]
		if !ok {
			return nil, fmt.Errorf("turn correction %d references species %d without species_no", corr.ID, corr.SpeciesID)
		}
		changes, err := engine.UpdateSpecies(w, []string{strconv.Itoa(spNo), corr.Field, corr.Value})
		if err != nil {
			return nil, fmt.Errorf("apply turn correction %d for species %d (%s=%s): %w", corr.ID, spNo, corr.Field, corr.Value, err)
		}
		spName := ""
		if sp := w.SpeciesByNumber(spNo); sp != nil {
			spName = sp.Name
		}
		for _, ch := range changes {
			applied = append(applied, fmt.Sprintf("SP #%d (%s): %s", spNo, spName, ch))
		}
	}

	return applied, nil
}

func runTurnZeroStage(ctx context.Context, game *models.Game, run *models.TurnRun, stage models.TurnStage) (string, error) {
	if stage.Key != "reports" {
		return fmt.Sprintf("Setup Turn 0: %s stage skipped before launch.", stage.Label), nil
	}

	store := NewWorldStore(game.ID, 0)
	w, err := store.LoadWorld(ctx, strconv.FormatInt(game.ID, 10))
	if err != nil {
		return "", fmt.Errorf("load turn 0 world for reports: %w", err)
	}

	spIndex, err := loadSpeciesIndex(ctx, game.ID)
	if err != nil {
		return "", err
	}

	var assigned []*enginemodel.Species
	for _, sp := range w.Species {
		if sp.PN == 0 {
			continue
		}
		if len(sp.Log) == 0 {
			sp.Logf("\nScan of home star system for SP %s:\n\n", sp.Name)
			sp.Log = append(sp.Log, engine.ScanReport(w, sp, sp.X, sp.Y, sp.Z)...)
		}
		assigned = append(assigned, sp)
	}

	if err := storeWorldReports(ctx, game.ID, 0, spIndex, w, assigned); err != nil {
		return "", err
	}

	return fmt.Sprintf("Initial Turn 0 reports generated for %d assigned species. Ready for GM review and approval.", len(assigned)), nil
}

func runEngineTurnStage(ctx context.Context, game *models.Game, run *models.TurnRun, stage models.TurnStage, seed uint64) (string, error) {
	store := NewWorldStore(game.ID, run.TurnNo)
	gameIDStr := strconv.FormatInt(game.ID, 10)
	eng := engine.New(store, gameIDStr).WithSeed(seed)

	switch stage.Key {
	case "corrections":
		w, err := eng.LoadWorld(ctx)
		if err != nil {
			return "", fmt.Errorf("load world before corrections: %w", err)
		}
		spIndex, err := loadSpeciesIndex(ctx, game.ID)
		if err != nil {
			return "", err
		}

		applied, err := applyTurnCorrectionsInMemory(ctx, game.ID, run.TurnNo, spIndex, w)
		if err != nil {
			return "", err
		}
		if len(applied) == 0 {
			return "No active GM corrections to apply.", nil
		}

		if err := eng.IngestWorld(ctx, w); err != nil {
			return "", fmt.Errorf("persist corrections: %w", err)
		}
		lines := []string{"Corrections applied:"}
		for _, line := range applied {
			lines = append(lines, "  "+line)
		}
		return strings.Join(lines, "\n"), nil

	case "default_orders":
		w, err := eng.LoadWorld(ctx)
		if err != nil {
			return "", fmt.Errorf("load world before default orders: %w", err)
		}
		spIndex, err := loadSpeciesIndex(ctx, game.ID)
		if err != nil {
			return "", err
		}

		count, err := generateDefaultOrders(ctx, run, spIndex, w)
		if err != nil {
			return "", err
		}
		if count == 0 {
			return "All species submitted orders; no default orders needed.", nil
		}

		if err := eng.IngestWorld(ctx, w); err != nil {
			return "", fmt.Errorf("persist default order notes: %w", err)
		}
		return fmt.Sprintf("Default orders generated for %d species.", count), nil

	case "locations":
		if err := eng.RunPhase(ctx, engine.PhaseLocations, nil); err != nil {
			return "", err
		}
		after, err := eng.LoadWorld(ctx)
		if err != nil {
			return "", fmt.Errorf("load world after locations: %w", err)
		}
		return fmt.Sprintf("Locations phase completed: %d systems updated, %d active locations.", len(after.Systems), len(after.Locations)), nil

	case "strike_locations":
		if err := eng.RunPhase(ctx, engine.PhaseStrikeLocs, nil); err != nil {
			return "", err
		}
		after, err := eng.LoadWorld(ctx)
		if err != nil {
			return "", fmt.Errorf("load world after strike-locations: %w", err)
		}
		return fmt.Sprintf("Strike Locations phase completed: %d active locations.", len(after.Locations)), nil

	case "combat", "pre_departure", "jumps", "production", "post_arrival", "strikes":
		orders, formatted, err := LoadTurnRunOrders(ctx, run)
		if err != nil {
			return "", err
		}

		before, err := eng.LoadWorld(ctx)
		if err != nil {
			return "", fmt.Errorf("load world before %s: %w", stage.Key, err)
		}
		beforeLogLens := make(map[int]int, len(before.Species))
		for _, sp := range before.Species {
			beforeLogLens[sp.ID] = len(sp.Log)
		}

		phaseName := enginePhaseForStage(stage.Key)
		if err := eng.RunPhase(ctx, phaseName, orders); err != nil {
			return "", err
		}

		after, err := eng.LoadWorld(ctx)
		if err != nil {
			return "", fmt.Errorf("load world after %s: %w", stage.Key, err)
		}

		rejectedCount := 0
		for _, sp := range after.Species {
			start := beforeLogLens[sp.ID]
			if start > len(sp.Log) {
				start = 0
			}
			delta := string(sp.Log[start:])
			if f, ok := formatted[sp.ID]; ok {
				rejectedCount += len(ParsePhaseRejectedOrders(stage.Key, delta, f))
			} else {
				rejectedCount += strings.Count(delta, "!!! Order ignored:")
			}
		}

		if rejectedCount > 0 {
			return fmt.Sprintf("%s phase completed for %d species (%d rejected orders).", stage.Label, len(after.Species), rejectedCount), nil
		}
		return fmt.Sprintf("%s phase completed for %d species.", stage.Label, len(after.Species)), nil

	case "housekeeping":
		if err := eng.RunPhase(ctx, engine.PhaseFinish, nil); err != nil {
			return "", err
		}

		after, err := eng.LoadWorld(ctx)
		if err != nil {
			return "", fmt.Errorf("load world after finish: %w", err)
		}
		totalEUs := 0
		for _, sp := range after.Species {
			totalEUs += sp.EconUnits
		}
		return fmt.Sprintf("Housekeeping complete: finish phase ran for %d species on Turn %d (total treasury: %d EUs).", len(after.Species), run.TurnNo, totalEUs), nil

	case "reports":
		w, err := eng.LoadWorld(ctx)
		if err != nil {
			return "", fmt.Errorf("load world for turn reports: %w", err)
		}
		spIndex, err := loadSpeciesIndex(ctx, game.ID)
		if err != nil {
			return "", err
		}
		if err := storeWorldReports(ctx, game.ID, run.TurnNo, spIndex, w, w.Species); err != nil {
			return "", err
		}
		return fmt.Sprintf("Turn reports stored for %d species on Turn %d. Ready for GM review and approval.", len(w.Species), run.TurnNo), nil

	default:
		return "", fmt.Errorf("unknown turn stage %q", stage.Key)
	}
}

func generateDefaultOrders(ctx context.Context, run *models.TurnRun, spIndex speciesIndex, w *enginemodel.World) (int, error) {
	runOrders, err := model.Query[models.TurnRunOrder]().
		WhereEq("game_id", run.GameID).
		WhereEq("turn_no", run.TurnNo).
		WhereEq("run_no", run.RunNo).
		WhereNull("order_revision_id").
		OrderBy("species_id").
		Get(ctx)
	if err != nil {
		return 0, fmt.Errorf("load default turn run orders: %w", err)
	}

	count := 0
	for _, row := range runOrders {
		spNo, ok := spIndex.noByID[row.SpeciesID]
		if !ok {
			continue
		}
		sp := w.SpeciesByNumber(spNo)
		if sp == nil {
			continue
		}

		body := string(engine.DefaultOrders(w, sp))
		row.DefaultBody = &body
		if err := model.Save(ctx, &row); err != nil {
			return 0, fmt.Errorf("save default orders for species %d: %w", spNo, err)
		}
		sp.Log = append(sp.Log, defaultOrdersNote...)
		count++
	}
	return count, nil
}

func storeWorldReports(
	ctx context.Context,
	gameID int64,
	turnNo int,
	spIndex speciesIndex,
	w *enginemodel.World,
	speciesList []*enginemodel.Species,
) error {
	if _, err := db.Table("world_reports").
		WhereEq("game_id", gameID).
		WhereEq("turn_no", turnNo).
		Delete(ctx); err != nil {
		return fmt.Errorf("clear world reports for turn %d: %w", turnNo, err)
	}

	rows := make([]db.Values, 0, len(speciesList))
	opts := engine.ReportOptions{TestMode: true}
	for _, sp := range speciesList {
		speciesID, ok := spIndex.idByNo[sp.ID]
		if !ok {
			continue
		}
		body := string(engine.RenderReport(w, sp, opts))
		rows = append(rows, db.Values{
			"game_id":    gameID,
			"turn_no":    turnNo,
			"species_id": speciesID,
			"body":       body,
		})
	}

	if err := insertChunks(ctx, "world_reports", rows); err != nil {
		return fmt.Errorf("insert world reports for turn %d: %w", turnNo, err)
	}
	return nil
}

func enginePhaseForStage(stageKey string) string {
	switch stageKey {
	case "locations":
		return engine.PhaseLocations
	case "combat":
		return engine.PhaseCombat
	case "pre_departure":
		return engine.PhasePreDeparture
	case "jumps":
		return engine.PhaseJump
	case "production":
		return engine.PhaseProduction
	case "post_arrival":
		return engine.PhasePostArrival
	case "strike_locations":
		return engine.PhaseStrikeLocs
	case "strikes":
		return engine.PhaseStrike
	case "housekeeping":
		return engine.PhaseFinish
	default:
		return ""
	}
}
