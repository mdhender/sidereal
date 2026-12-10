import {
    ArrowDownIcon,
    ArrowUpIcon,
    ExclamationCircleIcon,
    ExclamationTriangleIcon,
    PlusIcon,
    RocketLaunchIcon,
    TrashIcon,
} from '@heroicons/react/16/solid';
import { useState } from 'react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Select } from '@/components/catalyst/select';
import { Text } from '@/components/catalyst/text';
import type { OrderEntry, OrderShipContext, OrderValidationIssue, OrderWorkbenchState } from '@/types';
import { computeJumpMishap, formatOrderLine, type WorkbenchBudgetSummary } from './calculations';

type JumpsEditorProps = {
    workbench: OrderWorkbenchState;
    orders: OrderEntry[];
    budget: WorkbenchBudgetSummary;
    editable: boolean;
    onAddOrder: (order: Omit<OrderEntry, 'seq'>) => void;
    onRemoveOrder: (clientId: string) => void;
    onMoveOrder: (clientId: string, direction: 'up' | 'down') => void;
};

type JumpVerb = 'jump' | 'pjump' | 'move' | 'wormhole' | 'visited';
type DestKind = 'colony' | 'visited' | 'coords';

function formatCargoSummary(items: Record<string, number>): string {
    const parts = Object.entries(items)
        .filter(([, qty]) => qty > 0)
        .map(([code, qty]) => `${qty} ${code}`);
    return parts.length > 0 ? parts.join(', ') : 'Empty';
}

