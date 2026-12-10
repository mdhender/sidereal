package actions

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	enginemodel "app/engine/model"
	"app/models"
)

var (
	ErrGameNotLaunched       = errors.New("orders are not available until the game has launched")
	ErrOrdersLocked          = errors.New("orders are locked while the current turn is being processed")
	ErrOrderValidationFailed = errors.New("orders contain validation errors")
	ErrNoDraftToSubmit       = errors.New("there is no draft revision to submit")
	ErrNoActiveSubmission    = errors.New("there is no active submitted revision to withdraw")
)

type OrderEntry struct {
	ID         int64  `json:"id,omitempty"`
	Phase      string `json:"phase"`
	Seq        int    `json:"seq"`
	Kind       string `json:"kind"`
	TargetType string `json:"target_type,omitempty"`

	ProducingNamplaIdx  *int    `json:"producing_nampla_idx,omitempty"`
	ProducingNamplaName *string `json:"producing_nampla_name,omitempty"`

	NamplaIdx        *int    `json:"nampla_idx,omitempty"`
	NamplaName       *string `json:"nampla_name,omitempty"`
	TargetNamplaIdx  *int    `json:"target_nampla_idx,omitempty"`
	TargetNamplaName *string `json:"target_nampla_name,omitempty"`
	X                *int    `json:"x,omitempty"`
	Y                *int    `json:"y,omitempty"`
	Z                *int    `json:"z,omitempty"`
	PN               *int    `json:"pn,omitempty"`
	PlanetName       *string `json:"planet_name,omitempty"`

	ShipIdx         *int    `json:"ship_idx,omitempty"`
	ShipName        *string `json:"ship_name,omitempty"`
	ShipClass       *string `json:"ship_class,omitempty"`
	Tonnage         *int    `json:"tonnage,omitempty"`
	SubLight        bool    `json:"sub_light,omitempty"`
	TargetShipIdx   *int    `json:"target_ship_idx,omitempty"`
	DestX           *int    `json:"dest_x,omitempty"`
	DestY           *int    `json:"dest_y,omitempty"`
	DestZ           *int    `json:"dest_z,omitempty"`
	DestPN          *int    `json:"dest_pn,omitempty"`
	DestNamplaIdx   *int    `json:"dest_nampla_idx,omitempty"`
	DestNamplaName  *string `json:"dest_nampla_name,omitempty"`
	PortalSpeciesID *int64  `json:"portal_species_id,omitempty"`
	PortalShipIdx   *int    `json:"portal_ship_idx,omitempty"`
	PortalShipName  *string `json:"portal_ship_name,omitempty"`

	Item          *string `json:"item,omitempty"`
	Quantity      *int    `json:"quantity,omitempty"`
	SrcShipIdx    *int    `json:"src_ship_idx,omitempty"`
	SrcShipName   *string `json:"src_ship_name,omitempty"`
	SrcNamplaIdx  *int    `json:"src_nampla_idx,omitempty"`
	SrcNamplaName *string `json:"src_nampla_name,omitempty"`
	DstShipIdx    *int    `json:"dst_ship_idx,omitempty"`
	DstShipName   *string `json:"dst_ship_name,omitempty"`
	DstNamplaIdx  *int    `json:"dst_nampla_idx,omitempty"`
	DstNamplaName *string `json:"dst_nampla_name,omitempty"`

	Tech            *string `json:"tech,omitempty"`
	Amount          *int    `json:"amount,omitempty"`
	TargetSpeciesID *int64  `json:"target_species_id,omitempty"`
	MessageText     *string `json:"message_text,omitempty"`

	BattleX      *int `json:"battle_x,omitempty"`
	BattleY      *int `json:"battle_y,omitempty"`
	BattleZ      *int `json:"battle_z,omitempty"`
	HavenX       *int `json:"haven_x,omitempty"`
	HavenY       *int `json:"haven_y,omitempty"`
	HavenZ       *int `json:"haven_z,omitempty"`
	EngageOption *int `json:"engage_option,omitempty"`
	Target       *int `json:"target,omitempty"`
	TransportAge *int `json:"transport_age,omitempty"`
	WarshipAge   *int `json:"warship_age,omitempty"`
	FleetPercent *int `json:"fleet_percent,omitempty"`
	DistortedNo  *int `json:"distorted_no,omitempty"`

	FormattedLine string `json:"formatted_line,omitempty"`
}

type OrderRevisionSummary struct {
	ID          int64      `json:"id"`
	RevisionNo  int        `json:"revision_no"`
	Source      string     `json:"source"`
	Status      string     `json:"status"`
	SubmittedAt *time.Time `json:"submitted_at"`
	WithdrawnAt *time.Time `json:"withdrawn_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	OrderCount  int        `json:"order_count"`
}

type OrderSpeciesContext struct {
	SpeciesID        int64             `json:"species_id"`
	SpeciesNo        int               `json:"species_no"`
	Name             string            `json:"name"`
	GovtName         string            `json:"govt_name"`
	GovtType         string            `json:"govt_type"`
	EconUnits        int               `json:"econ_units"`
	FleetCost        int               `json:"fleet_cost"`
	FleetPercentCost int               `json:"fleet_percent_cost"`
	HPOriginalBase   int               `json:"hp_original_base"`
	AutoOrders       bool              `json:"auto_orders"`
	Techs            SpeciesTechLevels `json:"techs"`
}

type OrderColonyContext struct {
	Idx              int            `json:"idx"`
	Name             string         `json:"name"`
	IsHomeworld      bool           `json:"is_homeworld"`
	IsMining         bool           `json:"is_mining"`
	IsResort         bool           `json:"is_resort"`
	IsBesieged       bool           `json:"is_besieged"`
	IsPopulated      bool           `json:"is_populated"`
	X                int            `json:"x"`
	Y                int            `json:"y"`
	Z                int            `json:"z"`
	PN               int            `json:"pn"`
	PopUnits         int            `json:"pop_units"`
	MIBase           int            `json:"mi_base"`
	MABase           int            `json:"ma_base"`
	AvailableToSpend int            `json:"available_to_spend"`
	MaxSpend         *int           `json:"max_spend"`
	Shipyards        int            `json:"shipyards"`
	Items            map[string]int `json:"items"`
}

type OrderShipContext struct {
	Idx           int            `json:"idx"`
	Name          string         `json:"name"`
	ClassCode     string         `json:"class_code"`
	Tonnage       int            `json:"tonnage"`
	SubLight      bool           `json:"sub_light"`
	IsStarbase    bool           `json:"is_starbase"`
	ShipRef       string         `json:"ship_ref"`
	X             int            `json:"x"`
	Y             int            `json:"y"`
	Z             int            `json:"z"`
	PN            int            `json:"pn"`
	StatusCode    int            `json:"status_code"`
	StatusLabel   string         `json:"status_label"`
	Age           int            `json:"age"`
	RemainingCost int            `json:"remaining_cost"`
	Items         map[string]int `json:"items"`
}

type OrderVisitedSystem struct {
	X        int    `json:"x"`
	Y        int    `json:"y"`
	Z        int    `json:"z"`
	StarCode string `json:"star_code"`
	WormHere bool   `json:"worm_here"`
}

type OrderKnownStarbase struct {
	Idx     int    `json:"idx"`
	Name    string `json:"name"`
	ShipRef string `json:"ship_ref"`
	X       int    `json:"x"`
	Y       int    `json:"y"`
	Z       int    `json:"z"`
}

type OrderKnownSpecies struct {
	SpeciesID int64                `json:"species_id"`
	SpeciesNo int                  `json:"species_no"`
	Name      string               `json:"name"`
	Relation  string               `json:"relation"`
	Starbases []OrderKnownStarbase `json:"starbases"`
}

type OrderItemSpec struct {
	Code          string `json:"code"`
	Name          string `json:"name"`
	Cost          int    `json:"cost"`
	CarryCapacity int    `json:"carry_capacity"`
	TechCode      string `json:"tech_code"`
	TechReq       int    `json:"tech_req"`
	Buildable     bool   `json:"buildable"`
	Unlocked      bool   `json:"unlocked"`
}

type OrderShipClassSpec struct {
	Code             string `json:"code"`
	Name             string `json:"name"`
	BaseTonnage      int    `json:"base_tonnage"`
	BaseCost         int    `json:"base_cost"`
	SubLightCost     int    `json:"sub_light_cost"`
	VariableTonnage  bool   `json:"variable_tonnage"`
	IsStarbase       bool   `json:"is_starbase"`
	MaxTonnage       int    `json:"max_tonnage"`
	UnlockedFTL      bool   `json:"unlocked_ftl"`
	UnlockedSubLight bool   `json:"unlocked_sub_light"`
}

type OrderCatalog struct {
	Items       []OrderItemSpec      `json:"items"`
	ShipClasses []OrderShipClassSpec `json:"ship_classes"`
}

type OrderValidationIssue struct {
	OrderID  int64  `json:"order_id,omitempty"`
	Phase    string `json:"phase"`
	Seq      int    `json:"seq"`
	Kind     string `json:"kind"`
	Field    string `json:"field,omitempty"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

type OrderValidationResult struct {
	Valid    bool                   `json:"valid"`
	Errors   []OrderValidationIssue `json:"errors"`
	Warnings []OrderValidationIssue `json:"warnings"`
}

type OrderRevisionsState struct {
	Working          *OrderRevisionSummary  `json:"working"`
	ActiveSubmitted  *OrderRevisionSummary  `json:"active_submitted"`
	LockedRevisionID *int64                 `json:"locked_revision_id"`
	History          []OrderRevisionSummary `json:"history"`
}

type OrderWorkbenchState struct {
	Turn                 models.Turn           `json:"turn"`
	IsOpenTurn           bool                  `json:"is_open_turn"`
	IsLocked             bool                  `json:"is_locked"`
	CanEdit              bool                  `json:"can_edit"`
	LatestReleasedTurnNo *int                  `json:"latest_released_turn_no"`
	Species              OrderSpeciesContext   `json:"species"`
	Colonies             []OrderColonyContext  `json:"colonies"`
	Ships                []OrderShipContext    `json:"ships"`
	VisitedSystems       []OrderVisitedSystem  `json:"visited_systems"`
	KnownSpecies         []OrderKnownSpecies   `json:"known_species"`
	Catalog              OrderCatalog          `json:"catalog"`
	Revisions            OrderRevisionsState   `json:"revisions"`
	Orders               []OrderEntry          `json:"orders"`
	PreviewText          string                `json:"preview_text"`
	Validation           OrderValidationResult `json:"validation"`
	RejectedOrders       []RejectedOrder       `json:"rejected_orders"`
}

type PlayerOrderSummary struct {
	TurnNo      int        `json:"turn_no"`
	Status      string     `json:"status"`
	RevisionNo  *int       `json:"revision_no"`
	SubmittedAt *time.Time `json:"submitted_at"`
	HasDraft    bool       `json:"has_draft"`
	OrderCount  int        `json:"order_count"`
}

type speciesOrderSnapshot struct {
	species        OrderSpeciesContext
	colonies       []OrderColonyContext
	colonyByIdx    map[int]OrderColonyContext
	ships          []OrderShipContext
	shipByIdx      map[int]OrderShipContext
	shipByName     map[string]OrderShipContext
	visitedSystems []OrderVisitedSystem
	knownSpecies   []OrderKnownSpecies
	knownByID      map[int64]OrderKnownSpecies
	catalog        OrderCatalog
}

func FindOpenTurn(ctx context.Context, gameID int64) (models.Turn, error) {
	return findOpenTurn(ctx, gameID)
}

func LoadPlayerOrderSummary(ctx context.Context, game *models.Game, species *models.Species) (*PlayerOrderSummary, error) {
	if species == nil || !game.IsLaunched() {
		return nil, nil
	}

	openTurn, err := findOpenTurn(ctx, game.ID)
	if err != nil {
		if errors.Is(err, ErrNoOpenTurn) {
			return nil, nil
		}
		return nil, err
	}

	revs, err := model.Query[models.OrderRevision]().
		WhereEq("game_id", game.ID).
		WhereEq("turn_no", openTurn.TurnNo).
		WhereEq("species_id", species.ID).
		OrderByDesc("revision_no").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load player order summary revisions: %w", err)
	}

	summary := &PlayerOrderSummary{
		TurnNo: openTurn.TurnNo,
		Status: "none",
	}

	var (
		draft     *models.OrderRevision
		submitted *models.OrderRevision
		withdrawn *models.OrderRevision
	)
	for i := range revs {
		rev := &revs[i]
		if rev.SubmittedAt == nil && draft == nil {
			draft = rev
		} else if rev.SubmittedAt != nil && rev.WithdrawnAt == nil && submitted == nil {
			submitted = rev
		} else if rev.SubmittedAt != nil && rev.WithdrawnAt != nil && withdrawn == nil {
			withdrawn = rev
		}
	}

	summary.HasDraft = draft != nil
	var target *models.OrderRevision
	switch {
	case submitted != nil:
		summary.Status = "submitted"
		summary.SubmittedAt = submitted.SubmittedAt
		revNo := submitted.RevisionNo
		summary.RevisionNo = &revNo
		target = submitted
	case draft != nil:
		summary.Status = "draft"
		revNo := draft.RevisionNo
		summary.RevisionNo = &revNo
		target = draft
	case withdrawn != nil:
		summary.Status = "withdrawn"
		revNo := withdrawn.RevisionNo
		summary.RevisionNo = &revNo
		target = withdrawn
	}

	if target != nil {
		count, err := model.Query[models.Order]().
			WhereEq("order_revision_id", target.ID).
			Count(ctx)
		if err != nil {
			return nil, fmt.Errorf("count player orders: %w", err)
		}
		summary.OrderCount = int(count)
	}

	return summary, nil
}

