import type {
    OrderCatalog,
    OrderColonyContext,
    OrderEntry,
    OrderShipContext,
    OrderSpeciesContext,
    OrderWorkbenchState,
} from '@/types/orders';

export type JumpMishapEstimate = {
    distance: number;
    mishapHundredths: number;
    mishapPercent: string;
    riskLevel: 'safe' | 'moderate' | 'high';
};

export type ColonyBudgetSummary = {
    colonyIdx: number;
    baseAvailable: number;
    maxSpend: number | null;
    totalSpend: number;
    treasuryDraw: number;
    remainingBase: number;
    remainingCap: number | null;
    shipyardsUsed: number;
    shipyardsAvailable: number;
    shipyardBuilt: boolean;
    popUsed: number;
    overCap: boolean;
    overShipyards: boolean;
};

export type WorkbenchBudgetSummary = {
    byColony: Record<number, ColonyBudgetSummary>;
    totalTreasuryDraw: number;
    projectedTreasury: number;
    unorderedFtlShipIdxs: number[];
    orderedShipIdxs: Set<number>;
};

export function computeJumpMishap(
    fromX: number,
    fromY: number,
    fromZ: number,
    toX: number,
    toY: number,
    toZ: number,
    gv: number,
    shipAge: number,
): JumpMishapEstimate {
    const dx = toX - fromX;
    const dy = toY - fromY;
    const dz = toZ - fromZ;
    const distSq = dx * dx + dy * dy + dz * dz;
    const distance = Math.sqrt(distSq);

    let chance = 10000;
    if (gv > 0) {
        chance = Math.floor((100 * distSq) / gv);
    }
    if (shipAge > 0 && chance < 10000) {
        let success = 10000 - chance;
        success -= Math.floor((2 * shipAge * success) / 100);
        chance = 10000 - success;
    }
    chance = Math.max(0, Math.min(10000, chance));

    let riskLevel: JumpMishapEstimate['riskLevel'] = 'safe';
    if (chance >= 2500) {
        riskLevel = 'high';
    } else if (chance > 0) {
        riskLevel = 'moderate';
    }

    return {
        distance,
        mishapHundredths: chance,
        mishapPercent: (chance / 100).toFixed(2),
        riskLevel,
    };
}

export function estimateShipFullCost(
    shipClassCode: string | null | undefined,
    tonnage: number | null | undefined,
    subLight: boolean | undefined,
    catalog: OrderCatalog,
): number {
    if (!shipClassCode) {
        return 0;
    }
    const spec = catalog.ship_classes.find((c) => c.code === shipClassCode.toUpperCase());
    if (!spec) {
        return 0;
    }
    if (spec.is_starbase) {
        return spec.base_cost;
    }
    let cost = spec.variable_tonnage ? spec.base_cost * Math.max(1, tonnage ?? 1) : spec.base_cost;
    if (subLight) {
        cost = Math.floor((3 * cost) / 4);
    }
    return cost;
}

