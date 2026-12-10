import type { SpeciesTechLevels, Turn } from './index';

export type OrderPhase = 'combat' | 'pre_departure' | 'jumps' | 'production' | 'post_arrival' | 'strikes';

export type OrderEntry = {
    id?: number;
    client_id?: string;
    phase: OrderPhase;
    seq: number;
    kind: string;
    target_type?: 'item' | 'ship' | '';

    producing_nampla_idx?: number | null;
    producing_nampla_name?: string | null;

    nampla_idx?: number | null;
    nampla_name?: string | null;
    target_nampla_idx?: number | null;
    target_nampla_name?: string | null;
    x?: number | null;
    y?: number | null;
    z?: number | null;
    pn?: number | null;
    planet_name?: string | null;

    ship_idx?: number | null;
    ship_name?: string | null;
    ship_class?: string | null;
    tonnage?: number | null;
    sub_light?: boolean;
    target_ship_idx?: number | null;
    dest_x?: number | null;
    dest_y?: number | null;
    dest_z?: number | null;
    dest_pn?: number | null;
    dest_nampla_idx?: number | null;
    dest_nampla_name?: string | null;
    portal_species_id?: number | null;
    portal_ship_idx?: number | null;
    portal_ship_name?: string | null;

    item?: string | null;
    quantity?: number | null;
    src_ship_idx?: number | null;
    src_ship_name?: string | null;
    src_nampla_idx?: number | null;
    src_nampla_name?: string | null;
    dst_ship_idx?: number | null;
    dst_ship_name?: string | null;
    dst_nampla_idx?: number | null;
    dst_nampla_name?: string | null;

    tech?: string | null;
    amount?: number | null;
    target_species_id?: number | null;
    message_text?: string | null;

    battle_x?: number | null;
    battle_y?: number | null;
    battle_z?: number | null;
    haven_x?: number | null;
    haven_y?: number | null;
    haven_z?: number | null;
    engage_option?: number | null;
    target?: number | null;
    transport_age?: number | null;
    warship_age?: number | null;
    fleet_percent?: number | null;
    distorted_no?: number | null;

    formatted_line?: string;
};

export type OrderRevisionSummary = {
    id: number;
    revision_no: number;
    source: string;
    status: 'draft' | 'submitted' | 'withdrawn';
    submitted_at: string | null;
    withdrawn_at: string | null;
    updated_at: string;
    order_count: number;
};

export type OrderSpeciesContext = {
    species_id: number;
    species_no: number;
    name: string;
    govt_name: string;
    govt_type: string;
    econ_units: number;
    fleet_cost: number;
    fleet_percent_cost: number;
    hp_original_base: number;
    auto_orders: boolean;
    techs: SpeciesTechLevels;
};

export type OrderColonyContext = {
    idx: number;
    name: string;
    is_homeworld: boolean;
    is_mining: boolean;
    is_resort: boolean;
    is_besieged: boolean;
    is_populated: boolean;
    x: number;
    y: number;
    z: number;
    pn: number;
    pop_units: number;
    mi_base: number;
    ma_base: number;
    available_to_spend: number;
    max_spend: number | null;
    shipyards: number;
    items: Record<string, number>;
};

export type OrderShipContext = {
    idx: number;
    name: string;
    class_code: string;
    tonnage: number;
    sub_light: boolean;
    is_starbase: boolean;
    ship_ref: string;
    x: number;
    y: number;
    z: number;
    pn: number;
    status_code: number;
    status_label: string;
    age: number;
    remaining_cost: number;
    items: Record<string, number>;
};

export type OrderVisitedSystem = {
    x: number;
    y: number;
    z: number;
    star_code: string;
    worm_here: boolean;
};

export type OrderKnownStarbase = {
    idx: number;
    name: string;
    ship_ref: string;
    x: number;
    y: number;
    z: number;
};

export type OrderKnownSpecies = {
    species_id: number;
    species_no: number;
    name: string;
    relation: 'ally' | 'enemy' | 'neutral';
    starbases: OrderKnownStarbase[];
};

export type OrderItemSpec = {
    code: string;
    name: string;
    cost: number;
    carry_capacity: number;
    tech_code: string;
    tech_req: number;
    buildable: boolean;
    unlocked: boolean;
};

export type OrderShipClassSpec = {
    code: string;
    name: string;
    base_tonnage: number;
    base_cost: number;
    sub_light_cost: number;
    variable_tonnage: boolean;
    is_starbase: boolean;
    max_tonnage: number;
    unlocked_ftl: boolean;
    unlocked_sub_light: boolean;
};

export type OrderCatalog = {
    items: OrderItemSpec[];
    ship_classes: OrderShipClassSpec[];
};

export type OrderValidationIssue = {
    order_id?: number;
    phase: string;
    seq: number;
    kind: string;
    field?: string;
    severity: 'error' | 'warning';
    message: string;
};

export type OrderValidationResult = {
    valid: boolean;
    errors: OrderValidationIssue[];
    warnings: OrderValidationIssue[];
};

export type RejectedOrder = {
    order_id: number;
    phase: string;
    seq: number;
    kind: string;
    line: string;
    reason: string;
};

export type OrderRevisionsState = {
    working: OrderRevisionSummary | null;
    active_submitted: OrderRevisionSummary | null;
    locked_revision_id: number | null;
    history: OrderRevisionSummary[];
};

export type OrderWorkbenchState = {
    turn: Turn;
    is_open_turn: boolean;
    is_locked: boolean;
    can_edit: boolean;
    latest_released_turn_no: number | null;
    species: OrderSpeciesContext;
    colonies: OrderColonyContext[];
    ships: OrderShipContext[];
    visited_systems: OrderVisitedSystem[];
    known_species: OrderKnownSpecies[];
    catalog: OrderCatalog;
    revisions: OrderRevisionsState;
    orders: OrderEntry[];
    preview_text: string;
    validation: OrderValidationResult;
    rejected_orders: RejectedOrder[];
};

export type OrderSubmissionStatus = {
    species_id: number;
    species_no: number;
    name: string;
    user_name: string;
    status: 'none' | 'draft' | 'submitted' | 'withdrawn';
    revision_no: number | null;
    submitted_at: string | null;
    order_count: number;
    warning_count: number;
};

export type PlayerOrderSummary = {
    turn_no: number;
    status: 'none' | 'draft' | 'submitted' | 'withdrawn';
    revision_no: number | null;
    submitted_at: string | null;
    has_draft: boolean;
    order_count: number;
};