// OrderSubmissionStatus is one species' row in the GM order register.
type OrderSubmissionStatus struct {
	SpeciesID    int64      `json:"species_id"`
	SpeciesNo    int        `json:"species_no"`
	Name         string     `json:"name"`
	UserName     string     `json:"user_name"`
	Status       string     `json:"status"` // submitted, draft, withdrawn or none
	RevisionNo   *int       `json:"revision_no"`
	SubmittedAt  *time.Time `json:"submitted_at"`
	OrderCount   int        `json:"order_count"`
	WarningCount int        `json:"warning_count"`
}

// LoadOrderSubmissions lists every assigned species' orders for the turn as
// lock binds them: the latest submitted revision, unless it was withdrawn.
func LoadOrderSubmissions(ctx context.Context, gameID int64, turnNo int) ([]OrderSubmissionStatus, error) {
	speciesLinks, err := ListReportableSpecies(ctx, gameID, max(0, turnNo-1))
	if err != nil {
		return nil, err
	}

	revs, err := model.Query[models.OrderRevision]().
		WhereEq("game_id", gameID).
		WhereEq("turn_no", turnNo).
		OrderByDesc("revision_no").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load order revisions for register: %w", err)
	}
	speciesRows, err := model.Query[models.Species]().WhereEq("game_id", gameID).Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load species for register: %w", err)
	}
	speciesByID := make(map[int64]models.Species, len(speciesRows))
	for _, sp := range speciesRows {
		speciesByID[sp.ID] = sp
	}

	latestSubmitted := make(map[int64]models.OrderRevision)
	hasDraft := make(map[int64]bool)
	for _, rev := range revs {
		if rev.SubmittedAt == nil {
			hasDraft[rev.SpeciesID] = true
			continue
		}
		if _, ok := latestSubmitted[rev.SpeciesID]; !ok {
			latestSubmitted[rev.SpeciesID] = rev
		}
	}

	rows := make([]OrderSubmissionStatus, 0, len(speciesLinks))
	for _, link := range speciesLinks {
		row := OrderSubmissionStatus{
			SpeciesID: link.SpeciesID,
			SpeciesNo: link.SpeciesNo,
			Name:      link.Name,
			UserName:  link.UserName,
			Status:    "none",
		}
		rev, ok := latestSubmitted[link.SpeciesID]
		switch {
		case ok && rev.WithdrawnAt == nil:
			row.Status = "submitted"
			revNo := rev.RevisionNo
			row.RevisionNo = &revNo
			row.SubmittedAt = rev.SubmittedAt

			count, err := model.Query[models.Order]().WhereEq("order_revision_id", rev.ID).Count(ctx)
			if err != nil {
				return nil, fmt.Errorf("count register orders: %w", err)
			}
			row.OrderCount = int(count)

			species := speciesByID[link.SpeciesID]
			validation, err := ValidateOrderRevision(ctx, gameID, turnNo, &species, rev.ID)
			if err != nil {
				return nil, err
			}
			row.WarningCount = len(validation.Warnings)
		case ok:
			row.Status = "withdrawn"
			row.SubmittedAt = rev.SubmittedAt
		case hasDraft[link.SpeciesID]:
			row.Status = "draft"
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func LoadOrderWorkbench(
	ctx context.Context,
	game *models.Game,
	turn *models.Turn,
	species *models.Species,
	canEdit bool,
) (OrderWorkbenchState, error) {
	if species.GameID != game.ID {
		return OrderWorkbenchState{}, ErrSpeciesNotFound
	}

	asOfTurn := max(0, turn.TurnNo-1)
	snapshot, err := loadSpeciesOrderSnapshot(ctx, game.ID, asOfTurn, species)
	if err != nil {
		return OrderWorkbenchState{}, err
	}

	isOpenTurn := turn.ReleasedAt == nil
	isLocked := false
	var lockedRevID *int64

	if isOpenTurn {
		run, err := findActiveTurnRun(ctx, game.ID, turn.TurnNo)
		if err != nil && !errors.Is(err, ErrNoActiveTurnRun) {
			return OrderWorkbenchState{}, err
		}
		if err == nil {
			isLocked = true
			ro, roErr := model.Query[models.TurnRunOrder]().
				WhereEq("game_id", game.ID).
				WhereEq("turn_no", turn.TurnNo).
				WhereEq("run_no", run.RunNo).
				WhereEq("species_id", species.ID).
				First(ctx)
			if roErr != nil && !db.IsNotFound(roErr) {
				return OrderWorkbenchState{}, fmt.Errorf("load locked turn run order: %w", roErr)
			}
			if roErr == nil {
				lockedRevID = ro.OrderRevisionID
			}
		}
	} else {
		run, err := model.Query[models.TurnRun]().
			WhereEq("game_id", game.ID).
			WhereEq("turn_no", turn.TurnNo).
			WhereEq("is_active", true).
			OrderByDesc("run_no").
			First(ctx)
		if err != nil && !db.IsNotFound(err) {
			return OrderWorkbenchState{}, fmt.Errorf("load historical turn run: %w", err)
		}
		if err == nil {
			ro, roErr := model.Query[models.TurnRunOrder]().
				WhereEq("game_id", game.ID).
				WhereEq("turn_no", turn.TurnNo).
				WhereEq("run_no", run.RunNo).
				WhereEq("species_id", species.ID).
				First(ctx)
			if roErr != nil && !db.IsNotFound(roErr) {
				return OrderWorkbenchState{}, fmt.Errorf("load historical turn run order: %w", roErr)
			}
			if roErr == nil {
				lockedRevID = ro.OrderRevisionID
			}
		}
	}

	revs, err := model.Query[models.OrderRevision]().
		WhereEq("game_id", game.ID).
		WhereEq("turn_no", turn.TurnNo).
		WhereEq("species_id", species.ID).
		OrderByDesc("revision_no").
		Get(ctx)
	if err != nil {
		return OrderWorkbenchState{}, fmt.Errorf("load order revisions: %w", err)
	}

	countsByRev, err := countOrdersByRevision(ctx, revs)
	if err != nil {
		return OrderWorkbenchState{}, err
	}

	history := make([]OrderRevisionSummary, 0, len(revs))
	var (
		draftSummary     *OrderRevisionSummary
		submittedSummary *OrderRevisionSummary
		lockedSummary    *OrderRevisionSummary
	)
	for _, rev := range revs {
		s := summarizeRevision(rev, countsByRev[rev.ID])
		history = append(history, s)
		if lockedRevID != nil && rev.ID == *lockedRevID {
			copyS := s
			lockedSummary = &copyS
		}
		if rev.SubmittedAt == nil && draftSummary == nil {
			copyS := s
			draftSummary = &copyS
		}
		if rev.SubmittedAt != nil && rev.WithdrawnAt == nil && submittedSummary == nil {
			copyS := s
			submittedSummary = &copyS
		}
	}

	var working *OrderRevisionSummary
	switch {
	case (!isOpenTurn || isLocked) && lockedSummary != nil:
		working = lockedSummary
	// Only the owner edits the draft; anyone else inspects what lock will bind.
	case isOpenTurn && !isLocked && canEdit && draftSummary != nil:
		working = draftSummary
	case submittedSummary != nil:
		working = submittedSummary
	case len(history) > 0:
		copyS := history[0]
		working = &copyS
	}

	entries := []OrderEntry{}
	previewText := ""
	validation := OrderValidationResult{Valid: true, Errors: []OrderValidationIssue{}, Warnings: []OrderValidationIssue{}}
	rejectedOrders := []RejectedOrder{}

	if working != nil {
		loadedEntries, formatted, err := loadRevisionEntriesAndFormat(ctx, game.ID, turn.TurnNo, species.ID, working.ID)
		if err != nil {
			return OrderWorkbenchState{}, err
		}
		entries = loadedEntries
		previewText = string(formatted.Text)
		validation = validateOrderEntriesWithSnapshot(snapshot, entries, formatted)

		if turn.ReleasedAt != nil {
			eventLog, err := loadSpeciesTurnEventLog(ctx, game.ID, species.ID, turn.TurnNo)
			if err != nil {
				return OrderWorkbenchState{}, err
			}
			if eventLog != "" {
				rejectedOrders = ParseRejectedOrders(eventLog, formatted)
			}
		}
	} else {
		validation = validateOrderEntriesWithSnapshot(snapshot, entries, FormattedOrders{})
	}

	var latestReleasedTurnNo *int
	latestReleased, err := model.Query[models.Turn]().
		WhereEq("game_id", game.ID).
		WhereNotNull("released_at").
		OrderByDesc("turn_no").
		First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return OrderWorkbenchState{}, fmt.Errorf("load latest released turn: %w", err)
	}
	if err == nil {
		tNo := latestReleased.TurnNo
		latestReleasedTurnNo = &tNo
	}

	return OrderWorkbenchState{
		Turn:                 *turn,
		IsOpenTurn:           isOpenTurn,
		IsLocked:             isLocked,
		CanEdit:              canEdit && isOpenTurn && !isLocked,
		LatestReleasedTurnNo: latestReleasedTurnNo,
		Species:              snapshot.species,
		Colonies:             snapshot.colonies,
		Ships:                snapshot.ships,
		VisitedSystems:       snapshot.visitedSystems,
		KnownSpecies:         snapshot.knownSpecies,
		Catalog:              snapshot.catalog,
		Revisions: OrderRevisionsState{
			Working:          working,
			ActiveSubmitted:  submittedSummary,
			LockedRevisionID: lockedRevID,
			History:          history,
		},
		Orders:         entries,
		PreviewText:    previewText,
		Validation:     validation,
		RejectedOrders: rejectedOrders,
	}, nil
}

func StartOrderDraft(
	ctx context.Context,
	game *models.Game,
	turn *models.Turn,
	species *models.Species,
	actorID int64,
) (models.OrderRevision, error) {
	if !game.IsLaunched() {
		return models.OrderRevision{}, ErrGameNotLaunched
	}
	locked, err := models.IsCurrentTurnLocked(ctx, game.ID)
	if err != nil {
		return models.OrderRevision{}, err
	}
	if locked || turn.ReleasedAt != nil {
		return models.OrderRevision{}, ErrOrdersLocked
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.OrderRevision, error) {
		existing, err := findDraftRevision(ctx, game.ID, turn.TurnNo, species.ID)
		if err == nil {
			return existing, nil
		}
		if !db.IsNotFound(err) {
			return models.OrderRevision{}, fmt.Errorf("check draft revision: %w", err)
		}

		activeSubmitted, subErr := findActiveSubmittedRevision(ctx, game.ID, turn.TurnNo, species.ID)
		if subErr != nil && !db.IsNotFound(subErr) {
			return models.OrderRevision{}, fmt.Errorf("load active submitted revision: %w", subErr)
		}

		var entries []OrderEntry
		if subErr == nil {
			loaded, err := loadRevisionEntries(ctx, activeSubmitted.ID)
			if err != nil {
				return models.OrderRevision{}, err
			}
			entries = loaded
		}

		rev, err := createNewDraftRevision(ctx, game.ID, turn.TurnNo, species.ID, actorID)
		if err != nil {
			return models.OrderRevision{}, err
		}
		if len(entries) > 0 {
			if err := replaceRevisionOrders(ctx, rev.ID, entries); err != nil {
				return models.OrderRevision{}, err
			}
		}
		return rev, nil
	})
}