export function estimateProductionOrderCost(
    order: OrderEntry,
    colony: OrderColonyContext,
    species: OrderSpeciesContext,
    catalog: OrderCatalog,
    shipsByIdx: Map<number, OrderShipContext>,
    priorSpend: number,
): { cost: number; planetOnly: boolean; usesShipyard: boolean; popUsed: number } {
    const remainingPlanet = Math.max(0, colony.available_to_spend - priorSpend);
    const kind = order.kind.toLowerCase();

    switch (kind) {
        case 'build': {
            const isItem = order.target_type === 'item' || (!order.target_type && Boolean(order.item));
            if (isItem) {
                const code = (order.item ?? '').toUpperCase();
                const itemSpec = catalog.items.find((i) => i.code === code);
                const qty = order.quantity ?? 0;
                const unitCost = itemSpec?.cost ?? 0;
                const cost = qty === 0 ? remainingPlanet : qty * unitCost;
                const popUsed = code === 'CU' || code === 'PD' ? qty : 0;
                return { cost, planetOnly: qty === 0, usesShipyard: false, popUsed };
            }
            const isBA = (order.ship_class ?? '').toUpperCase() === 'BA';
            const fullCost = estimateShipFullCost(order.ship_class, order.tonnage, order.sub_light, catalog);
            if (isBA) {
                const amt = order.amount ?? 0;
                const cost = amt === 0 ? Math.floor(remainingPlanet / 100) * 100 : amt;
                return { cost, planetOnly: amt === 0, usesShipyard: true, popUsed: 0 };
            }
            if (order.amount === null || order.amount === undefined) {
                return { cost: fullCost, planetOnly: false, usesShipyard: true, popUsed: 0 };
            }
            if (order.amount === 0) {
                return { cost: Math.min(fullCost, remainingPlanet), planetOnly: true, usesShipyard: true, popUsed: 0 };
            }
            return { cost: Math.min(fullCost, order.amount), planetOnly: false, usesShipyard: true, popUsed: 0 };
        }

        case 'continue': {
            const shipIdx = order.target_ship_idx ?? order.ship_idx;
            const sh = shipIdx !== null && shipIdx !== undefined ? shipsByIdx.get(shipIdx) : undefined;
            if (sh?.is_starbase) {
                const amt = order.amount ?? 0;
                const cost = amt === 0 ? Math.floor(remainingPlanet / 100) * 100 : amt;
                return { cost, planetOnly: amt === 0, usesShipyard: true, popUsed: 0 };
            }
            const rem = sh?.remaining_cost ?? 0;
            if (order.amount === null || order.amount === undefined) {
                return { cost: rem, planetOnly: false, usesShipyard: true, popUsed: 0 };
            }
            if (order.amount === 0) {
                return { cost: Math.min(rem, remainingPlanet), planetOnly: true, usesShipyard: true, popUsed: 0 };
            }
            return { cost: Math.min(rem, order.amount), planetOnly: false, usesShipyard: true, popUsed: 0 };
        }

        case 'research':
        case 'ambush':
        case 'intercept': {
            const amt = order.amount ?? 0;
            if (amt === 0) {
                return { cost: remainingPlanet, planetOnly: true, usesShipyard: false, popUsed: 0 };
            }
            return { cost: amt, planetOnly: false, usesShipyard: false, popUsed: 0 };
        }

        case 'develop': {
            if (order.amount === null || order.amount === undefined) {
                return { cost: 0, planetOnly: false, usesShipyard: false, popUsed: 0 };
            }
            if (order.amount === 0) {
                return { cost: remainingPlanet, planetOnly: true, usesShipyard: false, popUsed: 0 };
            }
            return { cost: order.amount, planetOnly: false, usesShipyard: false, popUsed: 0 };
        }

        case 'shipyard':
            return { cost: 10 * species.techs.ma, planetOnly: false, usesShipyard: false, popUsed: 0 };

        case 'hide':
            return {
                cost: Math.floor((colony.mi_base + colony.ma_base) / 10),
                planetOnly: false,
                usesShipyard: false,
                popUsed: 0,
            };

        case 'upgrade': {
            const amt = order.amount ?? 0;
            return { cost: amt, planetOnly: order.amount === 0, usesShipyard: false, popUsed: 0 };
        }

        default:
            return { cost: 0, planetOnly: false, usesShipyard: false, popUsed: 0 };
    }
}

