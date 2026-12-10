package actions

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
)

type datedTable struct {
	name string
	key  []string // entity primary-key columns excluding turn_no; always starts with game_id
}

type asOfFilter struct {
	column string
	value  any
}

var (
	tableWorldGalaxies            = datedTable{name: "world_galaxies", key: []string{"game_id"}}
	tableWorldPlanets             = datedTable{name: "world_planets", key: []string{"game_id", "x", "y", "z", "orbit"}}
	tableWorldPlanetGases         = datedTable{name: "world_planet_gases", key: []string{"game_id", "x", "y", "z", "orbit", "slot"}}
	tableWorldSpecies             = datedTable{name: "world_species", key: []string{"game_id", "species_id"}}
	tableWorldSpeciesNeutralGases = datedTable{name: "world_species_neutral_gases", key: []string{"game_id", "species_id", "slot"}}
	tableWorldSpeciesPoisonGases  = datedTable{name: "world_species_poison_gases", key: []string{"game_id", "species_id", "slot"}}
	tableWorldSpeciesTechs        = datedTable{name: "world_species_techs", key: []string{"game_id", "species_id", "tech"}}
	tableWorldSpeciesAllies       = datedTable{name: "world_species_allies", key: []string{"game_id", "species_id", "ally_id"}}
	tableWorldSpeciesEnemies      = datedTable{name: "world_species_enemies", key: []string{"game_id", "species_id", "enemy_id"}}
	tableWorldNamplas             = datedTable{name: "world_namplas", key: []string{"game_id", "species_id", "idx"}}
	tableWorldNamplaItems         = datedTable{name: "world_nampla_items", key: []string{"game_id", "species_id", "idx", "item"}}
	tableWorldShips               = datedTable{name: "world_ships", key: []string{"game_id", "species_id", "idx"}}
	tableWorldShipItems           = datedTable{name: "world_ship_items", key: []string{"game_id", "species_id", "idx", "item"}}
)

// storeTurnTables lists every turn-scoped table owned by WorldStore.
// Other knowledge tables (scans, wormhole destinations, alien sightings,
// telescope notices, received messages) are not owned by the engine yet.
var storeTurnTables = []string{
	"world_galaxies",
	"world_planets",
	"world_planet_gases",
	"world_species",
	"world_species_neutral_gases",
	"world_species_poison_gases",
	"world_species_techs",
	"world_species_allies",
	"world_species_enemies",
	"world_namplas",
	"world_nampla_items",
	"world_ships",
	"world_ship_items",
	"world_species_logs",
	"world_messages",
	"world_transactions",
	"world_locations",
	"world_reports",
	"knowledge_system_visits",
	"knowledge_species_contacts",
}

func (t datedTable) asOfQuery(filters []asOfFilter, orderBy ...string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "SELECT cur.* FROM %s cur WHERE cur.game_id = ?", t.name)
	for _, f := range filters {
		fmt.Fprintf(&b, " AND cur.%s = ?", f.column)
	}
	fmt.Fprintf(&b, " AND cur.turn_no = (SELECT MAX(prev.turn_no) FROM %s prev WHERE ", t.name)
	for i, col := range t.key {
		if i > 0 {
			b.WriteString(" AND ")
		}
		fmt.Fprintf(&b, "prev.%s = cur.%s", col, col)
	}
	b.WriteString(" AND prev.turn_no <= ?)")
	if len(orderBy) > 0 {
		b.WriteString(" ORDER BY ")
		for i, col := range orderBy {
			if i > 0 {
				b.WriteString(", ")
			}
			fmt.Fprintf(&b, "cur.%s", col)
		}
	}
	return b.String()
}

func (t datedTable) asOfArgs(gameID int64, turnNo int, filters []asOfFilter) []any {
	args := make([]any, 0, len(filters)+2)
	args = append(args, gameID)
	for _, f := range filters {
		args = append(args, f.value)
	}
	args = append(args, turnNo)
	return args
}

func selectAsOf[T any](ctx context.Context, table datedTable, gameID int64, turnNo int, filters []asOfFilter, orderBy ...string) ([]T, error) {
	query := table.asOfQuery(filters, orderBy...)
	args := table.asOfArgs(gameID, turnNo, filters)
	return db.Select[T](ctx, query, args...)
}

func selectOneAsOf[T any](ctx context.Context, table datedTable, gameID int64, turnNo int, filters []asOfFilter) (T, error) {
	query := table.asOfQuery(filters)
	args := table.asOfArgs(gameID, turnNo, filters)
	return db.SelectOne[T](ctx, query, args...)
}

func deleteStoreTurnRows(ctx context.Context, gameID int64, turnNo int) error {
	for _, table := range storeTurnTables {
		if _, err := db.Exec(ctx, "DELETE FROM "+table+" WHERE game_id = ? AND turn_no = ?", gameID, turnNo); err != nil {
			return fmt.Errorf("delete %s for game %d turn %d: %w", table, gameID, turnNo, err)
		}
	}
	return nil
}