func SaveOrderDraft(
	ctx context.Context,
	game *models.Game,
	turn *models.Turn,
	species *models.Species,
	actorID int64,
	entries []OrderEntry,
) (models.OrderRevision, OrderValidationResult, error) {
	if !game.IsLaunched() {
		return models.OrderRevision{}, OrderValidationResult{}, ErrGameNotLaunched
	}
	locked, err := models.IsCurrentTurnLocked(ctx, game.ID)
	if err != nil {
		return models.OrderRevision{}, OrderValidationResult{}, err
	}
	if locked || turn.ReleasedAt != nil {
		return models.OrderRevision{}, OrderValidationResult{}, ErrOrdersLocked
	}

	rev, err := db.TransactionValue(ctx, func(ctx context.Context) (models.OrderRevision, error) {
		draft, err := findDraftRevision(ctx, game.ID, turn.TurnNo, species.ID)
		if err != nil {
			if !db.IsNotFound(err) {
				return models.OrderRevision{}, fmt.Errorf("load draft revision: %w", err)
			}
			draft, err = createNewDraftRevision(ctx, game.ID, turn.TurnNo, species.ID, actorID)
			if err != nil {
				return models.OrderRevision{}, err
			}
		}

		if err := replaceRevisionOrders(ctx, draft.ID, entries); err != nil {
			return models.OrderRevision{}, err
		}

		draft.UpdatedAt = date.Now(ctx)
		if err := model.Save(ctx, &draft); err != nil {
			return models.OrderRevision{}, fmt.Errorf("touch draft revision: %w", err)
		}
		return draft, nil
	})
	if err != nil {
		return models.OrderRevision{}, OrderValidationResult{}, err
	}

	validation, err := ValidateOrderRevision(ctx, game.ID, turn.TurnNo, species, rev.ID)
	if err != nil {
		return models.OrderRevision{}, OrderValidationResult{}, err
	}

	return rev, validation, nil
}

