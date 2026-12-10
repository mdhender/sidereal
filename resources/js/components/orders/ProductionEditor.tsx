import {
    ArrowDownIcon,
    ArrowUpIcon,
    ExclamationCircleIcon,
    ExclamationTriangleIcon,
    PlusIcon,
    TrashIcon,
} from '@heroicons/react/16/solid';
import { useState } from 'react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Checkbox, CheckboxField } from '@/components/catalyst/checkbox';
import { Divider } from '@/components/catalyst/divider';
import { Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Select } from '@/components/catalyst/select';
import { Text } from '@/components/catalyst/text';
import type { OrderColonyContext, OrderEntry, OrderValidationIssue, OrderWorkbenchState } from '@/types';
import {
    estimateProductionOrderCost,
    estimateShipFullCost,
    formatOrderLine,
    type ColonyBudgetSummary,
    type WorkbenchBudgetSummary,
} from './calculations';

type ProductionEditorProps = {
    workbench: OrderWorkbenchState;
    orders: OrderEntry[];
    budget: WorkbenchBudgetSummary;
    editable: boolean;
    onAddOrder: (order: Omit<OrderEntry, 'seq'>) => void;
    onRemoveOrder: (clientId: string) => void;
    onMoveOrder: (clientId: string, direction: 'up' | 'down', scopeColonyIdx: number | null) => void;
};

type FundingMode = 'planet_and_eu' | 'planet_only' | 'cap';

type ProductionVerb =
    | 'build_item'
    | 'build_ship'
    | 'continue'
    | 'research'
    | 'develop'
    | 'shipyard'
    | 'upgrade'
    | 'recycle_item'
    | 'recycle_ship'
    | 'hide'
    | 'ambush'
    | 'intercept'
    | 'estimate';

function fundingBadgeLabel(order: OrderEntry): string | null {
    const kind = order.kind.toLowerCase();
    if (!['build', 'continue', 'develop', 'upgrade'].includes(kind)) {
        return null;
    }
    if (kind === 'build' && (order.target_type === 'item' || (!order.target_type && Boolean(order.item)))) {
        return null;
    }
    if (order.amount === null || order.amount === undefined) {
        return 'Planet + EU';
    }
    if (order.amount === 0) {
        return 'Planet only';
    }
    return `Cap ${order.amount}`;
}

type ColonyCardProps = {
    colony: OrderColonyContext;
    colonyBudget: ColonyBudgetSummary;
    colonyOrders: OrderEntry[];
    workbench: OrderWorkbenchState;
    editable: boolean;
    issuesByOrderId: Map<number, OrderValidationIssue[]>;
    onAddOrder: (order: Omit<OrderEntry, 'seq'>) => void;
    onRemoveOrder: (clientId: string) => void;
    onMoveOrder: (clientId: string, direction: 'up' | 'down', scopeColonyIdx: number) => void;
};