export function computeWorkbenchBudget(workbench: OrderWorkbenchState, orders: OrderEntry[]): WorkbenchBudgetSummary {
    const shipsByIdx = new Map<number, OrderShipContext>();
    for (const sh of workbench.ships) {
        shipsByIdx.set(sh.idx, sh);
    }

    const byColony: Record<number, ColonyBudgetSummary> = {};
    for (const col of workbench.colonies) {
        byColony[col.idx] = {
            colonyIdx: col.idx,
            baseAvailable: col.available_to_spend,
            maxSpend: col.max_spend,
            totalSpend: 0,
            treasuryDraw: 0,
            remainingBase: col.available_to_spend,
            remainingCap: col.max_spend,
            shipyardsUsed: 0,
            shipyardsAvailable: col.shipyards,
            shipyardBuilt: false,
            popUsed: 0,
            overCap: false,
            overShipyards: false,
        };
    }

    const orderedShipIdxs = new Set<number>();
    let totalSentEUs = 0;

    for (const ord of orders) {
        if (ord.phase === 'jumps' && ord.ship_idx !== null && ord.ship_idx !== undefined) {
            orderedShipIdxs.add(ord.ship_idx);
        }
        if (
            (ord.phase === 'pre_departure' || ord.phase === 'post_arrival') &&
            ord.kind.toLowerCase() === 'send' &&
            ord.amount &&
            ord.amount > 0
        ) {
            totalSentEUs += ord.amount;
        }
        if (ord.phase !== 'production') {
            continue;
        }
        const colIdx = ord.producing_nampla_idx ?? ord.nampla_idx;
        if (colIdx === null || colIdx === undefined) {
            continue;
        }
        const col = workbench.colonies.find((c) => c.idx === colIdx);
        const summary = byColony[colIdx];
        if (!col || !summary) {
            continue;
        }

        const est = estimateProductionOrderCost(
            ord,
            col,
            workbench.species,
            workbench.catalog,
            shipsByIdx,
            summary.totalSpend,
        );
        if (ord.kind.toLowerCase() === 'shipyard') {
            summary.shipyardBuilt = true;
        }
        if (est.usesShipyard) {
            summary.shipyardsUsed += 1;
        }
        summary.popUsed += est.popUsed;

        if (ord.kind.toLowerCase() === 'hide' && col.is_mining) {
            summary.treasuryDraw += est.cost;
        } else if (est.cost > 0) {
            const availLeft = Math.max(0, col.available_to_spend - summary.totalSpend);
            summary.totalSpend += est.cost;
            if (!est.planetOnly && est.cost > availLeft) {
                summary.treasuryDraw += est.cost - availLeft;
            }
        }
    }

    let totalTreasuryDraw = totalSentEUs;
    for (const col of workbench.colonies) {
        const s = byColony[col.idx];
        if (!s) {
            continue;
        }
        s.remainingBase = Math.max(0, s.baseAvailable - s.totalSpend);
        s.remainingCap = s.maxSpend !== null ? s.maxSpend - s.totalSpend : null;
        s.overCap = s.maxSpend !== null && s.totalSpend > s.maxSpend;
        s.overShipyards = s.shipyardsUsed > s.shipyardsAvailable;
        totalTreasuryDraw += s.treasuryDraw;
    }

    const unorderedFtlShipIdxs = workbench.ships
        .filter(
            (sh) =>
                !sh.is_starbase &&
                !sh.sub_light &&
                sh.status_label !== 'under_construction' &&
                sh.status_label !== 'jumped_in_combat' &&
                sh.status_label !== 'forced_jump' &&
                !orderedShipIdxs.has(sh.idx),
        )
        .map((sh) => sh.idx);

    return {
        byColony,
        totalTreasuryDraw,
        projectedTreasury: workbench.species.econ_units - totalTreasuryDraw,
        unorderedFtlShipIdxs,
        orderedShipIdxs,
    };
}

export function formatShipClassCode(shipClass?: string | null, tonnage?: number | null, subLight?: boolean): string {
    if (!shipClass) {
        return '';
    }
    let code = shipClass.toUpperCase();
    if (code === 'TR' && tonnage && tonnage > 0) {
        code = `TR${tonnage}`;
    }
    if (subLight && code !== 'BA' && !code.endsWith('S')) {
        code += 'S';
    }
    return code;
}

export type ProjectedSector = {
    x: number;
    y: number;
    z: number;
    moved: boolean;
};

export type DraftNamedPlanet = {
    name: string;
    x: number;
    y: number;
    z: number;
    pn: number;
};

export type DraftBuiltShip = {
    name: string;
    shipRef: string;
    isStarbase: boolean;
    x: number;
    y: number;
    z: number;
    sourcePhase: 'pre_departure' | 'production';
};

export function findZzzViolationLine(text: string): number | null {
    const normalized = text.replace(/\r\n/g, '\n');
    const lines = normalized.split('\n');
    for (let i = 0; i < lines.length; i++) {
        const trimmed = lines[i].replace(/^[ \t,]+/, '');
        if (trimmed.length >= 3 && trimmed.slice(0, 3).toUpperCase() === 'ZZZ') {
            return i + 1;
        }
    }
    return null;
}