func DiscardOrderDraft(ctx context.Context, game *models.Game, turn *models.Turn, species *models.Species) error {
	if !game.IsLaunched() {
		return ErrGameNotLaunched
	}
	locked, err := models.IsCurrentTurnLocked(ctx, game.ID)
	if err != nil {
		return err
	}
	if locked || turn.ReleasedAt != nil {
		return ErrOrdersLocked
	}

	draft, err := findDraftRevision(ctx, game.ID, turn.TurnNo, species.ID)
	if err != nil {
		if db.IsNotFound(err) {
			return nil
		}
		return fmt.Errorf("load draft revision to discard: %w", err)
	}

	if err := model.Delete(ctx, &draft); err != nil {
		return fmt.Errorf("delete draft revision: %w", err)
	}
	return nil
}

func SubmitOrderDraft(
	ctx context.Context,
	game *models.Game,
	turn *models.Turn,
	species *models.Species,
	actorID int64,
	entries *[]OrderEntry,
) (models.OrderRevision, OrderValidationResult, error) {
	if !game.IsLaunched() {
		return models.OrderRevision{}, OrderValidationResult{}, ErrGameNotLaunched
	}
	locked, err := models.IsCurrentTurnLocked(ctx, game.ID)
	if err != nil {
		return models.OrderRevision{}, OrderValidationResult{}, err
	}
	if locked || turn.ReleasedAt != nil {
		return models.OrderRevision{}, OrderValidationResult{}, ErrOrdersLocked
	}

	var draft models.OrderRevision
	if entries != nil {
		var validation OrderValidationResult
		draft, validation, err = SaveOrderDraft(ctx, game, turn, species, actorID, *entries)
		if err != nil {
			return models.OrderRevision{}, OrderValidationResult{}, err
		}
		if !validation.Valid {
			return draft, validation, ErrOrderValidationFailed
		}
	} else {
		draft, err = findDraftRevision(ctx, game.ID, turn.TurnNo, species.ID)
		if err != nil {
			if db.IsNotFound(err) {
				return models.OrderRevision{}, OrderValidationResult{}, ErrNoDraftToSubmit
			}
			return models.OrderRevision{}, OrderValidationResult{}, fmt.Errorf("load draft revision to submit: %w", err)
		}
		validation, err := ValidateOrderRevision(ctx, game.ID, turn.TurnNo, species, draft.ID)
		if err != nil {
			return models.OrderRevision{}, OrderValidationResult{}, err
		}
		if !validation.Valid {
			return draft, validation, ErrOrderValidationFailed
		}
	}

	now := date.Now(ctx)
	draft.SubmittedBy = &actorID
	draft.SubmittedAt = &now
	draft.WithdrawnAt = nil
	if err := model.Save(ctx, &draft); err != nil {
		return models.OrderRevision{}, OrderValidationResult{}, fmt.Errorf("submit draft revision: %w", err)
	}

	validation, err := ValidateOrderRevision(ctx, game.ID, turn.TurnNo, species, draft.ID)
	if err != nil {
		return draft, OrderValidationResult{}, err
	}

	return draft, validation, nil
}

func WithdrawOrderSubmission(ctx context.Context, game *models.Game, turn *models.Turn, species *models.Species) (models.OrderRevision, error) {
	if !game.IsLaunched() {
		return models.OrderRevision{}, ErrGameNotLaunched
	}
	locked, err := models.IsCurrentTurnLocked(ctx, game.ID)
	if err != nil {
		return models.OrderRevision{}, err
	}
	if locked || turn.ReleasedAt != nil {
		return models.OrderRevision{}, ErrOrdersLocked
	}

	submitted, err := findActiveSubmittedRevision(ctx, game.ID, turn.TurnNo, species.ID)
	if err != nil {
		if db.IsNotFound(err) {
			return models.OrderRevision{}, ErrNoActiveSubmission
		}
		return models.OrderRevision{}, fmt.Errorf("load submitted revision to withdraw: %w", err)
	}

	now := date.Now(ctx)
	submitted.WithdrawnAt = &now
	if err := model.Save(ctx, &submitted); err != nil {
		return models.OrderRevision{}, fmt.Errorf("withdraw submitted revision: %w", err)
	}

	return submitted, nil
}

func findDraftRevision(ctx context.Context, gameID int64, turnNo int, speciesID int64) (models.OrderRevision, error) {
	return model.Query[models.OrderRevision]().
		WhereEq("game_id", gameID).
		WhereEq("turn_no", turnNo).
		WhereEq("species_id", speciesID).
		WhereNull("submitted_at").
		OrderByDesc("revision_no").
		First(ctx)
}

func findActiveSubmittedRevision(ctx context.Context, gameID int64, turnNo int, speciesID int64) (models.OrderRevision, error) {
	return model.Query[models.OrderRevision]().
		WhereEq("game_id", gameID).
		WhereEq("turn_no", turnNo).
		WhereEq("species_id", speciesID).
		WhereNotNull("submitted_at").
		WhereNull("withdrawn_at").
		OrderByDesc("revision_no").
		First(ctx)
}

func createNewDraftRevision(ctx context.Context, gameID int64, turnNo int, speciesID, actorID int64) (models.OrderRevision, error) {
	nextRevNo := 1
	latest, err := model.Query[models.OrderRevision]().
		WhereEq("game_id", gameID).
		WhereEq("turn_no", turnNo).
		WhereEq("species_id", speciesID).
		OrderByDesc("revision_no").
		First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return models.OrderRevision{}, fmt.Errorf("load latest order revision number: %w", err)
	}
	if err == nil {
		nextRevNo = latest.RevisionNo + 1
	}

	rev := models.OrderRevision{
		GameID:      gameID,
		TurnNo:      turnNo,
		SpeciesID:   speciesID,
		RevisionNo:  nextRevNo,
		Source:      "player",
		SubmittedBy: &actorID,
	}
	if err := model.Create(ctx, &rev); err != nil {
		return models.OrderRevision{}, fmt.Errorf("create draft order revision: %w", err)
	}
	return rev, nil
}

func summarizeRevision(rev models.OrderRevision, orderCount int) OrderRevisionSummary {
	status := "draft"
	if rev.SubmittedAt != nil {
		if rev.WithdrawnAt != nil {
			status = "withdrawn"
		} else {
			status = "submitted"
		}
	}
	return OrderRevisionSummary{
		ID:          rev.ID,
		RevisionNo:  rev.RevisionNo,
		Source:      rev.Source,
		Status:      status,
		SubmittedAt: rev.SubmittedAt,
		WithdrawnAt: rev.WithdrawnAt,
		UpdatedAt:   rev.UpdatedAt,
		OrderCount:  orderCount,
	}
}

func countOrdersByRevision(ctx context.Context, revs []models.OrderRevision) (map[int64]int, error) {
	counts := make(map[int64]int, len(revs))
	if len(revs) == 0 {
		return counts, nil
	}
	ids := make([]int64, len(revs))
	for i, r := range revs {
		ids[i] = r.ID
	}
	rows, err := model.Query[models.Order]().WhereIn("order_revision_id", ids).Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("count orders by revision: %w", err)
	}
	for _, row := range rows {
		counts[row.OrderRevisionID]++
	}
	return counts, nil
}

func replaceRevisionOrders(ctx context.Context, revisionID int64, entries []OrderEntry) error {
	if _, err := db.Table("orders").
		WhereEq("order_revision_id", revisionID).
		Delete(ctx); err != nil {
		return fmt.Errorf("clear draft orders: %w", err)
	}

	seqByPhase := make(map[string]int)
	for _, entry := range entries {
		phase := normalizeOrderPhase(entry.Phase)
		kind := strings.ToLower(strings.TrimSpace(entry.Kind))
		if phase == "" || kind == "" {
			continue
		}
		seqByPhase[phase]++
		ord := models.Order{
			OrderRevisionID: revisionID,
			Phase:           phase,
			Seq:             seqByPhase[phase],
			Kind:            kind,
		}
		if err := model.Create(ctx, &ord); err != nil {
			return fmt.Errorf("create order %s/%s: %w", phase, kind, err)
		}
		if err := insertOrderDetail(ctx, ord.ID, phase, kind, entry); err != nil {
			return fmt.Errorf("insert detail for order %s/%s: %w", phase, kind, err)
		}
	}

	return nil
}

