import type { OrderSubmissionStatus } from './orders';

export * from './orders';

export type Role = 'admin' | 'game_master' | 'player';

export type GameStatus = 'active' | 'archived';

export type GameRole = 'game_master' | 'player';

export type User = {
    id: number;
    name: string;
    email: string;
    role: Role;
    email_verified_at: string | null;
    created_at: string;
    updated_at: string;
};

export type Invitation = {
    id: number;
    email: string;
    role: Role;
    invited_by: number;
    expires_at: string;
    accepted_at: string | null;
    created_at: string;
    updated_at: string;
    inviter?: User | null;
};

export type Game = {
    id: number;
    name: string;
    description: string | null;
    status: GameStatus;
    seed: string | null;
    species_capacity: number;
    species_radius: number;
    galaxy_radius: number;
    star_count: number;
    turn_schedule: string | null;
    galaxy_committed_at: string | null;
    launched_at: string | null;
    created_by: number;
    created_at: string;
    updated_at: string;
    creator?: User | null;
};

export type GalaxyWorkflowState = 'unconfigured' | 'configured' | 'preview' | 'committed' | 'launched';

export type WorldGalaxy = {
    game_id: number;
    turn_no: number;
    turn_number: number;
    num_species: number;
    d_num_species: number;
    radius: number;
};

export type WorldPlanet = {
    game_id: number;
    x: number;
    y: number;
    z: number;
    orbit: number;
    turn_no: number;
    temperature_class: number;
    pressure_class: number;
    special: number;
    diameter: number;
    gravity: number;
    mining_difficulty: number;
    md_increase: number;
    econ_efficiency: number;
    message: number;
};

export type WorldPlanetGas = {
    game_id: number;
    x: number;
    y: number;
    z: number;
    orbit: number;
    slot: number;
    turn_no: number;
    gas: number;
    percent: number;
};

export type GalaxyPlanetView = WorldPlanet & {
    gases: WorldPlanetGas[];
};

export type WorldSystem = {
    game_id: number;
    x: number;
    y: number;
    z: number;
    star_type: number;
    color: number;
    size: number;
    home_system: number;
    worm_here: number;
    worm_x: number;
    worm_y: number;
    worm_z: number;
    message: number;
};

export type GalaxySystemView = WorldSystem & {
    claimed_home: boolean;
    planets: GalaxyPlanetView[];
};

export type GalaxySummary = {
    state: GalaxyWorkflowState;
    has_turn_zero: boolean;
    turn_zero_released: boolean;
    world_galaxy: WorldGalaxy | null;
    system_count: number;
    planet_count: number;
    species_count: number;
    home_system_count: number;
    wormhole_count: number;
    template_count: number;
    star_type_counts: Record<string, number>;
    star_color_counts: Record<string, number>;
};

export type WorldTemplatePlanetGas = {
    game_id: number;
    num_planets: number;
    orbit: number;
    slot: number;
    gas: number;
    percent: number;
};

export type WorldTemplatePlanet = {
    game_id: number;
    num_planets: number;
    orbit: number;
    temperature_class: number;
    pressure_class: number;
    special: number;
    diameter: number;
    gravity: number;
    mining_difficulty: number;
    md_increase: number;
    econ_efficiency: number;
    message: number;
};

export type TemplatePlanetView = WorldTemplatePlanet & {
    gases: WorldTemplatePlanetGas[];
};

export type HomeTemplateView = {
    num_planets: number;
    potential: number;
    planets: TemplatePlanetView[];
};

export type GameMember = {
    id: number;
    game_id: number;
    user_id: number;
    role: GameRole;
    name: string;
    email: string;
};

export type Species = {
    id: number;
    game_id: number;
    user_id: number | null;
    species_no: number | null;
    created_at: string;
    updated_at: string;
    user?: User;
};

export type SpeciesTechLevels = {
    mi: number;
    ma: number;
    ml: number;
    gv: number;
    ls: number;
    bi: number;
};

export type SpeciesRosterItem = {
    id: number;
    species_no: number;
    user_id: number | null;
    user: User | null;
    assigned: boolean;
    name: string;
    govt_name: string;
    govt_type: string;
    homeworld_name: string;
    x: number;
    y: number;
    z: number;
    pn: number;
    required_gas: number;
    required_gas_min: number;
    required_gas_max: number;
    neutral_gases: number[];
    poison_gases: number[];
    mi_base: number;
    ma_base: number;
    hp_original_base: number;
    pop_units: number;
    shipyards: number;
    techs: SpeciesTechLevels;
};

export type UnclaimedHomeSystem = {
    x: number;
    y: number;
    z: number;
    star_type: number;
    color: number;
    size: number;
    planet_count: number;
};

export type SpeciesAssignmentPreview = {
    species_id: number;
    species_no: number;
    species_name: string;
    user_id: number;
    user_name: string;
    user_email: string;
    seed: string;
    selection_mode: 'direct' | 'random';
    system: UnclaimedHomeSystem;
    home_orbit: number;
    planets: GalaxyPlanetView[];
    required_gas: number;
    required_gas_min: number;
    required_gas_max: number;
    neutral_gases: number[];
    poison_gases: number[];
    mi_base: number;
    ma_base: number;
    hp_original_base: number;
    pop_units: number;
    shipyards: number;
};

