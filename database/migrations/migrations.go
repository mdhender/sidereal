package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_04_000001_add_role_to_users_table", Run: addRoleToUsersTable},
	{Name: "2026_12_04_000002_create_invitations_table", Run: createInvitationsTable},
	{Name: "2026_12_04_000003_create_games_table", Run: createGamesTable},
	{Name: "2026_12_04_000004_create_game_users_table", Run: createGameUsersTable},
	{Name: "2026_12_04_000005_add_engine_config_to_games_table", Run: addEngineConfigToGamesTable},
	{Name: "2026_12_04_000006_create_turns_and_species_tables", Run: createTurnsAndSpeciesTables},
	{Name: "2026_12_04_000007_create_orders_tables", Run: createOrdersTables},
	{Name: "2026_12_04_000008_create_turn_runs_and_corrections_tables", Run: createTurnRunsAndCorrectionsTables},
	{Name: "2026_12_04_000009_create_world_tables", Run: createWorldTables},
	{Name: "2026_12_04_000010_create_knowledge_tables", Run: createKnowledgeTables},
	{Name: "2026_12_04_000011_add_galaxy_committed_at_to_games_table", Run: addGalaxyCommittedAtToGamesTable},
	{Name: "2026_12_09_000012_add_species_radius_to_games_table", Run: addSpeciesRadiusToGamesTable},
	{Name: "2026_12_29_000013_repair_schema_from_edited_migrations", Run: repairSchemaFromEditedMigrations},
}