func insertOrderDetail(ctx context.Context, orderID int64, phase, kind string, e OrderEntry) error {
	switch kind {
	case "battle", "haven", "engage", "target", "withdraw", "attack", "hijack", "summary":
		return db.Table("order_combats").Insert(ctx, db.Values{
			"order_id":          orderID,
			"battle_x":          derefInt(e.BattleX),
			"battle_y":          derefInt(e.BattleY),
			"battle_z":          derefInt(e.BattleZ),
			"haven_x":           e.HavenX,
			"haven_y":           e.HavenY,
			"haven_z":           e.HavenZ,
			"engage_option":     e.EngageOption,
			"pn":                e.PN,
			"target":            e.Target,
			"transport_age":     e.TransportAge,
			"warship_age":       e.WarshipAge,
			"fleet_percent":     e.FleetPercent,
			"target_species_id": e.TargetSpeciesID,
			"distorted_no":      e.DistortedNo,
			"ship_idx":          e.ShipIdx,
			"ship_name":         trimPtr(e.ShipName),
		})

	case "hide":
		if phase == OrderPhaseCombat || phase == OrderPhaseStrikes {
			return db.Table("order_combats").Insert(ctx, db.Values{
				"order_id":  orderID,
				"battle_x":  derefInt(e.BattleX),
				"battle_y":  derefInt(e.BattleY),
				"battle_z":  derefInt(e.BattleZ),
				"ship_idx":  e.ShipIdx,
				"ship_name": trimPtr(e.ShipName),
			})
		}
		return db.Table("order_colony_actions").Insert(ctx, db.Values{
			"order_id":    orderID,
			"nampla_idx":  coalesceIntPtr(e.ProducingNamplaIdx, e.NamplaIdx),
			"nampla_name": trimPtr(coalesceStrPtr(e.ProducingNamplaName, e.NamplaName)),
		})

	case "jump", "pjump", "move", "wormhole", "land", "orbit", "deep":
		return db.Table("order_movements").Insert(ctx, db.Values{
			"order_id":          orderID,
			"ship_idx":          e.ShipIdx,
			"ship_name":         trimPtr(e.ShipName),
			"dest_x":            e.DestX,
			"dest_y":            e.DestY,
			"dest_z":            e.DestZ,
			"dest_pn":           e.DestPN,
			"dest_nampla_idx":   e.DestNamplaIdx,
			"dest_nampla_name":  trimPtr(e.DestNamplaName),
			"portal_species_id": e.PortalSpeciesID,
			"portal_ship_idx":   e.PortalShipIdx,
			"portal_ship_name":  trimPtr(e.PortalShipName),
		})

	case "destroy", "scan", "unload", "telescope", "upgrade", "repair":
		return db.Table("order_ship_actions").Insert(ctx, db.Values{
			"order_id":              orderID,
			"producing_nampla_idx":  e.ProducingNamplaIdx,
			"producing_nampla_name": trimPtr(e.ProducingNamplaName),
			"ship_idx":              e.ShipIdx,
			"ship_name":             trimPtr(e.ShipName),
			"target_species_id":     e.TargetSpeciesID,
			"x":                     e.X,
			"y":                     e.Y,
			"z":                     e.Z,
			"amount":                e.Amount,
		})

	case "build", "ibuild":
		if isItemTarget(e) {
			return db.Table("order_item_actions").Insert(ctx, db.Values{
				"order_id":              orderID,
				"producing_nampla_idx":  e.ProducingNamplaIdx,
				"producing_nampla_name": trimPtr(e.ProducingNamplaName),
				"target_species_id":     e.TargetSpeciesID,
				"item":                  upperPtr(e.Item),
				"quantity":              e.Quantity,
				"dst_ship_idx":          e.DstShipIdx,
				"dst_ship_name":         trimPtr(e.DstShipName),
				"dst_nampla_idx":        e.DstNamplaIdx,
				"dst_nampla_name":       trimPtr(e.DstNamplaName),
			})
		}
		return db.Table("order_ship_builds").Insert(ctx, db.Values{
			"order_id":              orderID,
			"producing_nampla_idx":  e.ProducingNamplaIdx,
			"producing_nampla_name": trimPtr(e.ProducingNamplaName),
			"target_species_id":     e.TargetSpeciesID,
			"ship_class":            upperPtr(e.ShipClass),
			"tonnage":               e.Tonnage,
			"sub_light":             e.SubLight,
			"ship_name":             trimPtr(e.ShipName),
			"target_ship_idx":       e.TargetShipIdx,
			"amount":                e.Amount,
		})

	case "continue", "icontinue", "base":
		return db.Table("order_ship_builds").Insert(ctx, db.Values{
			"order_id":              orderID,
			"producing_nampla_idx":  e.ProducingNamplaIdx,
			"producing_nampla_name": trimPtr(e.ProducingNamplaName),
			"target_species_id":     e.TargetSpeciesID,
			"ship_class":            upperPtr(e.ShipClass),
			"tonnage":               e.Tonnage,
			"sub_light":             e.SubLight,
			"ship_name":             trimPtr(e.ShipName),
			"target_ship_idx":       coalesceIntPtr(e.TargetShipIdx, e.ShipIdx),
			"src_ship_idx":          e.SrcShipIdx,
			"src_ship_name":         trimPtr(e.SrcShipName),
			"src_nampla_idx":        e.SrcNamplaIdx,
			"src_nampla_name":       trimPtr(e.SrcNamplaName),
			"quantity":              e.Quantity,
			"amount":                e.Amount,
		})

	case "transfer", "install":
		return db.Table("order_item_actions").Insert(ctx, db.Values{
			"order_id":              orderID,
			"producing_nampla_idx":  e.ProducingNamplaIdx,
			"producing_nampla_name": trimPtr(e.ProducingNamplaName),
			"target_species_id":     e.TargetSpeciesID,
			"item":                  upperPtr(e.Item),
			"quantity":              e.Quantity,
			"src_ship_idx":          e.SrcShipIdx,
			"src_ship_name":         trimPtr(e.SrcShipName),
			"src_nampla_idx":        e.SrcNamplaIdx,
			"src_nampla_name":       trimPtr(e.SrcNamplaName),
			"dst_ship_idx":          e.DstShipIdx,
			"dst_ship_name":         trimPtr(e.DstShipName),
			"dst_nampla_idx":        e.DstNamplaIdx,
			"dst_nampla_name":       trimPtr(e.DstNamplaName),
		})

	case "recycle":
		if isItemTarget(e) {
			return db.Table("order_item_actions").Insert(ctx, db.Values{
				"order_id":              orderID,
				"producing_nampla_idx":  e.ProducingNamplaIdx,
				"producing_nampla_name": trimPtr(e.ProducingNamplaName),
				"item":                  upperPtr(e.Item),
				"quantity":              e.Quantity,
			})
		}
		return db.Table("order_ship_actions").Insert(ctx, db.Values{
			"order_id":              orderID,
			"producing_nampla_idx":  e.ProducingNamplaIdx,
			"producing_nampla_name": trimPtr(e.ProducingNamplaName),
			"ship_idx":              coalesceIntPtr(e.ShipIdx, e.SrcShipIdx),
			"ship_name":             trimPtr(coalesceStrPtr(e.ShipName, e.SrcShipName)),
		})

	case "production", "develop", "ambush", "intercept", "shipyard", "disband", "name", "terraform", "visited":
		namplaIdx := e.NamplaIdx
		namplaName := e.NamplaName
		if phase == OrderPhaseProduction {
			namplaIdx = coalesceIntPtr(e.ProducingNamplaIdx, e.NamplaIdx)
			namplaName = coalesceStrPtr(e.ProducingNamplaName, e.NamplaName)
		}
		return db.Table("order_colony_actions").Insert(ctx, db.Values{
			"order_id":           orderID,
			"nampla_idx":         namplaIdx,
			"nampla_name":        trimPtr(namplaName),
			"target_nampla_idx":  e.TargetNamplaIdx,
			"target_nampla_name": trimPtr(e.TargetNamplaName),
			"ship_idx":           e.ShipIdx,
			"ship_name":          trimPtr(e.ShipName),
			"x":                  e.X,
			"y":                  e.Y,
			"z":                  e.Z,
			"pn":                 e.PN,
			"planet_name":        trimPtr(e.PlanetName),
			"amount":             e.Amount,
		})

	case "research", "teach", "estimate":
		return db.Table("order_tech_actions").Insert(ctx, db.Values{
			"order_id":              orderID,
			"producing_nampla_idx":  e.ProducingNamplaIdx,
			"producing_nampla_name": trimPtr(e.ProducingNamplaName),
			"tech":                  upperPtr(e.Tech),
			"amount":                e.Amount,
			"target_species_id":     e.TargetSpeciesID,
		})

	case "ally", "enemy", "neutral", "send", "message":
		return db.Table("order_diplomacy").Insert(ctx, db.Values{
			"order_id":          orderID,
			"target_species_id": e.TargetSpeciesID,
			"amount":            e.Amount,
			"message_text":      e.MessageText,
		})

	case "auto":
		return nil

	default:
		return nil
	}
}

func loadRevisionEntries(ctx context.Context, revisionID int64) ([]OrderEntry, error) {
	orderRows, err := model.Query[models.Order]().
		WhereEq("order_revision_id", revisionID).
		OrderBy("phase").
		OrderBy("seq").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load orders for revision %d: %w", revisionID, err)
	}
	if len(orderRows) == 0 {
		return []OrderEntry{}, nil
	}

	details, err := loadRevisionDetails(ctx, orderRows)
	if err != nil {
		return nil, err
	}

	phaseRank := make(map[string]int, len(canonicalOrderPhases))
	for i, spec := range canonicalOrderPhases {
		phaseRank[spec.key] = i
	}
	slices.SortStableFunc(orderRows, func(a, b models.Order) int {
		ra, rb := phaseRank[normalizeOrderPhase(a.Phase)], phaseRank[normalizeOrderPhase(b.Phase)]
		if ra != rb {
			return ra - rb
		}
		if a.Seq != b.Seq {
			return a.Seq - b.Seq
		}
		if a.ID < b.ID {
			return -1
		}
		if a.ID > b.ID {
			return 1
		}
		return 0
	})

	entries := make([]OrderEntry, 0, len(orderRows))
	for _, ord := range orderRows {
		entries = append(entries, hydrateOrderEntry(ord, &details))
	}
	return entries, nil
}