export function JumpsEditor({
    workbench,
    orders,
    budget,
    editable,
    onAddOrder,
    onRemoveOrder,
    onMoveOrder,
}: JumpsEditorProps) {
    const { ships, colonies, visited_systems, known_species, species } = workbench;
    const jumpOrders = orders.filter((o) => o.phase === 'jumps');

    const issuesByOrderId = new Map<number, OrderValidationIssue[]>();
    for (const iss of [...workbench.validation.errors, ...workbench.validation.warnings]) {
        if (iss.order_id) {
            const list = issuesByOrderId.get(iss.order_id) ?? [];
            list.push(iss);
            issuesByOrderId.set(iss.order_id, list);
        }
    }

    const movableShips = ships.filter(
        (s) =>
            s.status_label !== 'under_construction' &&
            s.status_label !== 'jumped_in_combat' &&
            s.status_label !== 'forced_jump',
    );
    const ownStarbases = ships.filter((s) => s.is_starbase);

    const [verb, setVerb] = useState<JumpVerb>('jump');
    const [shipIdxStr, setShipIdxStr] = useState<string>(movableShips[0] ? String(movableShips[0].idx) : '');
    const [destKind, setDestKind] = useState<DestKind>('coords');
    const [destColonyIdx, setDestColonyIdx] = useState<string>(colonies[0] ? String(colonies[0].idx) : '');
    const [destVisitedKey, setDestVisitedKey] = useState<string>(
        visited_systems[0] ? `${visited_systems[0].x},${visited_systems[0].y},${visited_systems[0].z}` : '',
    );
    const [destX, setDestX] = useState<string>(colonies[0] ? String(colonies[0].x) : '0');
    const [destY, setDestY] = useState<string>(colonies[0] ? String(colonies[0].y) : '0');
    const [destZ, setDestZ] = useState<string>(colonies[0] ? String(colonies[0].z) : '0');
    const [destPN, setDestPN] = useState<string>('');
    const [portalRef, setPortalRef] = useState<string>(ownStarbases[0] ? `own:${ownStarbases[0].idx}` : '');
    const [wormholeColonyIdx, setWormholeColonyIdx] = useState<string>('');
    const [formError, setFormError] = useState<string | null>(null);

    const selectedShip: OrderShipContext | undefined = ships.find((s) => String(s.idx) === shipIdxStr);

    // Resolve destination coordinates for live mishap preview
    let previewDestCoords: { x: number; y: number; z: number } | null = null;
    if (verb === 'jump' || verb === 'pjump') {
        if (destKind === 'colony') {
            const c = colonies.find((col) => String(col.idx) === destColonyIdx);
            if (c) {
                previewDestCoords = { x: c.x, y: c.y, z: c.z };
            }
        } else if (destKind === 'visited' && destVisitedKey) {
            const [vx, vy, vz] = destVisitedKey.split(',').map((n) => Number.parseInt(n, 10));
            if (!Number.isNaN(vx) && !Number.isNaN(vy) && !Number.isNaN(vz)) {
                previewDestCoords = { x: vx, y: vy, z: vz };
            }
        } else {
            const cx = Number.parseInt(destX, 10);
            const cy = Number.parseInt(destY, 10);
            const cz = Number.parseInt(destZ, 10);
            if (!Number.isNaN(cx) && !Number.isNaN(cy) && !Number.isNaN(cz)) {
                previewDestCoords = { x: cx, y: cy, z: cz };
            }
        }
    }

    const liveMishap =
        verb === 'jump' && selectedShip && previewDestCoords
            ? computeJumpMishap(
                  selectedShip.x,
                  selectedShip.y,
                  selectedShip.z,
                  previewDestCoords.x,
                  previewDestCoords.y,
                  previewDestCoords.z,
                  species.techs.gv,
                  selectedShip.age,
              )
            : null;

    function handleQuickSelectShip(ship: OrderShipContext) {
        setShipIdxStr(String(ship.idx));
        setVerb(ship.sub_light || ship.is_starbase ? 'move' : 'jump');
        setDestX(String(ship.x));
        setDestY(String(ship.y));
        setDestZ(String(ship.z));
        setFormError(null);
    }

    function handleAdd() {
        setFormError(null);

        if (verb === 'visited') {
            const x = Number.parseInt(destX, 10);
            const y = Number.parseInt(destY, 10);
            const z = Number.parseInt(destZ, 10);
            if (Number.isNaN(x) || Number.isNaN(y) || Number.isNaN(z) || x < 0 || y < 0 || z < 0) {
                setFormError('Enter non-negative (X, Y, Z) coordinates.');
                return;
            }
            onAddOrder({
                phase: 'jumps',
                kind: 'visited',
                x,
                y,
                z,
            });
            return;
        }

        if (!selectedShip) {
            setFormError('Select a ship to order.');
            return;
        }

        if (verb === 'move') {
            const x = Number.parseInt(destX, 10);
            const y = Number.parseInt(destY, 10);
            const z = Number.parseInt(destZ, 10);
            if (Number.isNaN(x) || Number.isNaN(y) || Number.isNaN(z) || x < 0 || y < 0 || z < 0) {
                setFormError('Enter non-negative destination coordinates.');
                return;
            }
            if (
                Math.abs(x - selectedShip.x) > 1 ||
                Math.abs(y - selectedShip.y) > 1 ||
                Math.abs(z - selectedShip.z) > 1 ||
                (x === selectedShip.x && y === selectedShip.y && z === selectedShip.z)
            ) {
                setFormError(
                    'Move destination must be within 1 parsec on each axis and different from current sector.',
                );
                return;
            }
            onAddOrder({
                phase: 'jumps',
                kind: 'move',
                ship_idx: selectedShip.idx,
                ship_name: selectedShip.name,
                dest_x: x,
                dest_y: y,
                dest_z: z,
            });
            return;
        }

        if (verb === 'wormhole') {
            const colIdx = wormholeColonyIdx ? Number.parseInt(wormholeColonyIdx, 10) : null;
            const col = colIdx !== null ? colonies.find((c) => c.idx === colIdx) : undefined;
            onAddOrder({
                phase: 'jumps',
                kind: 'wormhole',
                ship_idx: selectedShip.idx,
                ship_name: selectedShip.name,
                dest_nampla_idx: col ? col.idx : null,
                dest_nampla_name: col ? col.name : null,
            });
            return;
        }

        // Jump or Pjump
        let destPayload: Partial<OrderEntry> = {};
        if (destKind === 'colony') {
            const c = colonies.find((col) => String(col.idx) === destColonyIdx);
            if (!c) {
                setFormError('Select a destination colony.');
                return;
            }
            destPayload = { dest_nampla_idx: c.idx, dest_nampla_name: c.name };
        } else if (destKind === 'visited') {
            const [vx, vy, vz] = destVisitedKey.split(',').map((n) => Number.parseInt(n, 10));
            if (Number.isNaN(vx) || Number.isNaN(vy) || Number.isNaN(vz)) {
                setFormError('Select a visited system.');
                return;
            }
            const pn = destPN.trim() ? Number.parseInt(destPN, 10) : null;
            if (pn !== null && (Number.isNaN(pn) || pn < 1 || pn > 9)) {
                setFormError('Orbit must be between 1 and 9.');
                return;
            }
            destPayload = { dest_x: vx, dest_y: vy, dest_z: vz, dest_pn: pn };
        } else {
            const cx = Number.parseInt(destX, 10);
            const cy = Number.parseInt(destY, 10);
            const cz = Number.parseInt(destZ, 10);
            if (Number.isNaN(cx) || Number.isNaN(cy) || Number.isNaN(cz) || cx < 0 || cy < 0 || cz < 0) {
                setFormError('Enter non-negative destination coordinates.');
                return;
            }
            const pn = destPN.trim() ? Number.parseInt(destPN, 10) : null;
            if (pn !== null && (Number.isNaN(pn) || pn < 1 || pn > 9)) {
                setFormError('Orbit must be between 1 and 9.');
                return;
            }
            destPayload = { dest_x: cx, dest_y: cy, dest_z: cz, dest_pn: pn };
        }

        if (verb === 'pjump') {
            if (!portalRef) {
                setFormError('Select a jump-portal starbase.');
                return;
            }
            let portalSpeciesId: number | null = null;
            let portalShipIdx: number | null = null;
            let portalShipName: string | null = null;
            if (portalRef.startsWith('own:')) {
                const idx = Number.parseInt(portalRef.slice(4), 10);
                const sb = ownStarbases.find((s) => s.idx === idx);
                if (!sb) {
                    setFormError('Selected starbase not found.');
                    return;
                }
                portalShipIdx = sb.idx;
                portalShipName = sb.name;
            } else if (portalRef.startsWith('ally:')) {
                const [, spIdStr, idxStr] = portalRef.split(':');
                const spId = Number.parseInt(spIdStr, 10);
                const idx = Number.parseInt(idxStr, 10);
                const sp = known_species.find((k) => k.species_id === spId);
                const sb = sp?.starbases.find((b) => b.idx === idx);
                if (!sp || !sb) {
                    setFormError('Selected allied starbase not found.');
                    return;
                }
                portalSpeciesId = sp.species_id;
                portalShipIdx = sb.idx;
                portalShipName = sb.name;
            }
            onAddOrder({
                phase: 'jumps',
                kind: 'pjump',
                ship_idx: selectedShip.idx,
                ship_name: selectedShip.name,
                ...destPayload,
                portal_species_id: portalSpeciesId,
                portal_ship_idx: portalShipIdx,
                portal_ship_name: portalShipName,
            });
            return;
        }

        onAddOrder({
            phase: 'jumps',
            kind: 'jump',
            ship_idx: selectedShip.idx,
            ship_name: selectedShip.name,
            ...destPayload,
        });
    }

    // Group ships by sector for the roster card
    const shipsBySector = new Map<string, OrderShipContext[]>();
    for (const sh of ships) {
        const key = `${sh.x}, ${sh.y}, ${sh.z}`;
        const list = shipsBySector.get(key) ?? [];
        list.push(sh);
        shipsBySector.set(key, list);
    }

    return (
        <div className="space-y-5">
            <section className="rounded-xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-zinc-900">
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <div>
                        <Subheading>Fleet Roster ({ships.length})</Subheading>
                        <Text className="mt-0.5">Ships available at the start of Turn {workbench.turn.turn_no}.</Text>
                    </div>
                    {ships.length > 0 && (
                        <Badge color={budget.unorderedFtlShipIdxs.length === 0 ? 'emerald' : 'amber'}>
                            {budget.unorderedFtlShipIdxs.length} unordered FTL
                        </Badge>
                    )}
                </div>

                {ships.length === 0 ? (
                    <p className="mt-3 text-sm text-zinc-500 dark:text-zinc-400">
                        You have no active ships yet. Queue ship construction in the Production tab to build your fleet.
                    </p>
                ) : (
                    <div className="mt-4 space-y-3">
                        {Array.from(shipsBySector.entries()).map(([sector, sectorShips]) => (
                            <div key={sector} className="rounded-lg border border-zinc-200 dark:border-zinc-800">
                                <div className="border-b border-zinc-200 bg-zinc-50 px-3.5 py-2 text-xs font-semibold text-zinc-600 dark:border-zinc-800 dark:bg-zinc-800/50 dark:text-zinc-300">
                                    Sector ({sector})
                                </div>
                                <ul className="divide-y divide-zinc-200 dark:divide-zinc-800">
                                    {sectorShips.map((sh) => {
                                        const isOrdered = budget.orderedShipIdxs.has(sh.idx);
                                        const canMove =
                                            sh.status_label !== 'under_construction' &&
                                            sh.status_label !== 'jumped_in_combat' &&
                                            sh.status_label !== 'forced_jump';
                                        return (
                                            <li
                                                key={sh.idx}
                                                className="flex flex-wrap items-center justify-between gap-2 px-3.5 py-2.5 text-sm"
                                            >
                                                <div className="flex flex-wrap items-center gap-2">
                                                    <span className="font-mono text-xs font-semibold text-zinc-900 dark:text-white">
                                                        {sh.ship_ref}
                                                    </span>
                                                    <Badge color="zinc">Age {sh.age}</Badge>
                                                    <span className="text-xs text-zinc-500 dark:text-zinc-400">
                                                        {sh.status_label.replace(/_/g, ' ')} · Cargo:{' '}
                                                        {formatCargoSummary(sh.items)}
                                                    </span>
                                                </div>
                                                <div className="flex items-center gap-2">
                                                    {isOrdered ? (
                                                        <Badge color="emerald">Ordered</Badge>
                                                    ) : canMove ? (
                                                        <Badge color="amber">Unordered</Badge>
                                                    ) : (
                                                        <Badge color="zinc">Immobile</Badge>
                                                    )}
                                                    {editable && canMove && !isOrdered && (
                                                        <Button
                                                            outline
                                                            type="button"
                                                            onClick={() => handleQuickSelectShip(sh)}
                                                        >
                                                            <RocketLaunchIcon />
                                                            Plan
                                                        </Button>
                                                    )}
                                                </div>
                                            </li>
                                        );
                                    })}
                                </ul>
                            </div>
                        ))}
                    </div>
                )}
            </section>

            <section className="rounded-xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-zinc-900">
                <Subheading>Queued Jump Orders ({jumpOrders.length})</Subheading>

                {jumpOrders.length === 0 ? (
                    <p className="mt-2 text-sm text-zinc-500 dark:text-zinc-400">No movement orders queued yet.</p>
                ) : (
                    <ol className="mt-3 divide-y divide-zinc-200 rounded-lg border border-zinc-200 dark:divide-zinc-800 dark:border-zinc-800">
                        {jumpOrders.map((ord, idx) => {
                            const sh =
                                ord.ship_idx !== null && ord.ship_idx !== undefined
                                    ? ships.find((s) => s.idx === ord.ship_idx)
                                    : undefined;
                            let mishap = null;
                            if (ord.kind === 'jump' && sh) {
                                let tx = ord.dest_x;
                                let ty = ord.dest_y;
                                let tz = ord.dest_z;
                                if (ord.dest_nampla_idx !== null && ord.dest_nampla_idx !== undefined) {
                                    const c = colonies.find((col) => col.idx === ord.dest_nampla_idx);
                                    if (c) {
                                        tx = c.x;
                                        ty = c.y;
                                        tz = c.z;
                                    }
                                }
                                if (
                                    tx !== null &&
                                    tx !== undefined &&
                                    ty !== null &&
                                    ty !== undefined &&
                                    tz !== null &&
                                    tz !== undefined
                                ) {
                                    mishap = computeJumpMishap(sh.x, sh.y, sh.z, tx, ty, tz, species.techs.gv, sh.age);
                                }
                            }
                            const issues = ord.id ? (issuesByOrderId.get(ord.id) ?? []) : [];
                            const key = ord.client_id ?? String(ord.id ?? idx);

                            return (
                                <li key={key} className="px-3.5 py-2.5">
                                    <div className="flex flex-wrap items-center justify-between gap-2">
                                        <div className="flex min-w-0 flex-wrap items-center gap-2.5">
                                            <span className="font-mono text-xs text-zinc-400">{idx + 1}.</span>
                                            <span className="font-mono text-xs font-medium text-zinc-900 dark:text-zinc-100">
                                                {formatOrderLine(ord, workbench)}
                                            </span>
                                            {mishap && (
                                                <Badge
                                                    color={
                                                        mishap.riskLevel === 'high'
                                                            ? 'red'
                                                            : mishap.riskLevel === 'moderate'
                                                              ? 'amber'
                                                              : 'emerald'
                                                    }
                                                >
                                                    {mishap.distance.toFixed(1)} pc · {mishap.mishapPercent}% mishap
                                                </Badge>
                                            )}
                                        </div>

                                        {editable && ord.client_id && (
                                            <div className="flex items-center gap-1">
                                                <button
                                                    type="button"
                                                    onClick={() => onMoveOrder(ord.client_id!, 'up')}
                                                    disabled={idx === 0}
                                                    aria-label="Move order up"
                                                    className="rounded p-1 text-zinc-500 hover:bg-zinc-100 hover:text-zinc-900 disabled:opacity-30 dark:hover:bg-zinc-800 dark:hover:text-white"
                                                >
                                                    <ArrowUpIcon className="size-3.5" />
                                                </button>
                                                <button
                                                    type="button"
                                                    onClick={() => onMoveOrder(ord.client_id!, 'down')}
                                                    disabled={idx === jumpOrders.length - 1}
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
            </section>

            {editable && (
                <section className="rounded-xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-zinc-900">
                    <Subheading>Plan Movement Order</Subheading>

                    <div className="mt-4 space-y-4">
                        <div className="grid gap-3 sm:grid-cols-12">
                            <Field className="sm:col-span-4">
                                <Label>Order Type</Label>
                                <Select
                                    value={verb}
                                    onChange={(e) => {
                                        setVerb(e.target.value as JumpVerb);
                                        setFormError(null);
                                    }}
                                >
                                    <option value="jump">Jump (FTL)</option>
                                    <option value="pjump">Portal Jump (Pjump)</option>
                                    <option value="move">Move (1 parsec sub-light)</option>
                                    <option value="wormhole">Wormhole</option>
                                    <option value="visited">Mark System Visited</option>
                                </Select>
                            </Field>

                            {verb !== 'visited' && (
                                <Field className="sm:col-span-8">
                                    <Label>Ship</Label>
                                    <Select value={shipIdxStr} onChange={(e) => setShipIdxStr(e.target.value)}>
                                        <option value="">Select ship…</option>
                                        {movableShips.map((sh) => (
                                            <option key={sh.idx} value={String(sh.idx)}>
                                                {sh.ship_ref} · ({sh.x},{sh.y},{sh.z}) · age {sh.age}
                                                {budget.orderedShipIdxs.has(sh.idx) ? ' [ordered]' : ''}
                                            </option>
                                        ))}
                                    </Select>
                                </Field>
                            )}
                        </div>

                        {(verb === 'jump' || verb === 'pjump') && (
                            <div className="space-y-3">
                                <div className="inline-flex rounded-lg border border-zinc-200 bg-zinc-50 p-0.5 text-xs dark:border-zinc-800 dark:bg-zinc-950">
                                    <button
                                        type="button"
                                        onClick={() => setDestKind('coords')}
                                        className={`rounded-md px-2.5 py-1 font-medium transition ${
                                            destKind === 'coords'
                                                ? 'bg-white text-zinc-900 shadow-xs dark:bg-zinc-800 dark:text-white'
                                                : 'text-zinc-600 dark:text-zinc-400'
                                        }`}
                                    >
                                        Coordinates (X, Y, Z)
                                    </button>
                                    {colonies.length > 0 && (
                                        <button
                                            type="button"
                                            onClick={() => setDestKind('colony')}
                                            className={`rounded-md px-2.5 py-1 font-medium transition ${
                                                destKind === 'colony'
                                                    ? 'bg-white text-zinc-900 shadow-xs dark:bg-zinc-800 dark:text-white'
                                                    : 'text-zinc-600 dark:text-zinc-400'
                                            }`}
                                        >
                                            Owned Colony
                                        </button>
                                    )}
                                    {visited_systems.length > 0 && (
                                        <button
                                            type="button"
                                            onClick={() => setDestKind('visited')}
                                            className={`rounded-md px-2.5 py-1 font-medium transition ${
                                                destKind === 'visited'
                                                    ? 'bg-white text-zinc-900 shadow-xs dark:bg-zinc-800 dark:text-white'
                                                    : 'text-zinc-600 dark:text-zinc-400'
                                            }`}
                                        >
                                            Visited System
                                        </button>
                                    )}
                                </div>

                                {destKind === 'colony' && (
                                    <Field>
                                        <Label>Destination Colony</Label>
                                        <Select
                                            value={destColonyIdx}
                                            onChange={(e) => setDestColonyIdx(e.target.value)}
                                        >
                                            {colonies.map((c) => (
                                                <option key={c.idx} value={String(c.idx)}>
                                                    PL {c.name} ({c.x}, {c.y}, {c.z} #{c.pn})
                                                </option>
                                            ))}
                                        </Select>
                                    </Field>
                                )}

                                {destKind === 'visited' && (
                                    <div className="grid gap-3 sm:grid-cols-12">
                                        <Field className="sm:col-span-9">
                                            <Label>Visited System</Label>
                                            <Select
                                                value={destVisitedKey}
                                                onChange={(e) => setDestVisitedKey(e.target.value)}
                                            >
                                                {visited_systems.map((sys) => {
                                                    const k = `${sys.x},${sys.y},${sys.z}`;
                                                    return (
                                                        <option key={k} value={k}>
                                                            ({sys.x}, {sys.y}, {sys.z}) · {sys.star_code}
                                                            {sys.worm_here ? ' · Wormhole' : ''}
                                                        </option>
                                                    );
                                                })}
                                            </Select>
                                        </Field>
                                        <Field className="sm:col-span-3">
                                            <Label>Orbit (1–9, opt)</Label>
                                            <Input
                                                type="number"
                                                min={1}
                                                max={9}
                                                value={destPN}
                                                onChange={(e) => setDestPN(e.target.value)}
                                                placeholder="Deep"
                                            />
                                        </Field>
                                    </div>
                                )}

                                {destKind === 'coords' && (
                                    <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
                                        <Field>
                                            <Label>X</Label>
                                            <Input
                                                type="number"
                                                min={0}
                                                value={destX}
                                                onChange={(e) => setDestX(e.target.value)}
                                            />
                                        </Field>
                                        <Field>
                                            <Label>Y</Label>
                                            <Input
                                                type="number"
                                                min={0}
                                                value={destY}
                                                onChange={(e) => setDestY(e.target.value)}
                                            />
                                        </Field>
                                        <Field>
                                            <Label>Z</Label>
                                            <Input
                                                type="number"
                                                min={0}
                                                value={destZ}
                                                onChange={(e) => setDestZ(e.target.value)}
                                            />
                                        </Field>
                                        <Field>
                                            <Label>Orbit (1–9, opt)</Label>
                                            <Input
                                                type="number"
                                                min={1}
                                                max={9}
                                                value={destPN}
                                                onChange={(e) => setDestPN(e.target.value)}
                                                placeholder="Deep"
                                            />
                                        </Field>
                                    </div>
                                )}

                                {verb === 'pjump' && (
                                    <Field>
                                        <Label>Jump-Portal Starbase</Label>
                                        <Select value={portalRef} onChange={(e) => setPortalRef(e.target.value)}>
                                            <option value="">Select starbase…</option>
                                            {ownStarbases.map((sb) => (
                                                <option key={`own-${sb.idx}`} value={`own:${sb.idx}`}>
                                                    {sb.ship_ref} · ({sb.x},{sb.y},{sb.z})
                                                </option>
                                            ))}
                                            {known_species.flatMap((sp) =>
                                                sp.starbases.map((sb) => (
                                                    <option
                                                        key={`ally-${sp.species_id}-${sb.idx}`}
                                                        value={`ally:${sp.species_id}:${sb.idx}`}
                                                    >
                                                        SP {sp.name} · {sb.ship_ref} ({sb.x},{sb.y},{sb.z})
                                                    </option>
                                                )),
                                            )}
                                        </Select>
                                    </Field>
                                )}

                                {liveMishap && (
                                    <div
                                        className={`flex flex-wrap items-center justify-between gap-2 rounded-lg border px-3.5 py-2.5 text-xs ${
                                            liveMishap.riskLevel === 'high'
                                                ? 'border-red-200 bg-red-50 text-red-900 dark:border-red-500/30 dark:bg-red-950/30 dark:text-red-200'
                                                : liveMishap.riskLevel === 'moderate'
                                                  ? 'border-amber-200 bg-amber-50 text-amber-900 dark:border-amber-500/30 dark:bg-amber-950/30 dark:text-amber-200'
                                                  : 'border-emerald-200 bg-emerald-50 text-emerald-900 dark:border-emerald-500/30 dark:bg-emerald-950/30 dark:text-emerald-200'
                                        }`}
                                    >
                                        <span>
                                            Distance:{' '}
                                            <strong className="tabular-nums">
                                                {liveMishap.distance.toFixed(2)} pc
                                            </strong>{' '}
                                            · GV {species.techs.gv} · Ship age {selectedShip?.age ?? 0}
                                        </span>
                                        <span className="font-semibold tabular-nums">
                                            Mishap risk: {liveMishap.mishapPercent}%
                                        </span>
                                    </div>
                                )}
                            </div>
                        )}

                        {(verb === 'move' || verb === 'visited') && (
                            <div className="grid grid-cols-3 gap-3">
                                <Field>
                                    <Label>X</Label>
                                    <Input
                                        type="number"
                                        min={0}
                                        value={destX}
                                        onChange={(e) => setDestX(e.target.value)}
                                    />
                                </Field>
                                <Field>
                                    <Label>Y</Label>
                                    <Input
                                        type="number"
                                        min={0}
                                        value={destY}
                                        onChange={(e) => setDestY(e.target.value)}
                                    />
                                </Field>
                                <Field>
                                    <Label>Z</Label>
                                    <Input
                                        type="number"
                                        min={0}
                                        value={destZ}
                                        onChange={(e) => setDestZ(e.target.value)}
                                    />
                                </Field>
                            </div>
                        )}

                        {verb === 'wormhole' && (
                            <Field>
                                <Label>Optional Arrival Colony (orbit on arrival)</Label>
                                <Select
                                    value={wormholeColonyIdx}
                                    onChange={(e) => setWormholeColonyIdx(e.target.value)}
                                >
                                    <option value="">Deep space on arrival</option>
                                    {colonies.map((c) => (
                                        <option key={c.idx} value={String(c.idx)}>
                                            PL {c.name} ({c.x}, {c.y}, {c.z})
                                        </option>
                                    ))}
                                </Select>
                            </Field>
                        )}

                        {formError && <p className="text-xs font-medium text-red-600 dark:text-red-400">{formError}</p>}

                        <div className="flex justify-end">
                            <Button type="button" outline onClick={handleAdd}>
                                <PlusIcon />
                                Add Movement Order
                            </Button>
                        </div>
                    </div>
                </section>
            )}
        </div>
    );
}