export type Turn = {
    id: number;
    game_id: number;
    turn_no: number;
    order_deadline_at: string | null;
    released_at: string | null;
    created_at: string;
    updated_at: string;
};

export type TurnRunStatus = 'running' | 'ready' | 'completed' | 'cancelled';

export type TurnRun = {
    id: number;
    game_id: number;
    turn_no: number;
    run_no: number;
    started_by: number | null;
    seed: string;
    engine_version: string;
    stop_after_stage: string | null;
    status: TurnRunStatus;
    is_active: boolean;
    started_at: string;
    ended_at: string | null;
    created_at: string;
    updated_at: string;
};

export type TurnRunStep = {
    id: number;
    game_id: number;
    turn_no: number;
    run_no: number;
    seq: number;
    name: string;
    output: string;
    error: string | null;
    started_at: string;
    ended_at: string | null;
    created_at: string;
    updated_at: string;
};

export type TurnStageView = {
    seq: number;
    key: string;
    label: string;
    description: string;
    status: 'completed' | 'next' | 'pending';
    step: TurnRunStep | null;
};

export type ReportSpeciesLink = {
    species_id: number;
    species_no: number;
    name: string;
    user_name: string;
};

export type TurnReportPlanetGas = {
    slot: number;
    gas: number;
    code: string;
    percent: number;
};

export type TurnReportScannedPlanet = {
    orbit: number;
    diameter: number;
    gravity: number;
    temperature_class: number;
    pressure_class: number;
    mining_difficulty: number;
    lsn: number;
    gases: TurnReportPlanetGas[];
};

export type TurnReportSystemScan = {
    x: number;
    y: number;
    z: number;
    star_type: number;
    color: number;
    size: number;
    star_code: string;
    num_planets: number;
    worm_here: boolean;
    is_home_system: boolean;
    planets: TurnReportScannedPlanet[];
};

export type TurnReportSpeciesStatus = {
    species_id: number;
    species_no: number;
    name: string;
    govt_name: string;
    govt_type: string;
    techs: SpeciesTechLevels;
    tech_deltas: SpeciesTechLevels;
    required_gas: number;
    required_gas_code: string;
    required_gas_min: number;
    required_gas_max: number;
    neutral_gases: string[];
    poison_gases: string[];
    fleet_cost: number;
    fleet_percent_cost: number;
    econ_units: number;
};

export type TurnReportColony = {
    idx: number;
    name: string;
    is_homeworld: boolean;
    x: number;
    y: number;
    z: number;
    pn: number;
    pop_units: number;
    lsn: number;
    production_penalty: number;
    econ_efficiency: number;
    mi_base: number;
    mi_tech: number;
    mining_difficulty: number;
    raw_material_units: number;
    ma_base: number;
    ma_tech: number;
    production_capacity: number;
    fleet_maintenance_cost: number;
    available_to_spend: number;
    shipyards: number;
};

export type TurnReport = {
    game_id: number;
    turn_no: number;
    released_at: string | null;
    species: TurnReportSpeciesStatus;
    system_scans: TurnReportSystemScan[];
    colonies: TurnReportColony[];
    event_log: string;
    legacy_text: string;
};

export type PlayerTurnReportSummary = {
    turn_no: number;
    released_at: string | null;
    population: number;
    production_capacity: number;
    num_ships: number;
    fleet_cost: number;
    fleet_percent_cost: number;
};

export type TurnSummary = {
    has_open_turn: boolean;
    current_turn_no: number;
    latest_released_turn_no: number | null;
    is_locked: boolean;
    active_run_status: string;
    completed_stages: number;
    total_stages: number;
    next_stage_label: string;
    can_lock: boolean;
    can_approve_release: boolean;
};

export type TurnWorkflowState = {
    current_turn: Turn | null;
    active_run: TurnRun | null;
    stages: TurnStageView[];
    completed_stages: number;
    total_stages: number;
    next_stage: TurnStageView | null;
    can_lock: boolean;
    can_advance: boolean;
    can_approve_release: boolean;
    can_unlock: boolean;
    report_species: ReportSpeciesLink[];
    released_report_species: ReportSpeciesLink[];
    order_submissions: OrderSubmissionStatus[];
    past_turns: Turn[];
    past_runs: TurnRun[];
};

export type AuthProps = {
    user: User | null;
    impersonating: boolean;
    impersonator: User | null;
    can: {
        manageApp: boolean;
        createGames: boolean;
    };
};

export type SharedProps = {
    name: string;
    status?: string | null;
    auth: AuthProps;
};

export function formatRole(role: Role | GameRole): string {
    switch (role) {
        case 'admin':
            return 'Administrator';
        case 'game_master':
            return 'Game Master';
        case 'player':
            return 'Player';
    }
}