func loadRevisionEntriesAndFormat(
	ctx context.Context,
	gameID int64,
	turnNo int,
	speciesID int64,
	revisionID int64,
) ([]OrderEntry, FormattedOrders, error) {
	entries, err := loadRevisionEntries(ctx, revisionID)
	if err != nil {
		return nil, FormattedOrders{}, err
	}

	formatted, fmtErr := FormatOrderRevision(ctx, gameID, turnNo, speciesID, revisionID)
	if fmtErr == nil {
		lineByOrderID := make(map[int64]string, len(formatted.Lines))
		for _, line := range formatted.Lines {
			lineByOrderID[line.OrderID] = strings.TrimSpace(line.Line)
		}
		for i := range entries {
			if line, ok := lineByOrderID[entries[i].ID]; ok {
				entries[i].FormattedLine = line
			}
		}
	}

	return entries, formatted, nil
}

func hydrateOrderEntry(ord models.Order, d *revisionDetails) OrderEntry {
	phase := normalizeOrderPhase(ord.Phase)
	kind := strings.ToLower(strings.TrimSpace(ord.Kind))
	e := OrderEntry{
		ID:    ord.ID,
		Phase: phase,
		Seq:   ord.Seq,
		Kind:  kind,
	}

	if c, ok := d.combats[ord.ID]; ok {
		bx, by, bz := c.BattleX, c.BattleY, c.BattleZ
		e.BattleX, e.BattleY, e.BattleZ = &bx, &by, &bz
		e.HavenX, e.HavenY, e.HavenZ = c.HavenX, c.HavenY, c.HavenZ
		e.EngageOption = c.EngageOption
		e.PN = c.PN
		e.Target = c.Target
		e.TransportAge = c.TransportAge
		e.WarshipAge = c.WarshipAge
		e.FleetPercent = c.FleetPercent
		e.TargetSpeciesID = c.TargetSpeciesID
		e.DistortedNo = c.DistortedNo
		e.ShipIdx = c.ShipIdx
		e.ShipName = c.ShipName
	}

	if m, ok := d.movements[ord.ID]; ok {
		e.ShipIdx = m.ShipIdx
		e.ShipName = m.ShipName
		e.DestX, e.DestY, e.DestZ, e.DestPN = m.DestX, m.DestY, m.DestZ, m.DestPN
		e.DestNamplaIdx, e.DestNamplaName = m.DestNamplaIdx, m.DestNamplaName
		e.PortalSpeciesID = m.PortalSpeciesID
		e.PortalShipIdx, e.PortalShipName = m.PortalShipIdx, m.PortalShipName
	}

	if s, ok := d.shipActions[ord.ID]; ok {
		e.ProducingNamplaIdx, e.ProducingNamplaName = s.ProducingNamplaIdx, s.ProducingNamplaName
		e.ShipIdx, e.ShipName = s.ShipIdx, s.ShipName
		e.TargetSpeciesID = s.TargetSpeciesID
		e.X, e.Y, e.Z = s.X, s.Y, s.Z
		e.Amount = s.Amount
		if kind == "recycle" {
			e.TargetType = "ship"
		}
	}

	if sb, ok := d.shipBuilds[ord.ID]; ok {
		e.ProducingNamplaIdx, e.ProducingNamplaName = sb.ProducingNamplaIdx, sb.ProducingNamplaName
		e.TargetSpeciesID = sb.TargetSpeciesID
		e.ShipClass = sb.ShipClass
		e.Tonnage = sb.Tonnage
		e.SubLight = sb.SubLight
		e.ShipName = sb.ShipName
		e.TargetShipIdx = sb.TargetShipIdx
		e.SrcShipIdx, e.SrcShipName = sb.SrcShipIdx, sb.SrcShipName
		e.SrcNamplaIdx, e.SrcNamplaName = sb.SrcNamplaIdx, sb.SrcNamplaName
		e.Quantity = sb.Quantity
		e.Amount = sb.Amount
		if kind == "build" || kind == "ibuild" {
			e.TargetType = "ship"
		}
	}

	if it, ok := d.itemActions[ord.ID]; ok {
		e.ProducingNamplaIdx, e.ProducingNamplaName = it.ProducingNamplaIdx, it.ProducingNamplaName
		e.TargetSpeciesID = it.TargetSpeciesID
		e.Item = it.Item
		e.Quantity = it.Quantity
		e.SrcShipIdx, e.SrcShipName = it.SrcShipIdx, it.SrcShipName
		e.SrcNamplaIdx, e.SrcNamplaName = it.SrcNamplaIdx, it.SrcNamplaName
		e.DstShipIdx, e.DstShipName = it.DstShipIdx, it.DstShipName
		e.DstNamplaIdx, e.DstNamplaName = it.DstNamplaIdx, it.DstNamplaName
		if kind == "build" || kind == "ibuild" || kind == "recycle" {
			if it.Item != nil && strings.TrimSpace(*it.Item) != "" {
				e.TargetType = "item"
			} else if it.SrcShipIdx != nil || it.SrcShipName != nil {
				e.TargetType = "ship"
				e.ShipIdx = it.SrcShipIdx
				e.ShipName = it.SrcShipName
			}
		}
	}

	if col, ok := d.colonyActions[ord.ID]; ok {
		e.NamplaIdx, e.NamplaName = col.NamplaIdx, col.NamplaName
		if phase == OrderPhaseProduction {
			e.ProducingNamplaIdx, e.ProducingNamplaName = col.NamplaIdx, col.NamplaName
		}
		e.TargetNamplaIdx, e.TargetNamplaName = col.TargetNamplaIdx, col.TargetNamplaName
		e.ShipIdx, e.ShipName = col.ShipIdx, col.ShipName
		e.X, e.Y, e.Z, e.PN = col.X, col.Y, col.Z, col.PN
		e.PlanetName = col.PlanetName
		e.Amount = col.Amount
	}

	if tc, ok := d.techActions[ord.ID]; ok {
		e.ProducingNamplaIdx, e.ProducingNamplaName = tc.ProducingNamplaIdx, tc.ProducingNamplaName
		e.Tech = tc.Tech
		e.Amount = tc.Amount
		e.TargetSpeciesID = tc.TargetSpeciesID
	}

	if dip, ok := d.diplomacy[ord.ID]; ok {
		e.TargetSpeciesID = dip.TargetSpeciesID
		e.Amount = dip.Amount
		e.MessageText = dip.MessageText
	}

	return e
}

