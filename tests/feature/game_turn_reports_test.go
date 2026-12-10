package feature_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTurnReportAuthorizationAndVisibility(t *testing.T) {
	client := tests.New(t)
	gm := client.Create(factories.User.State(factories.GameMaster))
	otherGM := client.Create(factories.User.State(factories.GameMaster))
	player1 := client.Create(factories.User.State(factories.Player))
	player2 := client.Create(factories.User.State(factories.Player))
	game := createGameWithMaster(t, client, gm)

	for _, u := range []models.User{player1, player2} {
		membership := models.GameUser{GameID: game.ID, UserID: u.ID, Role: models.GameRolePlayer}
		if err := model.Create(client.Context(), &membership); err != nil {
			t.Fatal(err)
		}
	}

	// Generate and commit galaxy.
	client.ActingAs(&gm).
		Post(client.Route("games.galaxy.store", "game", &game), url.Values{
			"seed":             {"197721"},
			"galaxy_radius":    {"16"},
			"star_count":       {"48"},
			"species_capacity": {"8"},
			"species_radius":   {"6"},
		}).
		AssertRedirect(client.Route("games.galaxy.show", "game", &game))

	client.ActingAs(&gm).
		Post(client.Route("games.galaxy.commit", "game", &game), nil).
		AssertRedirect(client.Route("games.galaxy.show", "game", &game))

	speciesList, err := model.Query[models.Species]().
		WhereEq("game_id", game.ID).
		OrderBy("species_no").
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	sp1 := speciesList[0]
	sp2 := speciesList[1]

	homeSystems, err := db.Table("world_systems").
		WhereEq("game_id", game.ID).
		WhereEq("home_system", 1).
		OrderBy("x").
		OrderBy("y").
		OrderBy("z").
		Get[models.WorldSystem](client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Assign both players.
	client.ActingAs(&gm).
		Post(client.Route("games.species.assignment.store", "game", &game, "species", &sp1), url.Values{
			"user_id": {strconv.FormatInt(player1.ID, 10)},
			"x":       {strconv.Itoa(homeSystems[0].X)},
			"y":       {strconv.Itoa(homeSystems[0].Y)},
			"z":       {strconv.Itoa(homeSystems[0].Z)},
			"seed":    {"424242"},
		}).
		AssertRedirect(client.Route("games.species.index", "game", &game))

	client.ActingAs(&gm).
		Post(client.Route("games.species.assignment.store", "game", &game, "species", &sp2), url.Values{
			"user_id": {strconv.FormatInt(player2.ID, 10)},
			"x":       {strconv.Itoa(homeSystems[1].X)},
			"y":       {strconv.Itoa(homeSystems[1].Y)},
			"z":       {strconv.Itoa(homeSystems[1].Z)},
			"seed":    {"525252"},
		}).
		AssertRedirect(client.Route("games.species.index", "game", &game))

	// Player 1 customizes their species.
	client.ActingAs(&player1).
		Patch(client.Route("games.species.update", "game", &game, "species", &sp1), url.Values{
			"name":           {"Alderaan"},
			"govt_name":      {"His Majesty"},
			"govt_type":      {"Degenerated Monarchy"},
			"homeworld_name": {"Optimus"},
			"ml":             {"10"},
			"gv":             {"1"},
			"ls":             {"1"},
			"bi":             {"3"},
		}).
		AssertRedirect(client.Route("games.species.edit", "game", &game, "species", &sp1))

	reportPath1 := client.Route("games.turns.reports.show", "game", &game, "turnNo", 0, "species", &sp1)

	// Before turn reports are generated:
	client.Get(reportPath1).AssertRedirect("/login")
	client.ActingAs(&gm).Get(reportPath1).AssertNotFound()
	client.ActingAs(&player1).Get(reportPath1).AssertForbidden()
	client.ActingAs(&player2).Get(reportPath1).AssertNotFound()
	client.ActingAs(&otherGM).Get(reportPath1).AssertNotFound()

	// Lock Turn 0 and run every stage through Generate Turn Reports.
	turnsPath := client.Route("games.turns.show", "game", &game)
	client.ActingAs(&gm).Post(client.Route("games.turns.lock.store", "game", &game), nil).AssertRedirect(turnsPath)
	for range models.TurnStages {
		client.ActingAs(&gm).Post(client.Route("games.turns.stages.store", "game", &game), nil).AssertRedirect(turnsPath)
	}

	// After reports are generated (during GM review, before Approve & Release):
	// GM can review the report; players still cannot.
	client.ActingAs(&gm).
		Get(reportPath1).
		AssertOK().
		AssertInertia("Games/TurnReport").
		AssertProp("canManage", true)
	client.ActingAs(&player1).Get(reportPath1).AssertForbidden()
	client.ActingAs(&player2).Get(reportPath1).AssertNotFound()

	// Verify report payload and legacy text directly via action.
	turnZero, err := actions.FindTurnByNo(client.Context(), game.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	reloadedSp1, err := model.Find[models.Species](client.Context(), sp1.ID)
	if err != nil {
		t.Fatal(err)
	}
	report, err := actions.LoadTurnReport(client.Context(), &game, &turnZero, &reloadedSp1)
	if err != nil {
		t.Fatalf("load turn report: %v", err)
	}

	if report.Species.Name != "Alderaan" || report.Species.GovtName != "His Majesty" || report.Species.GovtType != "Degenerated Monarchy" {
		t.Fatalf("unexpected species status: %+v", report.Species)
	}
	if report.Species.Techs.MI != 10 || report.Species.Techs.MA != 10 || report.Species.Techs.ML != 10 || report.Species.Techs.GV != 1 || report.Species.Techs.LS != 1 || report.Species.Techs.BI != 3 {
		t.Fatalf("unexpected tech levels: %+v", report.Species.Techs)
	}
	if report.Species.TechDeltas != (actions.SpeciesTechLevels{}) {
		t.Fatalf("expected zero tech deltas on turn 0, got %+v", report.Species.TechDeltas)
	}
	if len(report.SystemScans) != 1 || !report.SystemScans[0].IsHomeSystem {
		t.Fatalf("expected 1 home system scan, got %+v", report.SystemScans)
	}
	if len(report.Colonies) != 1 || !report.Colonies[0].IsHomeworld || report.Colonies[0].Name != "Optimus" {
		t.Fatalf("expected homeworld Optimus, got %+v", report.Colonies)
	}

	homeColony := report.Colonies[0]
	if homeColony.LSN != 0 || homeColony.ProductionPenalty != 0 || homeColony.PopUnits != 1500 || homeColony.Shipyards != 1 {
		t.Fatalf("unexpected home colony stats: %+v", homeColony)
	}
	expectedRaw := (10 * homeColony.MIBase * homeColony.MITech) / homeColony.MiningDifficulty
	expectedCap := (homeColony.MABase * homeColony.MATech) / 10
	if homeColony.RawMaterialUnits != expectedRaw || homeColony.ProductionCapacity != expectedCap {
		t.Fatalf("expected raw=%d cap=%d, got raw=%d cap=%d", expectedRaw, expectedCap, homeColony.RawMaterialUnits, homeColony.ProductionCapacity)
	}
	if homeColony.AvailableToSpend != min(expectedRaw, expectedCap) {
		t.Fatalf("expected available_to_spend=%d, got %d", min(expectedRaw, expectedCap), homeColony.AvailableToSpend)
	}

	for _, expected := range []string{
		"Scan of home star system for SP Alderaan:",
		"SPECIES STATUS",
		"START OF TURN 0",
		"Species name: Alderaan",
		"HOME PLANET: PL Optimus",
	} {
		if !strings.Contains(report.LegacyText, expected) {
			t.Errorf("expected legacy report to contain %q", expected)
		}
	}
	if strings.Contains(report.LegacyText, "ORDER SECTION.") {
		t.Errorf("expected stored report to omit legacy order template")
	}

	// Approve & Release Turn 1 -> player 1 can now view their own Turn 0 report; player 2 still cannot.
	client.ActingAs(&gm).Post(client.Route("games.turns.release.store", "game", &game), nil).AssertRedirect(turnsPath)

	client.ActingAs(&player1).
		Get(reportPath1).
		AssertOK().
		AssertInertia("Games/TurnReport").
		AssertProp("canManage", false)
	client.ActingAs(&player2).Get(reportPath1).AssertNotFound()
	client.ActingAs(&gm).Get(reportPath1).AssertOK()

	// Process Turn 1 through every stage and verify world state carried forward for Turn 1 reports.
	client.ActingAs(&gm).Post(client.Route("games.turns.lock.store", "game", &game), nil).AssertRedirect(turnsPath)
	for range models.TurnStages {
		client.ActingAs(&gm).Post(client.Route("games.turns.stages.store", "game", &game), nil).AssertRedirect(turnsPath)
	}

	workflow, err := actions.LoadTurnWorkflowState(client.Context(), &game)
	if err != nil {
		t.Fatalf("load turn 1 workflow state: %v", err)
	}
	if len(workflow.ReportSpecies) != 2 {
		t.Fatalf("expected 2 reportable species on Turn 1, got %d", len(workflow.ReportSpecies))
	}
	if len(workflow.ReleasedReportSpecies) != 2 {
		t.Fatalf("expected 2 released report species for Turn 0, got %d", len(workflow.ReleasedReportSpecies))
	}

	turn1ReportPath := client.Route("games.turns.reports.show", "game", &game, "turnNo", 1, "species", &sp1)
	client.ActingAs(&gm).Get(turn1ReportPath).AssertOK().AssertInertia("Games/TurnReport")
	client.ActingAs(&player1).Get(turn1ReportPath).AssertForbidden()

	// Simulate a Turn 1 tech increase (+1 ML) and verify temporal history and delta reporting.
	if err := db.Table("world_species_techs").Insert(client.Context(), db.Values{
		"game_id":    game.ID,
		"species_id": sp1.ID,
		"tech":       models.TechML,
		"turn_no":    1,
		"level":      11,
		"init_level": 10,
		"knowledge":  0,
		"eps":        0,
	}); err != nil {
		t.Fatal(err)
	}

	// Release Turn 2 -> Player 1 can now view Turn 1 report.
	client.ActingAs(&gm).Post(client.Route("games.turns.release.store", "game", &game), nil).AssertRedirect(turnsPath)
	client.ActingAs(&player1).Get(turn1ReportPath).AssertOK().AssertInertia("Games/TurnReport")

	// Verify temporal history: Turn 0 keeps its original tech levels with zero deltas,
	// while Turn 1 records the +1 ML delta.
	turnZeroAfter, err := actions.FindTurnByNo(client.Context(), game.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	report0After, err := actions.LoadTurnReport(client.Context(), &game, &turnZeroAfter, &reloadedSp1)
	if err != nil {
		t.Fatal(err)
	}
	if report0After.Species.Techs != report.Species.Techs {
		t.Fatalf("expected Turn 0 tech history to remain unchanged: got %+v, want %+v", report0After.Species.Techs, report.Species.Techs)
	}
	if report0After.Species.TechDeltas != (actions.SpeciesTechLevels{}) {
		t.Fatalf("expected Turn 0 tech deltas to remain zero, got %+v", report0After.Species.TechDeltas)
	}

	turnOneAfter, err := actions.FindTurnByNo(client.Context(), game.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	report1After, err := actions.LoadTurnReport(client.Context(), &game, &turnOneAfter, &reloadedSp1)
	if err != nil {
		t.Fatal(err)
	}
	if report1After.Species.Techs.ML != 11 || report1After.Species.TechDeltas.ML != 1 {
		t.Fatalf("expected Turn 1 ML=11 (+1), got level=%d delta=%d", report1After.Species.Techs.ML, report1After.Species.TechDeltas.ML)
	}
	if report1After.Species.TechDeltas.MI != 0 || report1After.Species.TechDeltas.MA != 0 || report1After.Species.TechDeltas.GV != 0 || report1After.Species.TechDeltas.LS != 0 || report1After.Species.TechDeltas.BI != 0 {
		t.Fatalf("expected other Turn 1 tech deltas to be zero, got %+v", report1After.Species.TechDeltas)
	}

	// Player turn history lists released turns with the most recent turn first.
	history, err := actions.LoadPlayerTurnHistory(client.Context(), &game, &reloadedSp1)
	if err != nil {
		t.Fatalf("load player turn history: %v", err)
	}
	if len(history) != 2 {
		t.Fatalf("expected 2 historical turn reports, got %d", len(history))
	}
	if history[0].TurnNo != 1 || history[1].TurnNo != 0 {
		t.Fatalf("expected turns [1, 0], got [%d, %d]", history[0].TurnNo, history[1].TurnNo)
	}
	if history[0].Population != 1500 || history[0].ProductionCapacity != expectedCap || history[0].NumShips != 0 || history[0].FleetCost != 0 {
		t.Fatalf("unexpected turn 1 history summary: %+v", history[0])
	}

	client.ActingAs(&player1).
		Get(client.Route("games.show", "game", &game)).
		AssertOK().
		AssertInertia("Games/Show")
}

func TestComputeLSNMatchesLegacyMockupExamples(t *testing.T) {
	// From mockups/example-turn-report-sp01-turn-0.txt (Alderaan):
	// Homeworld (orbit 3): Temp=14, Press=11, Req 5%-22% O2 (gas 7)
	// Poisonous: H2(1), NH3(4), HCl(8), F2(10), SO2(12), H2S(13)
	poison := map[int]bool{1: true, 4: true, 8: true, 10: true, 12: true, 13: true}

	cases := []struct {
		name  string
		temp  int
		press int
		gases []actions.TurnReportPlanetGas
		want  int
	}{
		{
			name:  "orbit 1 no atmosphere",
			temp:  29,
			press: 0,
			gases: nil,
			want:  81,
		},
		{
			name:  "orbit 2 no atmosphere",
			temp:  27,
			press: 0,
			gases: nil,
			want:  75,
		},
		{
			name:  "orbit 3 homeworld",
			temp:  14,
			press: 11,
			gases: []actions.TurnReportPlanetGas{
				{Gas: 5, Percent: 89},
				{Gas: 7, Percent: 11},
			},
			want: 0,
		},
		{
			name:  "orbit 4 two poisons with valid O2",
			temp:  12,
			press: 13,
			gases: []actions.TurnReportPlanetGas{
				{Gas: 4, Percent: 45},
				{Gas: 7, Percent: 22},
				{Gas: 8, Percent: 33},
			},
			want: 18,
		},
		{
			name:  "orbit 5 neutral gases missing O2",
			temp:  6,
			press: 14,
			gases: []actions.TurnReportPlanetGas{
				{Gas: 2, Percent: 67},
				{Gas: 3, Percent: 33},
			},
			want: 36,
		},
		{
			name:  "orbit 6 one poison missing O2",
			temp:  4,
			press: 12,
			gases: []actions.TurnReportPlanetGas{
				{Gas: 4, Percent: 60},
				{Gas: 5, Percent: 40},
			},
			want: 39,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := actions.ComputeLSN(14, 11, 7, 5, 22, poison, tc.temp, tc.press, tc.gases)
			if got != tc.want {
				t.Fatalf("ComputeLSN() = %d, want %d", got, tc.want)
			}
		})
	}
}
