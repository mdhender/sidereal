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

    for (const ord of orders) {
        if (ord.phase === 'jumps' && ord.ship_idx !== null && ord.ship_idx !== undefined) {
            orderedShipIdxs.add(ord.ship_idx);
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

    let totalTreasuryDraw = 0;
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

export function formatOrderLine(order: OrderEntry, workbench: OrderWorkbenchState): string {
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
        return fallback ?? '?';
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

    const lines: string[] = [];
    for (const p of phases) {
        const phaseOrders = orders.filter((o) => o.phase === p.key);
        if (phaseOrders.length === 0 && !p.always) {
            continue;
        }
        lines.push(`START ${p.section}`);
        let currentProd = '';
        for (const ord of phaseOrders) {
            if (p.key === 'production' && ord.kind !== 'production') {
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
            lines.push(`    ${formatOrderLine(ord, workbench)}`);
        }
        lines.push('END', '');
    }

    return lines.join('\n');
}