func loadSpeciesOrderSnapshot(ctx context.Context, gameID int64, asOfTurn int, species *models.Species) (speciesOrderSnapshot, error) {
	speciesFilter := []asOfFilter{{column: "species_id", value: species.ID}}
	ws, err := selectOneAsOf[models.WorldSpecies](ctx, tableWorldSpecies, gameID, asOfTurn, speciesFilter)
	if err != nil {
		if db.IsNotFound(err) {
			return speciesOrderSnapshot{}, ErrSpeciesNotFound
		}
		return speciesOrderSnapshot{}, fmt.Errorf("load world species for orders: %w", err)
	}

	techs, _, err := loadSpeciesTechLevelsAndDeltas(ctx, gameID, species.ID, asOfTurn)
	if err != nil {
		return speciesOrderSnapshot{}, err
	}

	poisonRows, err := selectAsOf[models.WorldSpeciesPoisonGas](ctx, tableWorldSpeciesPoisonGases, gameID, asOfTurn, speciesFilter)
	if err != nil {
		return speciesOrderSnapshot{}, fmt.Errorf("load poison gases for orders: %w", err)
	}
	poisonSet := make(map[int]bool, len(poisonRows))
	for _, g := range poisonRows {
		if g.Gas != 0 {
			poisonSet[g.Gas] = true
		}
	}

	homePlanet, err := selectOneAsOf[models.WorldPlanet](ctx, tableWorldPlanets, gameID, asOfTurn, []asOfFilter{
		{column: "x", value: ws.X},
		{column: "y", value: ws.Y},
		{column: "z", value: ws.Z},
		{column: "orbit", value: ws.PN},
	})
	if err != nil {
		return speciesOrderSnapshot{}, fmt.Errorf("load home planet for orders: %w", err)
	}

	namplaRows, err := selectAsOf[models.WorldNampla](ctx, tableWorldNamplas, gameID, asOfTurn, speciesFilter, "idx")
	if err != nil {
		return speciesOrderSnapshot{}, fmt.Errorf("load namplas for orders: %w", err)
	}
	namplaItemRows, err := selectAsOf[models.WorldNamplaItem](ctx, tableWorldNamplaItems, gameID, asOfTurn, speciesFilter)
	if err != nil {
		return speciesOrderSnapshot{}, fmt.Errorf("load nampla items for orders: %w", err)
	}
	itemsByNampla := make(map[int]map[string]int)
	for _, row := range namplaItemRows {
		if row.Quantity <= 0 || row.Item < 0 || row.Item >= len(enginemodel.ItemAbbr) {
			continue
		}
		if itemsByNampla[row.Idx] == nil {
			itemsByNampla[row.Idx] = make(map[string]int)
		}
		itemsByNampla[row.Idx][enginemodel.ItemAbbr[row.Item]] = row.Quantity
	}

	reportColonies, err := loadTurnReportColonies(ctx, gameID, species.ID, asOfTurn, ws, techs, homePlanet, poisonSet)
	if err != nil {
		return speciesOrderSnapshot{}, err
	}
	reportByIdx := make(map[int]TurnReportColony, len(reportColonies))
	for _, rc := range reportColonies {
		reportByIdx[rc.Idx] = rc
	}

	colonies := make([]OrderColonyContext, 0, len(namplaRows))
	colonyByIdx := make(map[int]OrderColonyContext, len(namplaRows))
	for _, n := range namplaRows {
		if n.PN == 99 {
			continue
		}
		rc := reportByIdx[n.Idx]
		isHome := n.Status&enginemodel.HomePlanet != 0 || n.Idx == 0
		isMining := n.Status&enginemodel.MiningColony != 0
		isResort := !isMining && n.Status&enginemodel.ResortColony != 0

		var maxSpend *int
		if !isMining && !isResort {
			if isHome {
				if ws.HPOriginalBase != 0 {
					capVal := 5 * rc.AvailableToSpend
					maxSpend = &capVal
				}
			} else {
				capVal := 2 * rc.AvailableToSpend
				maxSpend = &capVal
			}
		}

		items := itemsByNampla[n.Idx]
		if items == nil {
			items = map[string]int{}
		}

		col := OrderColonyContext{
			Idx:              n.Idx,
			Name:             n.Name,
			IsHomeworld:      isHome,
			IsMining:         isMining,
			IsResort:         isResort,
			IsBesieged:       n.SiegeEff != 0,
			IsPopulated:      n.Status&enginemodel.Populated != 0,
			X:                n.X,
			Y:                n.Y,
			Z:                n.Z,
			PN:               n.PN,
			PopUnits:         n.PopUnits,
			MIBase:           n.MIBase,
			MABase:           n.MABase,
			AvailableToSpend: rc.AvailableToSpend,
			MaxSpend:         maxSpend,
			Shipyards:        n.Shipyards,
			Items:            items,
		}
		colonies = append(colonies, col)
		colonyByIdx[col.Idx] = col
	}

	shipRows, err := selectAsOf[models.WorldShip](ctx, tableWorldShips, gameID, asOfTurn, speciesFilter, "idx")
	if err != nil {
		return speciesOrderSnapshot{}, fmt.Errorf("load ships for orders: %w", err)
	}
	shipItemRows, err := selectAsOf[models.WorldShipItem](ctx, tableWorldShipItems, gameID, asOfTurn, speciesFilter)
	if err != nil {
		return speciesOrderSnapshot{}, fmt.Errorf("load ship items for orders: %w", err)
	}
	itemsByShip := make(map[int]map[string]int)
	for _, row := range shipItemRows {
		if row.Quantity <= 0 || row.Item < 0 || row.Item >= len(enginemodel.ItemAbbr) {
			continue
		}
		if itemsByShip[row.Idx] == nil {
			itemsByShip[row.Idx] = make(map[string]int)
		}
		itemsByShip[row.Idx][enginemodel.ItemAbbr[row.Item]] = row.Quantity
	}

	ships := make([]OrderShipContext, 0, len(shipRows))
	shipByIdx := make(map[int]OrderShipContext, len(shipRows))
	shipByName := make(map[string]OrderShipContext, len(shipRows))
	for _, sh := range shipRows {
		if sh.PN == 99 {
			continue
		}
		classCode := "TR"
		if sh.Class >= 0 && sh.Class < len(enginemodel.ShipAbbr) {
			classCode = enginemodel.ShipAbbr[sh.Class]
		}
		items := itemsByShip[sh.Idx]
		if items == nil {
			items = map[string]int{}
		}
		ctxShip := OrderShipContext{
			Idx:           sh.Idx,
			Name:          sh.Name,
			ClassCode:     classCode,
			Tonnage:       sh.Tonnage,
			SubLight:      sh.ShipType == enginemodel.SubLight,
			IsStarbase:    sh.ShipType == enginemodel.Starbase || sh.Class == enginemodel.BA,
			ShipRef:       formatWorldShipRef(sh),
			X:             sh.X,
			Y:             sh.Y,
			Z:             sh.Z,
			PN:            sh.PN,
			StatusCode:    sh.Status,
			StatusLabel:   shipStatusLabel(sh.Status),
			Age:           sh.Age,
			RemainingCost: sh.RemainingCost,
			Items:         items,
		}
		ships = append(ships, ctxShip)
		shipByIdx[ctxShip.Idx] = ctxShip
		shipByName[strings.ToUpper(ctxShip.Name)] = ctxShip
	}

	visitedSystems, err := loadSpeciesVisitedSystems(ctx, gameID, species.ID, asOfTurn)
	if err != nil {
		return speciesOrderSnapshot{}, err
	}

	knownSpecies, knownByID, err := loadKnownSpeciesForOrders(ctx, gameID, species.ID, asOfTurn)
	if err != nil {
		return speciesOrderSnapshot{}, err
	}

	speciesNo := 0
	if species.SpeciesNo != nil {
		speciesNo = *species.SpeciesNo
	}

	spCtx := OrderSpeciesContext{
		SpeciesID:        species.ID,
		SpeciesNo:        speciesNo,
		Name:             ws.Name,
		GovtName:         ws.GovtName,
		GovtType:         ws.GovtType,
		EconUnits:        ws.EconUnits,
		FleetCost:        ws.FleetCost,
		FleetPercentCost: ws.FleetPercentCost,
		HPOriginalBase:   ws.HPOriginalBase,
		AutoOrders:       ws.AutoOrders != 0,
		Techs:            techs,
	}

	return speciesOrderSnapshot{
		species:        spCtx,
		colonies:       colonies,
		colonyByIdx:    colonyByIdx,
		ships:          ships,
		shipByIdx:      shipByIdx,
		shipByName:     shipByName,
		visitedSystems: visitedSystems,
		knownSpecies:   knownSpecies,
		knownByID:      knownByID,
		catalog:        buildOrderCatalog(techs),
	}, nil
}

func loadSpeciesVisitedSystems(ctx context.Context, gameID, speciesID int64, asOfTurn int) ([]OrderVisitedSystem, error) {
	visits, err := db.Table("knowledge_system_visits").
		WhereEq("game_id", gameID).
		WhereEq("species_id", speciesID).
		Where("turn_no", "<=", asOfTurn).
		OrderBy("x").
		OrderBy("y").
		OrderBy("z").
		Get[models.KnowledgeSystemVisit](ctx)
	if err != nil {
		return nil, fmt.Errorf("load visited systems: %w", err)
	}
	if len(visits) == 0 {
		return []OrderVisitedSystem{}, nil
	}

	systems, err := db.Table("world_systems").
		WhereEq("game_id", gameID).
		Get[models.WorldSystem](ctx)
	if err != nil {
		return nil, fmt.Errorf("load systems for visited lookup: %w", err)
	}
	sysByCoord := make(map[systemCoord]models.WorldSystem, len(systems))
	for _, s := range systems {
		sysByCoord[systemCoord{x: s.X, y: s.Y, z: s.Z}] = s
	}

	// Only reveal worm_here when the species actually scanned the system.
	scanRows, err := db.Table("knowledge_system_scans").
		WhereEq("game_id", gameID).
		WhereEq("species_id", speciesID).
		Where("turn_no", "<=", asOfTurn).
		Get[knowledgeSystemScanRow](ctx)
	if err != nil {
		return nil, fmt.Errorf("load scanned systems for wormhole check: %w", err)
	}
	wormKnown := make(map[systemCoord]bool, len(scanRows))
	for _, s := range scanRows {
		if s.WormHere != 0 {
			wormKnown[systemCoord{x: s.X, y: s.Y, z: s.Z}] = true
		}
	}

	out := make([]OrderVisitedSystem, 0, len(visits))
	for _, v := range visits {
		coord := systemCoord{x: v.X, y: v.Y, z: v.Z}
		sys := sysByCoord[coord]
		out = append(out, OrderVisitedSystem{
			X:        v.X,
			Y:        v.Y,
			Z:        v.Z,
			StarCode: formatStarCode(sys.StarType, sys.Color, sys.Size),
			WormHere: wormKnown[coord],
		})
	}
	return out, nil
}