export function validateEntityName(name: string, label: string): string | null {
    const trimmed = name.trim();
    if (!trimmed) {
        return `${label} is required.`;
    }
    if (trimmed.length > 31) {
        return `${label} may not exceed 31 characters.`;
    }
    if (/^[0-9]/.test(trimmed)) {
        return `${label} may not start with a digit.`;
    }
    if (/[,;\t$!"]/.test(trimmed)) {
        return `${label} contains invalid characters (, ; tab $ ! ").`;
    }
    return null;
}

export function computeProjectedShipSectors(
    workbench: OrderWorkbenchState,
    orders: OrderEntry[],
): Map<number, ProjectedSector | null> {
    const map = new Map<number, ProjectedSector | null>();
    for (const sh of workbench.ships) {
        map.set(sh.idx, { x: sh.x, y: sh.y, z: sh.z, moved: false });
    }
    for (const ord of orders) {
        if (ord.phase !== 'jumps' || ord.ship_idx === null || ord.ship_idx === undefined) {
            continue;
        }
        const kind = ord.kind.toLowerCase();
        if (kind === 'jump' || kind === 'pjump') {
            if (ord.dest_nampla_idx !== null && ord.dest_nampla_idx !== undefined) {
                const col = workbench.colonies.find((c) => c.idx === ord.dest_nampla_idx);
                if (col) {
                    map.set(ord.ship_idx, { x: col.x, y: col.y, z: col.z, moved: true });
                }
            } else if (
                ord.dest_x !== null &&
                ord.dest_x !== undefined &&
                ord.dest_y !== null &&
                ord.dest_y !== undefined &&
                ord.dest_z !== null &&
                ord.dest_z !== undefined
            ) {
                map.set(ord.ship_idx, { x: ord.dest_x, y: ord.dest_y, z: ord.dest_z, moved: true });
            }
        } else if (kind === 'move') {
            if (
                ord.dest_x !== null &&
                ord.dest_x !== undefined &&
                ord.dest_y !== null &&
                ord.dest_y !== undefined &&
                ord.dest_z !== null &&
                ord.dest_z !== undefined
            ) {
                map.set(ord.ship_idx, { x: ord.dest_x, y: ord.dest_y, z: ord.dest_z, moved: true });
            }
        } else if (kind === 'wormhole') {
            if (ord.dest_nampla_idx !== null && ord.dest_nampla_idx !== undefined) {
                const col = workbench.colonies.find((c) => c.idx === ord.dest_nampla_idx);
                if (col) {
                    map.set(ord.ship_idx, { x: col.x, y: col.y, z: col.z, moved: true });
                }
            } else {
                map.set(ord.ship_idx, null);
            }
        }
    }
    return map;
}

export function collectDraftNamedPlanets(
    orders: OrderEntry[],
    upToPhase: 'pre_departure' | 'post_arrival',
): DraftNamedPlanet[] {
    const out: DraftNamedPlanet[] = [];
    const seen = new Set<string>();
    for (const ord of orders) {
        if (ord.kind.toLowerCase() !== 'name') {
            continue;
        }
        if (upToPhase === 'pre_departure' && ord.phase !== 'pre_departure') {
            continue;
        }
        if (ord.phase !== 'pre_departure' && ord.phase !== 'post_arrival') {
            continue;
        }
        const name = (ord.planet_name ?? '').trim();
        if (
            !name ||
            ord.x === null ||
            ord.x === undefined ||
            ord.y === null ||
            ord.y === undefined ||
            ord.z === null ||
            ord.z === undefined ||
            !ord.pn
        ) {
            continue;
        }
        const upper = name.toUpperCase();
        if (seen.has(upper)) {
            continue;
        }
        seen.add(upper);
        out.push({ name, x: ord.x, y: ord.y, z: ord.z, pn: ord.pn });
    }
    return out;
}

export function collectDraftBuiltShips(
    workbench: OrderWorkbenchState,
    orders: OrderEntry[],
    upToPhase: 'pre_departure' | 'post_arrival',
): DraftBuiltShip[] {
    const out: DraftBuiltShip[] = [];
    const seen = new Set<string>();
    for (const ord of orders) {
        const kind = ord.kind.toLowerCase();
        if (ord.phase === 'pre_departure' && kind === 'base' && ord.target_ship_idx === null && ord.ship_name) {
            const name = ord.ship_name.trim();
            const upper = name.toUpperCase();
            if (!name || seen.has(upper)) {
                continue;
            }
            let x = 0;
            let y = 0;
            let z = 0;
            if (ord.src_ship_idx !== null && ord.src_ship_idx !== undefined) {
                const sh = workbench.ships.find((s) => s.idx === ord.src_ship_idx);
                if (sh) {
                    ({ x, y, z } = sh);
                }
            } else if (ord.src_nampla_idx !== null && ord.src_nampla_idx !== undefined) {
                const col = workbench.colonies.find((c) => c.idx === ord.src_nampla_idx);
                if (col) {
                    ({ x, y, z } = col);
                }
            }
            seen.add(upper);
            out.push({
                name,
                shipRef: `BA ${name}`,
                isStarbase: true,
                x,
                y,
                z,
                sourcePhase: 'pre_departure',
            });
        }
        if (
            upToPhase === 'post_arrival' &&
            ord.phase === 'production' &&
            kind === 'build' &&
            ord.target_type === 'ship' &&
            ord.ship_name
        ) {
            const name = ord.ship_name.trim();
            const upper = name.toUpperCase();
            if (!name || seen.has(upper)) {
                continue;
            }
            const colIdx = ord.producing_nampla_idx ?? ord.nampla_idx;
            const col =
                colIdx !== null && colIdx !== undefined ? workbench.colonies.find((c) => c.idx === colIdx) : undefined;
            if (!col) {
                continue;
            }
            const cls = formatShipClassCode(ord.ship_class, ord.tonnage, ord.sub_light);
            seen.add(upper);
            out.push({
                name,
                shipRef: `${cls} ${name}`.trim(),
                isStarbase: (ord.ship_class ?? '').toUpperCase() === 'BA',
                x: col.x,
                y: col.y,
                z: col.z,
                sourcePhase: 'production',
            });
        }
    }
    return out;
}

export function formatOrderLine(
    order: OrderEntry,
    workbench: OrderWorkbenchState,
    builtShipRefs?: Map<string, string>,
): string {
    const colonyName = (idx?: number | null, fallback?: string | null) => {
        if (idx !== null && idx !== undefined) {
            const found = workbench.colonies.find((c) => c.idx === idx);
            if (found) {
                return found.name;
            }
        }
        return fallback ?? '?';
    };
    const shipRef = (idx?: number | null, fallback?: string | null) => {
        if (idx !== null && idx !== undefined) {
            const found = workbench.ships.find((s) => s.idx === idx);
            if (found) {
                return found.ship_ref;
            }
        }
        if (fallback) {
            const trimmed = fallback.trim();
            const built = builtShipRefs?.get(trimmed.toUpperCase());
            if (built) {
                return built;
            }
            return trimmed;
        }
        return '?';
    };
    const transferPoint = (
        sIdx?: number | null,
        sName?: string | null,
        cIdx?: number | null,
        cName?: string | null,
    ) => {
        if ((sIdx !== null && sIdx !== undefined) || (sName && sName.trim() !== '')) {
            return shipRef(sIdx, sName);
        }
        if ((cIdx !== null && cIdx !== undefined) || (cName && cName.trim() !== '')) {
            return `PL ${colonyName(cIdx, cName)}`;
        }
        return '?';
    };
    const speciesName = (id?: number | null) => {
        if (id !== null && id !== undefined) {
            const found = workbench.known_species.find((sp) => sp.species_id === id);
            if (found) {
                return found.name;
            }
        }
        return '?';
    };
    const destText = (o: OrderEntry) => {
        if (o.dest_nampla_idx !== null && o.dest_nampla_idx !== undefined) {
            return `PL ${colonyName(o.dest_nampla_idx, o.dest_nampla_name)}`;
        }
        if (o.dest_nampla_name && o.dest_nampla_name.trim() !== '') {
            return `PL ${o.dest_nampla_name.trim()}`;
        }
        if (
            o.dest_x !== null &&
            o.dest_x !== undefined &&
            o.dest_y !== null &&
            o.dest_y !== undefined &&
            o.dest_z !== null &&
            o.dest_z !== undefined
        ) {
            return o.dest_pn
                ? `${o.dest_x} ${o.dest_y} ${o.dest_z} ${o.dest_pn}`
                : `${o.dest_x} ${o.dest_y} ${o.dest_z}`;
        }
        return '?';
    };

    const kind = order.kind.toLowerCase();
    switch (kind) {
        case 'build': {
            const isItem = order.target_type === 'item' || (!order.target_type && Boolean(order.item));
            if (isItem) {
                const base = `Build ${order.quantity ?? 0} ${(order.item ?? '').toUpperCase()}`;
                if (order.dst_ship_idx !== null && order.dst_ship_idx !== undefined) {
                    return `${base}, ${shipRef(order.dst_ship_idx, order.dst_ship_name)}`;
                }
                if (order.dst_nampla_idx !== null && order.dst_nampla_idx !== undefined) {
                    return `${base}, PL ${colonyName(order.dst_nampla_idx, order.dst_nampla_name)}`;
                }
                return base;
            }
            const cls = formatShipClassCode(order.ship_class, order.tonnage, order.sub_light);
            const base = `Build ${cls} ${order.ship_name ?? ''}`.trim();
            return order.amount !== null && order.amount !== undefined ? `${base}, ${order.amount}` : base;
        }
        case 'continue': {
            const target = shipRef(order.target_ship_idx ?? order.ship_idx, order.ship_name);
            return order.amount !== null && order.amount !== undefined
                ? `Continue ${target}, ${order.amount}`
                : `Continue ${target}`;
        }
        case 'research':
            return `Research ${order.amount ?? 0} ${(order.tech ?? '').toUpperCase()}`;
        case 'develop': {
            const parts: string[] = [];
            if (order.amount !== null && order.amount !== undefined) {
                parts.push(String(order.amount));
            }
            if (order.target_nampla_idx !== null && order.target_nampla_idx !== undefined) {
                parts.push(`PL ${colonyName(order.target_nampla_idx, order.target_nampla_name)}`);
                if (order.ship_idx !== null && order.ship_idx !== undefined) {
                    parts.push(shipRef(order.ship_idx, order.ship_name));
                }
            }
            return parts.length > 0 ? `Develop ${parts.join(', ')}` : 'Develop';
        }
        case 'shipyard':
            return 'Shipyard';
        case 'hide':
            return order.phase === 'production' ? 'Hide' : `Hide ${shipRef(order.ship_idx, order.ship_name)}`;
        case 'upgrade': {
            const target = shipRef(order.ship_idx, order.ship_name);
            return order.amount !== null && order.amount !== undefined
                ? `Upgrade ${target}, ${order.amount}`
                : `Upgrade ${target}`;
        }
        case 'recycle': {
            const isItem = order.target_type === 'item' || (!order.target_type && Boolean(order.item));
            if (isItem) {
                return `Recycle ${order.quantity ?? 0} ${(order.item ?? '').toUpperCase()}`;
            }
            return `Recycle ${shipRef(order.ship_idx ?? order.src_ship_idx, order.ship_name ?? order.src_ship_name)}`;
        }
        case 'ambush':
            return `Ambush ${order.amount ?? 0}`;
        case 'intercept':
            return `Intercept ${order.amount ?? 0}`;
        case 'estimate':
            return `Estimate SP ${speciesName(order.target_species_id)}`;
        case 'ibuild': {
            const sp = `SP ${speciesName(order.target_species_id)}`;
            const isItem = order.target_type === 'item' || (!order.target_type && Boolean(order.item));
            if (isItem) {
                return `Ibuild ${sp}, ${order.quantity ?? 0} ${(order.item ?? '').toUpperCase()}`;
            }
            const cls = formatShipClassCode(order.ship_class, order.tonnage, order.sub_light);
            const base = `Ibuild ${sp}, ${cls} ${order.ship_name ?? ''}`.trim();
            return order.amount !== null && order.amount !== undefined ? `${base}, ${order.amount}` : base;
        }
        case 'icontinue': {
            const sp = `SP ${speciesName(order.target_species_id)}`;
            const target = order.ship_name ?? '?';
            return order.amount !== null && order.amount !== undefined
                ? `Icontinue ${sp}, ${target}, ${order.amount}`
                : `Icontinue ${sp}, ${target}`;
        }
        case 'ally':
            return `Ally SP ${speciesName(order.target_species_id)}`;
        case 'enemy':
            return order.target_species_id ? `Enemy SP ${speciesName(order.target_species_id)}` : 'Enemy 0';
        case 'neutral':
            return order.target_species_id ? `Neutral SP ${speciesName(order.target_species_id)}` : 'Neutral 0';
        case 'send':
            return `Send ${order.amount ?? 0} SP ${speciesName(order.target_species_id)}`;
        case 'message':
            return `Message SP ${speciesName(order.target_species_id)}`;
        case 'jump':
            return `Jump ${shipRef(order.ship_idx, order.ship_name)}, ${destText(order)}`;
        case 'pjump': {
            let portal = order.portal_ship_name ?? '?';
            if (order.portal_species_id) {
                const sp = workbench.known_species.find((s) => s.species_id === order.portal_species_id);
                const sb = sp?.starbases.find((b) => b.idx === order.portal_ship_idx);
                if (sb) {
                    portal = sb.ship_ref;
                }
            } else if (order.portal_ship_idx !== null && order.portal_ship_idx !== undefined) {
                portal = shipRef(order.portal_ship_idx, order.portal_ship_name);
            }
            return `Pjump ${shipRef(order.ship_idx, order.ship_name)}, ${destText(order)}, ${portal}`;
        }
        case 'move':
            return `Move ${shipRef(order.ship_idx, order.ship_name)}, ${order.dest_x ?? 0} ${order.dest_y ?? 0} ${order.dest_z ?? 0}`;
        case 'wormhole': {
            const base = `Wormhole ${shipRef(order.ship_idx, order.ship_name)}`;
            return order.dest_nampla_idx !== null && order.dest_nampla_idx !== undefined
                ? `${base}, PL ${colonyName(order.dest_nampla_idx, order.dest_nampla_name)}`
                : base;
        }
        case 'visited':
            return `Visited ${order.x ?? 0} ${order.y ?? 0} ${order.z ?? 0}`;
        case 'land':
        case 'orbit': {
            const verb = kind === 'land' ? 'Land' : 'Orbit';
            const ship = shipRef(order.ship_idx, order.ship_name);
            if (
                (order.dest_nampla_idx !== null && order.dest_nampla_idx !== undefined) ||
                (order.dest_nampla_name && order.dest_nampla_name.trim() !== '')
            ) {
                return `${verb} ${ship}, PL ${colonyName(order.dest_nampla_idx, order.dest_nampla_name)}`;
            }
            if (order.dest_pn && order.dest_pn > 0) {
                return `${verb} ${ship}, ${order.dest_pn}`;
            }
            return `${verb} ${ship}`;
        }
        case 'deep':
            return `Deep ${shipRef(order.ship_idx, order.ship_name)}`;
        case 'destroy':
            return `Destroy ${shipRef(order.ship_idx, order.ship_name)}`;
        case 'scan':
            return `Scan ${shipRef(order.ship_idx, order.ship_name)}`;
        case 'unload':
            return `Unload ${shipRef(order.ship_idx, order.ship_name)}`;
        case 'telescope':
            return `Telescope ${shipRef(order.ship_idx, order.ship_name)}`;
        case 'repair': {
            if (
                (order.ship_idx !== null && order.ship_idx !== undefined) ||
                (order.ship_name && order.ship_name.trim() !== '')
            ) {
                const ship = shipRef(order.ship_idx, order.ship_name);
                return order.amount !== null && order.amount !== undefined
                    ? `Repair ${ship}, ${order.amount}`
                    : `Repair ${ship}`;
            }
            const coords = `${order.x ?? 0} ${order.y ?? 0} ${order.z ?? 0}`;
            return order.amount !== null && order.amount !== undefined
                ? `Repair ${coords} ${order.amount}`
                : `Repair ${coords}`;
        }
        case 'base': {
            const src = transferPoint(
                order.src_ship_idx,
                order.src_ship_name,
                order.src_nampla_idx,
                order.src_nampla_name,
            );
            let baseName = (order.ship_name ?? '').trim();
            if (order.target_ship_idx !== null && order.target_ship_idx !== undefined) {
                const found = workbench.ships.find((s) => s.idx === order.target_ship_idx);
                if (found) {
                    baseName = found.name;
                }
            }
            return order.quantity !== null && order.quantity !== undefined
                ? `Base ${order.quantity} ${src}, BA ${baseName}`
                : `Base ${src}, BA ${baseName}`;
        }
        case 'transfer': {
            const src = transferPoint(
                order.src_ship_idx,
                order.src_ship_name,
                order.src_nampla_idx,
                order.src_nampla_name,
            );
            const dst = transferPoint(
                order.dst_ship_idx,
                order.dst_ship_name,
                order.dst_nampla_idx,
                order.dst_nampla_name,
            );
            return `Transfer ${order.quantity ?? 0} ${(order.item ?? '').toUpperCase()}, ${src}, ${dst}`;
        }
        case 'install': {
            const planet = colonyName(order.dst_nampla_idx, order.dst_nampla_name);
            if (order.item && order.item.trim() !== '') {
                return `Install ${order.quantity ?? 0} ${order.item.trim().toUpperCase()}, PL ${planet}`;
            }
            return `Install PL ${planet}`;
        }
        case 'disband':
            return `Disband PL ${colonyName(order.nampla_idx, order.nampla_name)}`;
        case 'name':
            return `Name ${order.x ?? 0} ${order.y ?? 0} ${order.z ?? 0} ${order.pn ?? 1}, PL ${(order.planet_name ?? '').trim()}`;
        case 'terraform': {
            const planet = colonyName(order.nampla_idx, order.nampla_name);
            return order.amount !== null && order.amount !== undefined
                ? `Terraform ${order.amount}, PL ${planet}`
                : `Terraform PL ${planet}`;
        }
        case 'teach': {
            const tech = (order.tech ?? '').toUpperCase();
            const sp = speciesName(order.target_species_id);
            return order.amount !== null && order.amount !== undefined
                ? `Teach ${tech} ${order.amount} SP ${sp}`
                : `Teach ${tech} SP ${sp}`;
        }
        case 'auto':
            return 'Auto';
        case 'battle':
            return `Battle ${order.battle_x ?? '?'} ${order.battle_y ?? '?'} ${order.battle_z ?? '?'}`;
        case 'haven':
            return `Haven ${order.haven_x ?? '?'} ${order.haven_y ?? '?'} ${order.haven_z ?? '?'}`;
        case 'engage':
            return order.pn
                ? `Engage ${order.engage_option ?? '?'} ${order.pn}`
                : `Engage ${order.engage_option ?? '?'}`;
        case 'target':
            return `Target ${order.target ?? '?'}`;
        case 'withdraw':
            return `Withdraw ${order.transport_age ?? '?'} ${order.warship_age ?? '?'} ${order.fleet_percent ?? '?'}`;
        case 'attack':
        case 'hijack': {
            const verb = kind === 'hijack' ? 'Hijack' : 'Attack';
            if (order.target_species_id !== null && order.target_species_id !== undefined) {
                return `${verb} SP ${speciesName(order.target_species_id)}`;
            }
            if (order.distorted_no !== null && order.distorted_no !== undefined) {
                return `${verb} SP ${order.distorted_no}`;
            }
            return `${verb} 0`;
        }
        case 'summary':
            return 'Summary';
        default:
            return order.formatted_line || `${order.kind.toUpperCase()}`;
    }
}

export function buildCanonicalPreviewText(orders: OrderEntry[], workbench: OrderWorkbenchState): string {
    const phases: { key: string; section: string; always: boolean }[] = [
        { key: 'combat', section: 'COMBAT', always: false },
        { key: 'pre_departure', section: 'PRE-DEPARTURE', always: true },
        { key: 'jumps', section: 'JUMPS', always: true },
        { key: 'production', section: 'PRODUCTION', always: true },
        { key: 'post_arrival', section: 'POST-ARRIVAL', always: true },
        { key: 'strikes', section: 'STRIKES', always: false },
    ];

    const builtShipRefs = new Map<string, string>();
    const lines: string[] = [];
    for (const p of phases) {
        const phaseOrders = orders.filter((o) => o.phase === p.key);
        if (phaseOrders.length === 0 && !p.always) {
            continue;
        }
        lines.push(`START ${p.section}`);
        let currentProd = '';
        for (const ord of phaseOrders) {
            const kind = ord.kind.toLowerCase();
            if (p.key === 'production' && kind !== 'production') {
                const colIdx = ord.producing_nampla_idx ?? ord.nampla_idx;
                const col =
                    colIdx !== null && colIdx !== undefined
                        ? workbench.colonies.find((c) => c.idx === colIdx)
                        : undefined;
                if (col && col.name.toLowerCase() !== currentProd.toLowerCase()) {
                    lines.push(`    Production PL ${col.name}`);
                    currentProd = col.name;
                }
            }
            if (kind === 'base' && ord.ship_name) {
                const name = ord.ship_name.trim();
                if (name) {
                    builtShipRefs.set(name.toUpperCase(), `BA ${name}`);
                }
            }
            if (kind === 'build' && ord.target_type === 'ship' && ord.ship_name) {
                const cls = formatShipClassCode(ord.ship_class, ord.tonnage, ord.sub_light);
                const name = ord.ship_name.trim();
                if (cls && name) {
                    builtShipRefs.set(name.toUpperCase(), `${cls} ${name}`);
                }
            }
            lines.push(`    ${formatOrderLine(ord, workbench, builtShipRefs)}`);
            if (kind === 'message') {
                const raw = (ord.message_text ?? '').replace(/\r\n/g, '\n').replace(/\n$/, '');
                if (raw.length > 0) {
                    for (const msgLine of raw.split('\n')) {
                        lines.push(msgLine);
                    }
                }
                lines.push('ZZZ');
            }
        }
        lines.push('END', '');
    }

    return lines.join('\n');
}