function ColonyProductionCard({
    colony,
    colonyBudget,
    colonyOrders,
    workbench,
    editable,
    issuesByOrderId,
    onAddOrder,
    onRemoveOrder,
    onMoveOrder,
}: ColonyCardProps) {
    const { species, catalog, ships, colonies, known_species } = workbench;
    const shipsByIdx = new Map(ships.map((s) => [s.idx, s]));

    const shipsInSector = ships.filter((s) => s.x === colony.x && s.y === colony.y && s.z === colony.z);
    const continuableShips = shipsInSector.filter(
        (s) => s.pn === colony.pn && (s.status_label === 'under_construction' || s.is_starbase),
    );
    const sameSectorColonies = colonies.filter((c) => c.x === colony.x && c.y === colony.y && c.z === colony.z);

    const [verb, setVerb] = useState<ProductionVerb>('build_ship');
    const [formError, setFormError] = useState<string | null>(null);

    // Build Item fields
    const defaultItem = catalog.items.find((i) => i.unlocked)?.code ?? 'IU';
    const [itemCode, setItemCode] = useState(defaultItem);
    const [itemQty, setItemQty] = useState('10');
    const [itemDest, setItemDest] = useState('');

    // Build Ship fields
    const [shipClass, setShipClass] = useState('TR');
    const [shipTonnage, setShipTonnage] = useState('1');
    const [shipSubLight, setShipSubLight] = useState(species.techs.gv < 1);
    const [shipName, setShipName] = useState('');
    const [fundingMode, setFundingMode] = useState<FundingMode>('planet_and_eu');
    const [spendCap, setSpendCap] = useState('100');

    // Continue / Upgrade / Recycle ship
    const [selectedShipIdx, setSelectedShipIdx] = useState<string>(
        continuableShips[0] ? String(continuableShips[0].idx) : shipsInSector[0] ? String(shipsInSector[0].idx) : '',
    );

    // Research
    const firstValidTech =
        (['MI', 'MA', 'ML', 'GV', 'LS', 'BI'] as const).find(
            (t) => species.techs[t.toLowerCase() as keyof typeof species.techs] > 0,
        ) ?? 'GV';
    const [researchTech, setResearchTech] = useState<string>(firstValidTech);
    const [researchAmount, setResearchAmount] = useState('100');

    // Develop
    const [developTargetIdx, setDevelopTargetIdx] = useState<string>(String(colony.idx));
    const [developShipIdx, setDevelopShipIdx] = useState<string>('');

    // Recycle item
    const colonyItemCodes = Object.keys(colony.items);
    const [recycleItemCode, setRecycleItemCode] = useState<string>(colonyItemCodes[0] ?? 'RM');
    const [recycleQty, setRecycleQty] = useState('0');

    // Ambush / Intercept
    const [spendAmount, setSpendAmount] = useState('0');

    // Estimate
    const [targetSpeciesId, setTargetSpeciesId] = useState<string>(
        known_species[0] ? String(known_species[0].species_id) : '',
    );

    const selectedClassSpec = catalog.ship_classes.find((c) => c.code === shipClass);
    const selectedItemSpec = catalog.items.find((i) => i.code === itemCode);
    const estimatedShipCost = estimateShipFullCost(
        shipClass,
        Number.parseInt(shipTonnage || '1', 10) || 1,
        shipSubLight,
        catalog,
    );

    function resolveFundingAmount(isStarbase = false): number | null {
        if (isStarbase) {
            if (fundingMode === 'planet_only') {
                return 0;
            }
            const parsed = Number.parseInt(spendCap, 10);
            return Number.isNaN(parsed) ? 100 : parsed;
        }
        if (fundingMode === 'planet_and_eu') {
            return null;
        }
        if (fundingMode === 'planet_only') {
            return 0;
        }
        const parsed = Number.parseInt(spendCap, 10);
        return Number.isNaN(parsed) ? 0 : parsed;
    }

    function handleAdd() {
        setFormError(null);
        const base = {
            phase: 'production' as const,
            producing_nampla_idx: colony.idx,
            producing_nampla_name: colony.name,
        };

        switch (verb) {
            case 'build_item': {
                const qty = Number.parseInt(itemQty, 10);
                if (Number.isNaN(qty) || qty < 0) {
                    setFormError('Enter a quantity of 0 or greater.');
                    return;
                }
                let dstShipIdx: number | null = null;
                let dstNamplaIdx: number | null = null;
                if (itemDest.startsWith('ship:')) {
                    dstShipIdx = Number.parseInt(itemDest.slice(5), 10);
                } else if (itemDest.startsWith('colony:')) {
                    dstNamplaIdx = Number.parseInt(itemDest.slice(7), 10);
                }
                onAddOrder({
                    ...base,
                    kind: 'build',
                    target_type: 'item',
                    item: itemCode,
                    quantity: qty,
                    dst_ship_idx: dstShipIdx,
                    dst_nampla_idx: dstNamplaIdx,
                });
                return;
            }

            case 'build_ship': {
                const trimmed = shipName.trim();
                if (!trimmed) {
                    setFormError('Enter a name for the new ship.');
                    return;
                }
                if (/^\d/.test(trimmed)) {
                    setFormError('Ship name may not start with a digit.');
                    return;
                }
                if (/[,;\t$!"]/.test(trimmed)) {
                    setFormError('Ship name contains invalid characters.');
                    return;
                }
                const isBA = shipClass === 'BA';
                const tonnage =
                    shipClass === 'TR' ? Number.parseInt(shipTonnage, 10) : (selectedClassSpec?.base_tonnage ?? 1);
                if (shipClass === 'TR' && (Number.isNaN(tonnage) || tonnage < 1)) {
                    setFormError('Transport tonnage must be at least 1.');
                    return;
                }
                const amt = resolveFundingAmount(isBA);
                if (isBA && (amt === null || amt < 0 || (amt > 0 && amt % 100 !== 0))) {
                    setFormError('Starbase spend must be 0 (planet balance) or a positive multiple of 100.');
                    return;
                }
                onAddOrder({
                    ...base,
                    kind: 'build',
                    target_type: 'ship',
                    ship_class: shipClass,
                    tonnage: shipClass === 'TR' ? tonnage : null,
                    sub_light: isBA ? false : shipSubLight,
                    ship_name: trimmed,
                    amount: amt,
                });
                setShipName('');
                return;
            }

            case 'continue': {
                const idx = Number.parseInt(selectedShipIdx, 10);
                const target = shipsByIdx.get(idx);
                if (!target) {
                    setFormError('Select a ship or starbase under construction at this colony.');
                    return;
                }
                const amt = resolveFundingAmount(target.is_starbase);
                if (target.is_starbase && (amt === null || amt < 0 || (amt > 0 && amt % 100 !== 0))) {
                    setFormError('Starbase spend must be 0 or a multiple of 100.');
                    return;
                }
                onAddOrder({
                    ...base,
                    kind: 'continue',
                    target_ship_idx: target.idx,
                    ship_name: target.name,
                    amount: amt,
                });
                return;
            }

            case 'research': {
                const amt = Number.parseInt(researchAmount, 10);
                if (Number.isNaN(amt) || amt < 0) {
                    setFormError('Enter 0 (remaining planet balance) or a positive research spend.');
                    return;
                }
                onAddOrder({
                    ...base,
                    kind: 'research',
                    tech: researchTech,
                    amount: amt,
                });
                return;
            }

            case 'develop': {
                const targetIdx = Number.parseInt(developTargetIdx, 10);
                const isSelf = Number.isNaN(targetIdx) || targetIdx === colony.idx;
                const shipIdxVal = developShipIdx ? Number.parseInt(developShipIdx, 10) : null;
                onAddOrder({
                    ...base,
                    kind: 'develop',
                    nampla_idx: colony.idx,
                    target_nampla_idx: isSelf ? null : targetIdx,
                    ship_idx: !isSelf && shipIdxVal !== null && !Number.isNaN(shipIdxVal) ? shipIdxVal : null,
                    amount: resolveFundingAmount(false),
                });
                return;
            }

            case 'shipyard': {
                onAddOrder({
                    ...base,
                    kind: 'shipyard',
                    nampla_idx: colony.idx,
                });
                return;
            }

            case 'upgrade': {
                const idx = Number.parseInt(selectedShipIdx, 10);
                const target = shipsByIdx.get(idx);
                if (!target) {
                    setFormError('Select a ship in this sector to upgrade.');
                    return;
                }
                onAddOrder({
                    ...base,
                    kind: 'upgrade',
                    ship_idx: target.idx,
                    ship_name: target.name,
                    amount: resolveFundingAmount(false),
                });
                return;
            }

            case 'recycle_item': {
                const qty = Number.parseInt(recycleQty, 10);
                if (Number.isNaN(qty) || qty < 0) {
                    setFormError('Enter 0 (all) or a positive count to recycle.');
                    return;
                }
                onAddOrder({
                    ...base,
                    kind: 'recycle',
                    target_type: 'item',
                    item: recycleItemCode,
                    quantity: qty,
                });
                return;
            }

            case 'recycle_ship': {
                const idx = Number.parseInt(selectedShipIdx, 10);
                const target = shipsByIdx.get(idx);
                if (!target) {
                    setFormError('Select a ship in this sector to recycle.');
                    return;
                }
                onAddOrder({
                    ...base,
                    kind: 'recycle',
                    target_type: 'ship',
                    ship_idx: target.idx,
                    ship_name: target.name,
                });
                return;
            }

            case 'hide': {
                onAddOrder({
                    ...base,
                    kind: 'hide',
                    nampla_idx: colony.idx,
                });
                return;
            }

            case 'ambush':
            case 'intercept': {
                const amt = Number.parseInt(spendAmount, 10);
                if (Number.isNaN(amt) || amt < 0) {
                    setFormError('Enter 0 (remaining balance) or a positive amount.');
                    return;
                }
                onAddOrder({
                    ...base,
                    kind: verb,
                    nampla_idx: colony.idx,
                    amount: amt,
                });
                return;
            }

            case 'estimate': {
                const spId = Number.parseInt(targetSpeciesId, 10);
                if (Number.isNaN(spId)) {
                    setFormError('Select a met species to estimate.');
                    return;
                }
                onAddOrder({
                    ...base,
                    kind: 'estimate',
                    target_species_id: spId,
                });
                return;
            }
        }
    }

    const basePct =
        colonyBudget.baseAvailable > 0
            ? Math.min(100, Math.round((colonyBudget.totalSpend / colonyBudget.baseAvailable) * 100))
            : 0;

    let runningSpend = 0;

    return (
        <section className="rounded-xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-zinc-900">
            <div className="flex flex-wrap items-start justify-between gap-4">
                <div>
                    <div className="flex flex-wrap items-center gap-2">
                        <Subheading>PL {colony.name}</Subheading>
                        <Badge color={colony.is_homeworld ? 'emerald' : 'zinc'}>
                            {colony.is_homeworld
                                ? 'Home Planet'
                                : colony.is_mining
                                  ? 'Mining Colony'
                                  : colony.is_resort
                                    ? 'Resort Colony'
                                    : 'Colony'}
                        </Badge>
                        {colony.is_besieged && <Badge color="red">Besieged</Badge>}
                    </div>
                    <p className="mt-1 text-xs text-zinc-500 dark:text-zinc-400">
                        Sector ({colony.x}, {colony.y}, {colony.z}) · Planet #{colony.pn} · Pop{' '}
                        <span className="tabular-nums">{colony.pop_units.toLocaleString()}</span>
                    </p>
                </div>

                {!colony.is_mining && !colony.is_resort && (
                    <div className="flex flex-wrap items-center gap-4 text-right text-xs tabular-nums">
                        <div>
                            <div className="text-zinc-500 dark:text-zinc-400">Spend / Base</div>
                            <div
                                className={`text-sm font-semibold ${
                                    colonyBudget.overCap
                                        ? 'text-red-600 dark:text-red-400'
                                        : 'text-zinc-900 dark:text-white'
                                }`}
                            >
                                {colonyBudget.totalSpend.toLocaleString()} /{' '}
                                {colonyBudget.baseAvailable.toLocaleString()}
                            </div>
                        </div>
                        <div>
                            <div className="text-zinc-500 dark:text-zinc-400">Max Cap</div>
                            <div className="text-sm font-semibold text-zinc-900 dark:text-white">
                                {colonyBudget.maxSpend !== null ? colonyBudget.maxSpend.toLocaleString() : 'Unlimited'}
                            </div>
                        </div>
                        <div>
                            <div className="text-zinc-500 dark:text-zinc-400">EU Draw</div>
                            <div className="text-sm font-semibold text-zinc-900 dark:text-white">
                                {colonyBudget.treasuryDraw.toLocaleString()}
                            </div>
                        </div>
                        <div>
                            <div className="text-zinc-500 dark:text-zinc-400">Shipyards</div>
                            <div
                                className={`text-sm font-semibold ${
                                    colonyBudget.overShipyards
                                        ? 'text-red-600 dark:text-red-400'
                                        : 'text-zinc-900 dark:text-white'
                                }`}
                            >
                                {colonyBudget.shipyardsUsed} / {colonyBudget.shipyardsAvailable}
                            </div>
                        </div>
                    </div>
                )}
            </div>

            {!colony.is_mining && !colony.is_resort && (
                <div className="mt-3">
                    <div className="h-1.5 w-full overflow-hidden rounded-full bg-zinc-100 dark:bg-zinc-800">
                        <div
                            className={`h-full rounded-full transition-all ${
                                colonyBudget.overCap
                                    ? 'bg-red-500'
                                    : colonyBudget.treasuryDraw > 0
                                      ? 'bg-amber-500'
                                      : 'bg-emerald-500'
                            }`}
                            style={{ width: `${basePct}%` }}
                        />
                    </div>
                </div>
            )}

            {(colony.is_mining || colony.is_resort) && (
                <p className="mt-3 text-sm text-zinc-600 dark:text-zinc-400">
                    {colony.is_mining
                        ? 'Mining colonies generate EUs automatically each turn. Only Hide is permitted here.'
                        : 'Resort colonies generate EUs automatically each turn and accept no production orders.'}
                </p>
            )}

            {colonyOrders.length > 0 && (
                <ol className="mt-4 divide-y divide-zinc-200 rounded-lg border border-zinc-200 dark:divide-zinc-800 dark:border-zinc-800">
                    {colonyOrders.map((ord, idx) => {
                        const est = estimateProductionOrderCost(
                            ord,
                            colony,
                            species,
                            catalog,
                            shipsByIdx,
                            runningSpend,
                        );
                        runningSpend += est.cost;
                        const issues = ord.id ? (issuesByOrderId.get(ord.id) ?? []) : [];
                        const fundLabel = fundingBadgeLabel(ord);
                        const key = ord.client_id ?? String(ord.id ?? idx);

                        return (
                            <li key={key} className="px-3.5 py-2.5">
                                <div className="flex flex-wrap items-center justify-between gap-2">
                                    <div className="flex min-w-0 items-center gap-2.5">
                                        <span className="font-mono text-xs text-zinc-400">{idx + 1}.</span>
                                        <span className="truncate font-mono text-xs font-medium text-zinc-900 dark:text-zinc-100">
                                            {formatOrderLine(ord, workbench)}
                                        </span>
                                        {fundLabel && <Badge color="zinc">{fundLabel}</Badge>}
                                        {est.usesShipyard && <Badge color="sky">1 SY</Badge>}
                                    </div>

                                    <div className="flex items-center gap-2">
                                        {est.cost > 0 && (
                                            <span className="font-mono text-xs tabular-nums text-zinc-600 dark:text-zinc-400">
                                                ~{est.cost.toLocaleString()} EU
                                            </span>
                                        )}
                                        {editable && ord.client_id && (
                                            <div className="flex items-center gap-1">
                                                <button
                                                    type="button"
                                                    onClick={() => onMoveOrder(ord.client_id!, 'up', colony.idx)}
                                                    disabled={idx === 0}
                                                    aria-label="Move order up"
                                                    className="rounded p-1 text-zinc-500 hover:bg-zinc-100 hover:text-zinc-900 disabled:opacity-30 dark:hover:bg-zinc-800 dark:hover:text-white"
                                                >
                                                    <ArrowUpIcon className="size-3.5" />
                                                </button>
                                                <button
                                                    type="button"
                                                    onClick={() => onMoveOrder(ord.client_id!, 'down', colony.idx)}
                                                    disabled={idx === colonyOrders.length - 1}
                                                    aria-label="Move order down"
                                                    className="rounded p-1 text-zinc-500 hover:bg-zinc-100 hover:text-zinc-900 disabled:opacity-30 dark:hover:bg-zinc-800 dark:hover:text-white"
                                                >
                                                    <ArrowDownIcon className="size-3.5" />
                                                </button>
                                                <button
                                                    type="button"
                                                    onClick={() => onRemoveOrder(ord.client_id!)}
                                                    aria-label="Remove order"
                                                    className="rounded p-1 text-zinc-500 hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-950/50 dark:hover:text-red-400"
                                                >
                                                    <TrashIcon className="size-3.5" />
                                                </button>
                                            </div>
                                        )}
                                    </div>
                                </div>

                                {issues.length > 0 && (
                                    <div className="mt-1.5 space-y-1 pl-6">
                                        {issues.map((iss, i) => (
                                            <p
                                                key={i}
                                                className={`flex items-center gap-1.5 text-xs ${
                                                    iss.severity === 'error'
                                                        ? 'text-red-600 dark:text-red-400'
                                                        : 'text-amber-700 dark:text-amber-300'
                                                }`}
                                            >
                                                {iss.severity === 'error' ? (
                                                    <ExclamationCircleIcon className="size-3.5 shrink-0" />
                                                ) : (
                                                    <ExclamationTriangleIcon className="size-3.5 shrink-0" />
                                                )}
                                                {iss.message}
                                            </p>
                                        ))}
                                    </div>
                                )}
                            </li>
                        );
                    })}
                </ol>
            )}

            {editable && !colony.is_resort && (
                <>
                    <Divider className="my-4" />
                    <div className="space-y-3">
                        <p className="text-xs font-semibold uppercase tracking-wider text-zinc-500 dark:text-zinc-400">
                            Add Production Order
                        </p>
                        <div className="grid gap-3 sm:grid-cols-12">
                            <Field className="sm:col-span-4">
                                <Label>Order Type</Label>
                                <Select
                                    value={colony.is_mining ? 'hide' : verb}
                                    disabled={colony.is_mining}
                                    onChange={(e) => {
                                        setVerb(e.target.value as ProductionVerb);
                                        setFormError(null);
                                    }}
                                >
                                    {!colony.is_mining && (
                                        <>
                                            <option value="build_ship">Build Ship / Starbase</option>
                                            <option value="build_item">Build Items</option>
                                            {continuableShips.length > 0 && (
                                                <option value="continue">Continue Ship / Starbase</option>
                                            )}
                                            <option value="research">Research Tech</option>
                                            <option value="develop">Develop Colony</option>
                                            <option value="shipyard" disabled={colonyBudget.shipyardBuilt}>
                                                Build Shipyard ({10 * species.techs.ma} EU)
                                            </option>
                                            {shipsInSector.length > 0 && (
                                                <option value="upgrade">Upgrade Ship Age</option>
                                            )}
                                            <option value="recycle_item">Recycle Items</option>
                                            {shipsInSector.length > 0 && (
                                                <option value="recycle_ship">Recycle Ship</option>
                                            )}
                                            <option value="ambush">Prepare Ambush</option>
                                            <option value="intercept">Prepare Intercept</option>
                                            {known_species.length > 0 && (
                                                <option value="estimate">Estimate Alien Tech</option>
                                            )}
                                        </>
                                    )}
                                    {!colony.is_homeworld && !colony.is_besieged && (
                                        <option value="hide">
                                            Hide Colony ({Math.floor((colony.mi_base + colony.ma_base) / 10)} EU)
                                        </option>
                                    )}
                                </Select>
                            </Field>

                            {!colony.is_mining && verb === 'build_ship' && (
                                <>
                                    <Field className="sm:col-span-4">
                                        <Label>Ship Class</Label>
                                        <Select
                                            value={shipClass}
                                            onChange={(e) => {
                                                const next = e.target.value;
                                                setShipClass(next);
                                                if (next === 'BA') {
                                                    setShipSubLight(false);
                                                    setFundingMode('cap');
                                                    setSpendCap('100');
                                                }
                                            }}
                                        >
                                            {catalog.ship_classes.map((sc) => {
                                                const allowed = sc.unlocked_sub_light || sc.unlocked_ftl;
                                                return (
                                                    <option key={sc.code} value={sc.code} disabled={!allowed}>
                                                        {sc.code} · {sc.name}
                                                        {!allowed ? ` (MA ${sc.base_tonnage * 2})` : ''}
                                                    </option>
                                                );
                                            })}
                                        </Select>
                                    </Field>

                                    <Field className="sm:col-span-4">
                                        <Label>Ship Name</Label>
                                        <Input
                                            value={shipName}
                                            onChange={(e) => setShipName(e.target.value)}
                                            placeholder="e.g. Pathfinder"
                                            maxLength={31}
                                        />
                                    </Field>
                                </>
                            )}

                            {!colony.is_mining && verb === 'build_item' && (
                                <>
                                    <Field className="sm:col-span-5">
                                        <Label>Item</Label>
                                        <Select value={itemCode} onChange={(e) => setItemCode(e.target.value)}>
                                            {catalog.items
                                                .filter((i) => i.buildable)
                                                .map((it) => (
                                                    <option key={it.code} value={it.code} disabled={!it.unlocked}>
                                                        {it.code} · {it.name} ({it.cost} EU)
                                                        {!it.unlocked ? ` — needs ${it.tech_code} ${it.tech_req}` : ''}
                                                    </option>
                                                ))}
                                        </Select>
                                    </Field>
                                    <Field className="sm:col-span-3">
                                        <Label>Quantity (0 = max)</Label>
                                        <Input
                                            type="number"
                                            min={0}
                                            value={itemQty}
                                            onChange={(e) => setItemQty(e.target.value)}
                                        />
                                    </Field>
                                </>
                            )}

                            {!colony.is_mining && verb === 'research' && (
                                <>
                                    <Field className="sm:col-span-4">
                                        <Label>Technology</Label>
                                        <Select value={researchTech} onChange={(e) => setResearchTech(e.target.value)}>
                                            {(['MI', 'MA', 'ML', 'GV', 'LS', 'BI'] as const).map((code) => {
                                                const lvl =
                                                    species.techs[code.toLowerCase() as keyof typeof species.techs];
                                                return (
                                                    <option key={code} value={code} disabled={lvl <= 0}>
                                                        {code} (current {lvl}){lvl <= 0 ? ' — locked at 0' : ''}
                                                    </option>
                                                );
                                            })}
                                        </Select>
                                    </Field>
                                    <Field className="sm:col-span-4">
                                        <Label>Amount (0 = planet balance)</Label>
                                        <Input
                                            type="number"
                                            min={0}
                                            value={researchAmount}
                                            onChange={(e) => setResearchAmount(e.target.value)}
                                        />
                                    </Field>
                                </>
                            )}

                            {!colony.is_mining && verb === 'develop' && (
                                <>
                                    <Field className="sm:col-span-4">
                                        <Label>Target Colony</Label>
                                        <Select
                                            value={developTargetIdx}
                                            onChange={(e) => setDevelopTargetIdx(e.target.value)}
                                        >
                                            {colonies.map((c) => (
                                                <option key={c.idx} value={String(c.idx)}>
                                                    PL {c.name}
                                                    {c.idx === colony.idx ? ' (this planet)' : ''}
                                                </option>
                                            ))}
                                        </Select>
                                    </Field>
                                    {Number.parseInt(developTargetIdx, 10) !== colony.idx && (
                                        <Field className="sm:col-span-4">
                                            <Label>Transport Ship (if other sector)</Label>
                                            <Select
                                                value={developShipIdx}
                                                onChange={(e) => setDevelopShipIdx(e.target.value)}
                                            >
                                                <option value="">None (same sector)</option>
                                                {shipsInSector.map((s) => (
                                                    <option key={s.idx} value={String(s.idx)}>
                                                        {s.ship_ref}
                                                    </option>
                                                ))}
                                            </Select>
                                        </Field>
                                    )}
                                </>
                            )}

                            {!colony.is_mining &&
                                (verb === 'continue' || verb === 'upgrade' || verb === 'recycle_ship') && (
                                    <Field className="sm:col-span-8">
                                        <Label>Ship / Starbase</Label>
                                        <Select
                                            value={selectedShipIdx}
                                            onChange={(e) => setSelectedShipIdx(e.target.value)}
                                        >
                                            <option value="">Select ship…</option>
                                            {(verb === 'continue' ? continuableShips : shipsInSector).map((s) => (
                                                <option key={s.idx} value={String(s.idx)}>
                                                    {s.ship_ref}
                                                    {s.remaining_cost > 0
                                                        ? ` (${s.remaining_cost} EU left)`
                                                        : ` (age ${s.age})`}
                                                </option>
                                            ))}
                                        </Select>
                                    </Field>
                                )}

                            {!colony.is_mining && verb === 'recycle_item' && (
                                <>
                                    <Field className="sm:col-span-4">
                                        <Label>Item</Label>
                                        <Select
                                            value={recycleItemCode}
                                            onChange={(e) => setRecycleItemCode(e.target.value)}
                                        >
                                            {catalog.items.map((it) => (
                                                <option key={it.code} value={it.code}>
                                                    {it.code} · {it.name} (have {colony.items[it.code] ?? 0})
                                                </option>
                                            ))}
                                        </Select>
                                    </Field>
                                    <Field className="sm:col-span-4">
                                        <Label>Quantity (0 = all)</Label>
                                        <Input
                                            type="number"
                                            min={0}
                                            value={recycleQty}
                                            onChange={(e) => setRecycleQty(e.target.value)}
                                        />
                                    </Field>
                                </>
                            )}

                            {!colony.is_mining && (verb === 'ambush' || verb === 'intercept') && (
                                <Field className="sm:col-span-8">
                                    <Label>Spend Amount (0 = remaining planet balance)</Label>
                                    <Input
                                        type="number"
                                        min={0}
                                        value={spendAmount}
                                        onChange={(e) => setSpendAmount(e.target.value)}
                                    />
                                </Field>
                            )}

                            {!colony.is_mining && verb === 'estimate' && (
                                <Field className="sm:col-span-8">
                                    <Label>Met Species</Label>
                                    <Select
                                        value={targetSpeciesId}
                                        onChange={(e) => setTargetSpeciesId(e.target.value)}
                                    >
                                        {known_species.map((sp) => (
                                            <option key={sp.species_id} value={String(sp.species_id)}>
                                                SP {sp.name} (#{sp.species_no})
                                            </option>
                                        ))}
                                    </Select>
                                </Field>
                            )}
                        </div>

                        {!colony.is_mining && verb === 'build_ship' && (
                            <div className="flex flex-wrap items-end gap-4 rounded-lg border border-zinc-200 bg-zinc-50 p-3 dark:border-zinc-800 dark:bg-zinc-800/40">
                                {shipClass === 'TR' && (
                                    <Field className="w-28">
                                        <Label>Tonnage</Label>
                                        <Input
                                            type="number"
                                            min={1}
                                            max={Math.max(1, Math.floor(species.techs.ma / 2))}
                                            value={shipTonnage}
                                            onChange={(e) => setShipTonnage(e.target.value)}
                                        />
                                    </Field>
                                )}

                                {shipClass !== 'BA' && (
                                    <CheckboxField className="pb-1.5">
                                        <Checkbox
                                            checked={shipSubLight}
                                            disabled={species.techs.gv < 1}
                                            onChange={setShipSubLight}
                                        />
                                        <Label>Sub-Light (25% off)</Label>
                                    </CheckboxField>
                                )}

                                <div className="flex flex-wrap items-center gap-2 text-xs text-zinc-600 dark:text-zinc-300">
                                    <span>
                                        Full cost:{' '}
                                        <strong className="tabular-nums text-zinc-900 dark:text-white">
                                            {estimatedShipCost.toLocaleString()} EU
                                        </strong>
                                    </span>
                                    <span>·</span>
                                    <span>Max tonnage: {Math.floor(species.techs.ma / 2)}</span>
                                </div>
                            </div>
                        )}

                        {!colony.is_mining && verb === 'build_item' && (
                            <div className="flex flex-wrap items-end justify-between gap-3">
                                <Field className="min-w-52 flex-1">
                                    <Label>Optional Same-Sector Destination</Label>
                                    <Select value={itemDest} onChange={(e) => setItemDest(e.target.value)}>
                                        <option value="">Keep on PL {colony.name}</option>
                                        {sameSectorColonies
                                            .filter((c) => c.idx !== colony.idx)
                                            .map((c) => (
                                                <option key={`c-${c.idx}`} value={`colony:${c.idx}`}>
                                                    PL {c.name}
                                                </option>
                                            ))}
                                        {shipsInSector.map((s) => (
                                            <option key={`s-${s.idx}`} value={`ship:${s.idx}`}>
                                                {s.ship_ref}
                                            </option>
                                        ))}
                                    </Select>
                                </Field>
                                {selectedItemSpec && (
                                    <p className="pb-2 text-xs text-zinc-500 tabular-nums dark:text-zinc-400">
                                        Unit cost: {selectedItemSpec.cost} EU · Est. total:{' '}
                                        {(
                                            (Number.parseInt(itemQty || '0', 10) || 0) * selectedItemSpec.cost
                                        ).toLocaleString()}{' '}
                                        EU
                                    </p>
                                )}
                            </div>
                        )}

                        {!colony.is_mining &&
                            (verb === 'build_ship' ||
                                verb === 'continue' ||
                                verb === 'develop' ||
                                verb === 'upgrade') && (
                                <div className="flex flex-wrap items-end gap-3">
                                    <div>
                                        <p className="mb-1.5 text-xs font-medium text-zinc-700 dark:text-zinc-300">
                                            Funding Mode
                                        </p>
                                        <div className="inline-flex rounded-lg border border-zinc-200 bg-zinc-50 p-0.5 text-xs dark:border-zinc-800 dark:bg-zinc-950">
                                            {!(verb === 'build_ship' && shipClass === 'BA') && (
                                                <button
                                                    type="button"
                                                    onClick={() => setFundingMode('planet_and_eu')}
                                                    className={`rounded-md px-2.5 py-1 font-medium transition ${
                                                        fundingMode === 'planet_and_eu'
                                                            ? 'bg-white text-zinc-900 shadow-xs dark:bg-zinc-800 dark:text-white'
                                                            : 'text-zinc-600 dark:text-zinc-400'
                                                    }`}
                                                >
                                                    Planet + Treasury
                                                </button>
                                            )}
                                            <button
                                                type="button"
                                                onClick={() => setFundingMode('planet_only')}
                                                className={`rounded-md px-2.5 py-1 font-medium transition ${
                                                    fundingMode === 'planet_only'
                                                        ? 'bg-white text-zinc-900 shadow-xs dark:bg-zinc-800 dark:text-white'
                                                        : 'text-zinc-600 dark:text-zinc-400'
                                                }`}
                                            >
                                                Planet Only (0)
                                            </button>
                                            <button
                                                type="button"
                                                onClick={() => setFundingMode('cap')}
                                                className={`rounded-md px-2.5 py-1 font-medium transition ${
                                                    fundingMode === 'cap'
                                                        ? 'bg-white text-zinc-900 shadow-xs dark:bg-zinc-800 dark:text-white'
                                                        : 'text-zinc-600 dark:text-zinc-400'
                                                }`}
                                            >
                                                Exact Cap
                                            </button>
                                        </div>
                                    </div>

                                    {fundingMode === 'cap' && (
                                        <Field className="w-36">
                                            <Label>Spend Cap (EU)</Label>
                                            <Input
                                                type="number"
                                                min={0}
                                                step={verb === 'build_ship' && shipClass === 'BA' ? 100 : 1}
                                                value={spendCap}
                                                onChange={(e) => setSpendCap(e.target.value)}
                                            />
                                        </Field>
                                    )}
                                </div>
                            )}

                        {formError && <p className="text-xs font-medium text-red-600 dark:text-red-400">{formError}</p>}

                        <div className="flex justify-end">
                            <Button type="button" outline onClick={handleAdd}>
                                <PlusIcon />
                                Add to PL {colony.name}
                            </Button>
                        </div>
                    </div>
                </>
            )}
        </section>
    );
}

function ProductionDiplomacyCard({
    workbench,
    diplomacyOrders,
    editable,
    issuesByOrderId,
    onAddOrder,
    onRemoveOrder,
    onMoveOrder,
}: {
    workbench: OrderWorkbenchState;
    diplomacyOrders: OrderEntry[];
    editable: boolean;
    issuesByOrderId: Map<number, OrderValidationIssue[]>;
    onAddOrder: (order: Omit<OrderEntry, 'seq'>) => void;
    onRemoveOrder: (clientId: string) => void;
    onMoveOrder: (clientId: string, direction: 'up' | 'down', scopeColonyIdx: number | null) => void;
}) {
    const { known_species } = workbench;
    const [kind, setKind] = useState<'ally' | 'enemy' | 'neutral'>(known_species.length > 0 ? 'ally' : 'enemy');
    const [targetVal, setTargetVal] = useState<string>(known_species[0] ? String(known_species[0].species_id) : 'all');
    const [formError, setFormError] = useState<string | null>(null);

    const allowAll = kind === 'enemy' || kind === 'neutral';
    const effectiveTarget =
        allowAll && (targetVal === 'all' || targetVal === '')
            ? 'all'
            : known_species.some((sp) => String(sp.species_id) === targetVal)
              ? targetVal
              : allowAll
                ? 'all'
                : known_species[0]
                  ? String(known_species[0].species_id)
                  : '';

    function handleAdd() {
        setFormError(null);
        if (kind === 'ally') {
            const id = Number.parseInt(effectiveTarget, 10);
            if (Number.isNaN(id)) {
                setFormError('Select a met species to declare as an ally.');
                return;
            }
            onAddOrder({ phase: 'production', kind: 'ally', target_species_id: id });
            return;
        }
        if (effectiveTarget === 'all' || effectiveTarget === '') {
            onAddOrder({ phase: 'production', kind, target_species_id: null });
            return;
        }
        const id = Number.parseInt(effectiveTarget, 10);
        if (Number.isNaN(id)) {
            setFormError('Select a target species or All species.');
            return;
        }
        onAddOrder({ phase: 'production', kind, target_species_id: id });
    }

    return (
        <section className="rounded-xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-zinc-900">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <div>
                    <Subheading>Production Diplomacy Declarations</Subheading>
                    <Text className="mt-0.5 text-xs">
                        Optional Ally, Enemy, or Neutral declarations that take effect during Production
                        (colony-independent).
                    </Text>
                </div>
                <Badge color="zinc">
                    {diplomacyOrders.length} {diplomacyOrders.length === 1 ? 'declaration' : 'declarations'}
                </Badge>
            </div>

            {diplomacyOrders.length > 0 && (
                <ol className="mt-4 divide-y divide-zinc-200 rounded-lg border border-zinc-200 dark:divide-zinc-800 dark:border-zinc-800">
                    {diplomacyOrders.map((ord, idx) => {
                        const rowIssues = ord.id ? (issuesByOrderId.get(ord.id) ?? []) : [];
                        const hasError = rowIssues.some((i) => i.severity === 'error');
                        return (
                            <li
                                key={ord.client_id ?? ord.id ?? idx}
                                className={`px-3.5 py-2.5 ${hasError ? 'bg-red-50/50 dark:bg-red-950/20' : ''}`}
                            >
                                <div className="flex flex-wrap items-center justify-between gap-2">
                                    <div className="flex items-center gap-2">
                                        <span className="font-mono text-xs text-zinc-400">{idx + 1}.</span>
                                        <Badge color="emerald">Diplomacy</Badge>
                                        <span className="font-mono text-xs text-zinc-900 dark:text-zinc-100">
                                            {formatOrderLine(ord, workbench)}
                                        </span>
                                    </div>
                                    {editable && ord.client_id && (
                                        <div className="flex items-center gap-1">
                                            <button
                                                type="button"
                                                disabled={idx === 0}
                                                onClick={() => onMoveOrder(ord.client_id!, 'up', null)}
                                                className="rounded p-1 text-zinc-500 hover:bg-zinc-100 hover:text-zinc-900 disabled:opacity-30 dark:hover:bg-zinc-800 dark:hover:text-white"
                                                aria-label="Move declaration up"
                                            >
                                                <ArrowUpIcon className="size-4" />
                                            </button>
                                            <button
                                                type="button"
                                                disabled={idx === diplomacyOrders.length - 1}
                                                onClick={() => onMoveOrder(ord.client_id!, 'down', null)}
                                                className="rounded p-1 text-zinc-500 hover:bg-zinc-100 hover:text-zinc-900 disabled:opacity-30 dark:hover:bg-zinc-800 dark:hover:text-white"
                                                aria-label="Move declaration down"
                                            >
                                                <ArrowDownIcon className="size-4" />
                                            </button>
                                            <button
                                                type="button"
                                                onClick={() => onRemoveOrder(ord.client_id!)}
                                                className="rounded p-1 text-zinc-500 hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-950/40 dark:hover:text-red-400"
                                                aria-label="Remove declaration"
                                            >
                                                <TrashIcon className="size-4" />
                                            </button>
                                        </div>
                                    )}
                                </div>
                                {rowIssues.length > 0 && (
                                    <div className="mt-1.5 space-y-1 pl-5">
                                        {rowIssues.map((iss, i) => (
                                            <p
                                                key={i}
                                                className={`flex items-center gap-1.5 text-xs ${
                                                    iss.severity === 'error'
                                                        ? 'text-red-700 dark:text-red-300'
                                                        : 'text-amber-700 dark:text-amber-300'
                                                }`}
                                            >
                                                {iss.severity === 'error' ? (
                                                    <ExclamationCircleIcon className="size-3.5 shrink-0" />
                                                ) : (
                                                    <ExclamationTriangleIcon className="size-3.5 shrink-0" />
                                                )}
                                                <span>{iss.message}</span>
                                            </p>
                                        ))}
                                    </div>
                                )}
                            </li>
                        );
                    })}
                </ol>
            )}

            {editable && (
                <>
                    <Divider className="my-4" soft />
                    <div className="grid gap-3 sm:grid-cols-3">
                        <Field>
                            <Label>Declaration</Label>
                            <Select
                                value={kind}
                                onChange={(e) => {
                                    setKind(e.target.value as 'ally' | 'enemy' | 'neutral');
                                    setFormError(null);
                                }}
                            >
                                <option value="ally" disabled={known_species.length === 0}>
                                    Ally {known_species.length === 0 ? '(no met species)' : ''}
                                </option>
                                <option value="enemy">Enemy</option>
                                <option value="neutral">Neutral</option>
                            </Select>
                        </Field>
                        <Field className="sm:col-span-2">
                            <Label>Target Species</Label>
                            <Select value={effectiveTarget} onChange={(e) => setTargetVal(e.target.value)}>
                                {allowAll && <option value="all">All species (0)</option>}
                                {known_species.map((sp) => (
                                    <option key={sp.species_id} value={String(sp.species_id)}>
                                        SP {sp.name} (#{sp.species_no}) — currently {sp.relation}
                                    </option>
                                ))}
                            </Select>
                        </Field>
                    </div>
                    {formError && (
                        <p className="mt-2 text-xs font-medium text-red-600 dark:text-red-400">{formError}</p>
                    )}
                    <div className="mt-3 flex justify-end">
                        <Button
                            type="button"
                            outline
                            onClick={handleAdd}
                            disabled={kind === 'ally' && known_species.length === 0}
                        >
                            <PlusIcon />
                            Add Declaration
                        </Button>
                    </div>
                </>
            )}
        </section>
    );
}

export function ProductionEditor({
    workbench,
    orders,
    budget,
    editable,
    onAddOrder,
    onRemoveOrder,
    onMoveOrder,
}: ProductionEditorProps) {
    const issuesByOrderId = new Map<number, OrderValidationIssue[]>();
    for (const iss of [...workbench.validation.errors, ...workbench.validation.warnings]) {
        if (iss.order_id) {
            const list = issuesByOrderId.get(iss.order_id) ?? [];
            list.push(iss);
            issuesByOrderId.set(iss.order_id, list);
        }
    }

    const productionOrders = orders.filter((o) => o.phase === 'production');
    const diplomacyOrders = productionOrders.filter((o) => ['ally', 'enemy', 'neutral'].includes(o.kind.toLowerCase()));

    if (workbench.colonies.length === 0) {
        return (
            <div className="rounded-xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-zinc-900">
                <Text>No colonies are available for production this turn.</Text>
            </div>
        );
    }

    return (
        <div className="space-y-5">
            {workbench.colonies.map((colony) => {
                const colonyOrders = productionOrders.filter(
                    (o) =>
                        (o.producing_nampla_idx ?? o.nampla_idx) === colony.idx &&
                        o.kind !== 'production' &&
                        !['ally', 'enemy', 'neutral'].includes(o.kind.toLowerCase()),
                );
                const colonyBudget = budget.byColony[colony.idx] ?? {
                    colonyIdx: colony.idx,
                    baseAvailable: colony.available_to_spend,
                    maxSpend: colony.max_spend,
                    totalSpend: 0,
                    treasuryDraw: 0,
                    remainingBase: colony.available_to_spend,
                    remainingCap: colony.max_spend,
                    shipyardsUsed: 0,
                    shipyardsAvailable: colony.shipyards,
                    shipyardBuilt: false,
                    popUsed: 0,
                    overCap: false,
                    overShipyards: false,
                };

                return (
                    <ColonyProductionCard
                        key={colony.idx}
                        colony={colony}
                        colonyBudget={colonyBudget}
                        colonyOrders={colonyOrders}
                        workbench={workbench}
                        editable={editable}
                        issuesByOrderId={issuesByOrderId}
                        onAddOrder={onAddOrder}
                        onRemoveOrder={onRemoveOrder}
                        onMoveOrder={onMoveOrder}
                    />
                );
            })}

            {(workbench.known_species.length > 0 || diplomacyOrders.length > 0 || editable) && (
                <ProductionDiplomacyCard
                    workbench={workbench}
                    diplomacyOrders={diplomacyOrders}
                    editable={editable}
                    issuesByOrderId={issuesByOrderId}
                    onAddOrder={onAddOrder}
                    onRemoveOrder={onRemoveOrder}
                    onMoveOrder={onMoveOrder}
                />
            )}
        </div>
    );
}