func loadKnownSpeciesForOrders(ctx context.Context, gameID, speciesID int64, asOfTurn int) ([]OrderKnownSpecies, map[int64]OrderKnownSpecies, error) {
	contacts, err := db.Table("knowledge_species_contacts").
		WhereEq("game_id", gameID).
		WhereEq("species_id", speciesID).
		Where("turn_no", "<=", asOfTurn).
		OrderBy("contact_id").
		Get[models.KnowledgeSpeciesContact](ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("load species contacts: %w", err)
	}
	if len(contacts) == 0 {
		return []OrderKnownSpecies{}, map[int64]OrderKnownSpecies{}, nil
	}

	speciesFilter := []asOfFilter{{column: "species_id", value: speciesID}}
	allies, err := selectAsOf[models.WorldSpeciesAlly](ctx, tableWorldSpeciesAllies, gameID, asOfTurn, speciesFilter)
	if err != nil {
		return nil, nil, fmt.Errorf("load species allies: %w", err)
	}
	allySet := make(map[int64]bool, len(allies))
	for _, a := range allies {
		if a.IsActive {
			allySet[a.AllyID] = true
		}
	}

	enemies, err := selectAsOf[models.WorldSpeciesEnemy](ctx, tableWorldSpeciesEnemies, gameID, asOfTurn, speciesFilter)
	if err != nil {
		return nil, nil, fmt.Errorf("load species enemies: %w", err)
	}
	enemySet := make(map[int64]bool, len(enemies))
	for _, e := range enemies {
		if e.IsActive {
			enemySet[e.EnemyID] = true
		}
	}

	spAnchors, err := model.Query[models.Species]().WhereEq("game_id", gameID).Get(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("load species anchors: %w", err)
	}
	spNoByID := make(map[int64]int, len(spAnchors))
	for _, sp := range spAnchors {
		if sp.SpeciesNo != nil {
			spNoByID[sp.ID] = *sp.SpeciesNo
		}
	}

	wsRows, err := selectAsOf[models.WorldSpecies](ctx, tableWorldSpecies, gameID, asOfTurn, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("load world species names: %w", err)
	}
	wsByID := make(map[int64]models.WorldSpecies, len(wsRows))
	for _, ws := range wsRows {
		wsByID[ws.SpeciesID] = ws
	}

	// Only expose starbases of species that declared us an ally (for PJUMP).
	reverseAllies, err := selectAsOf[models.WorldSpeciesAlly](ctx, tableWorldSpeciesAllies, gameID, asOfTurn, []asOfFilter{
		{column: "ally_id", value: speciesID},
	})
	if err != nil {
		return nil, nil, fmt.Errorf("load reverse allies: %w", err)
	}
	mutualPortalSpecies := make(map[int64]bool, len(reverseAllies))
	for _, ra := range reverseAllies {
		if ra.IsActive {
			mutualPortalSpecies[ra.SpeciesID] = true
		}
	}

	starbasesBySpecies := make(map[int64][]OrderKnownStarbase)
	if len(mutualPortalSpecies) > 0 {
		allShips, err := selectAsOf[models.WorldShip](ctx, tableWorldShips, gameID, asOfTurn, nil, "idx")
		if err != nil {
			return nil, nil, fmt.Errorf("load allied starbases: %w", err)
		}
		for _, sh := range allShips {
			if sh.PN == 99 || !mutualPortalSpecies[sh.SpeciesID] {
				continue
			}
			if sh.ShipType != enginemodel.Starbase && sh.Class != enginemodel.BA {
				continue
			}
			starbasesBySpecies[sh.SpeciesID] = append(starbasesBySpecies[sh.SpeciesID], OrderKnownStarbase{
				Idx:     sh.Idx,
				Name:    sh.Name,
				ShipRef: formatWorldShipRef(sh),
				X:       sh.X,
				Y:       sh.Y,
				Z:       sh.Z,
			})
		}
	}

	out := make([]OrderKnownSpecies, 0, len(contacts))
	byID := make(map[int64]OrderKnownSpecies, len(contacts))
	for _, c := range contacts {
		if c.ContactID == speciesID {
			continue
		}
		rel := "neutral"
		if allySet[c.ContactID] {
			rel = "ally"
		} else if enemySet[c.ContactID] {
			rel = "enemy"
		}
		starbases := starbasesBySpecies[c.ContactID]
		if starbases == nil {
			starbases = []OrderKnownStarbase{}
		}
		item := OrderKnownSpecies{
			SpeciesID: c.ContactID,
			SpeciesNo: spNoByID[c.ContactID],
			Name:      wsByID[c.ContactID].Name,
			Relation:  rel,
			Starbases: starbases,
		}
		out = append(out, item)
		byID[c.ContactID] = item
	}

	return out, byID, nil
}

var shipClassNames = [18]string{
	"Picketboat",
	"Corvette",
	"Escort",
	"Frigate",
	"Destroyer",
	"Light Cruiser",
	"Strike Cruiser",
	"Heavy Cruiser",
	"Command Cruiser",
	"Battlecruiser",
	"Battleship",
	"Dreadnought",
	"Superdreadnought",
	"Battlemoon",
	"Battleworld",
	"Battlering",
	"Starbase",
	"Transport",
}

var techCodes = [6]string{"MI", "MA", "ML", "GV", "LS", "BI"}

func buildOrderCatalog(techs SpeciesTechLevels) OrderCatalog {
	techVals := [6]int{techs.MI, techs.MA, techs.ML, techs.GV, techs.LS, techs.BI}
	items := make([]OrderItemSpec, 0, enginemodel.MaxItems)
	for i := range enginemodel.MaxItems {
		code := enginemodel.ItemAbbr[i]
		if strings.HasPrefix(code, "X") {
			continue
		}
		crit := enginemodel.ItemCriticalTech[i]
		techCode := ""
		techLevel := 0
		if crit >= 0 && crit < len(techCodes) {
			techCode = techCodes[crit]
			techLevel = techVals[crit]
		}
		req := enginemodel.ItemTechRequirement[i]
		cost := enginemodel.ItemCost[i]
		if i == enginemodel.TP && techLevel > 0 {
			cost /= techLevel
		}
		buildable := i != enginemodel.RM
		unlocked := buildable && techLevel >= req
		items = append(items, OrderItemSpec{
			Code:          code,
			Name:          enginemodel.ItemName[i],
			Cost:          cost,
			CarryCapacity: enginemodel.ItemCarryCapacity[i],
			TechCode:      techCode,
			TechReq:       req,
			Buildable:     buildable,
			Unlocked:      unlocked,
		})
	}

	maxTonnage := techs.MA / 2
	shipClasses := make([]OrderShipClassSpec, 0, len(enginemodel.ShipAbbr))
	for i, code := range enginemodel.ShipAbbr {
		isTR := i == enginemodel.TR
		isBA := i == enginemodel.BA
		baseTonnage := enginemodel.ShipTonnage[i]
		baseCost := enginemodel.ShipCost[i]
		subCost := (3 * baseCost) / 4
		if isBA {
			subCost = baseCost
		}
		withinTonnage := baseTonnage <= maxTonnage
		shipClasses = append(shipClasses, OrderShipClassSpec{
			Code:             code,
			Name:             shipClassNames[i],
			BaseTonnage:      baseTonnage,
			BaseCost:         baseCost,
			SubLightCost:     subCost,
			VariableTonnage:  isTR,
			IsStarbase:       isBA,
			MaxTonnage:       maxTonnage,
			UnlockedFTL:      !isBA && withinTonnage && techs.GV >= 1,
			UnlockedSubLight: withinTonnage,
		})
	}

	return OrderCatalog{
		Items:       items,
		ShipClasses: shipClasses,
	}
}

func ComputeJumpMishapPercent(fromX, fromY, fromZ, toX, toY, toZ, gv, shipAge int) (float64, int) {
	dx := toX - fromX
	dy := toY - fromY
	dz := toZ - fromZ
	distSq := dx*dx + dy*dy + dz*dz
	dist := math.Sqrt(float64(distSq))

	chance := 10000
	if gv > 0 {
		chance = (100 * distSq) / gv
	}
	if shipAge > 0 && chance < 10000 {
		success := 10000 - chance
		success -= (2 * shipAge * success) / 100
		chance = 10000 - success
	}
	if chance > 10000 {
		chance = 10000
	}
	if chance < 0 {
		chance = 0
	}
	return dist, chance
}

func shipStatusLabel(status int) string {
	switch status {
	case enginemodel.UnderConstruction:
		return "under_construction"
	case enginemodel.OnSurface:
		return "on_surface"
	case enginemodel.InOrbit:
		return "in_orbit"
	case enginemodel.InDeepSpace:
		return "in_deep_space"
	case enginemodel.JumpedInCombat:
		return "jumped_in_combat"
	case enginemodel.ForcedJump:
		return "forced_jump"
	default:
		return "unknown"
	}
}

func isItemTarget(e OrderEntry) bool {
	if strings.EqualFold(e.TargetType, "item") {
		return true
	}
	if strings.EqualFold(e.TargetType, "ship") {
		return false
	}
	return e.Item != nil && strings.TrimSpace(*e.Item) != ""
}

func derefInt(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

func coalesceIntPtr(a, b *int) *int {
	if a != nil {
		return a
	}
	return b
}

func coalesceStrPtr(a, b *string) *string {
	if a != nil && strings.TrimSpace(*a) != "" {
		return a
	}
	return b
}

func trimPtr(p *string) *string {
	if p == nil {
		return nil
	}
	s := strings.TrimSpace(*p)
	if s == "" {
		return nil
	}
	return &s
}

func upperPtr(p *string) *string {
	if p == nil {
		return nil
	}
	s := strings.ToUpper(strings.TrimSpace(*p))
	if s == "" {
		return nil
	}
	return &s
}
