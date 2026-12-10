import {
    ExclamationCircleIcon,
    ExclamationTriangleIcon,
    PlusIcon,
    ShieldExclamationIcon,
    TrashIcon,
} from '@heroicons/react/16/solid';
import { useMemo, useState } from 'react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Checkbox, CheckboxField } from '@/components/catalyst/checkbox';
import { Description, Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Select } from '@/components/catalyst/select';
import { Switch, SwitchField } from '@/components/catalyst/switch';
import { Text } from '@/components/catalyst/text';
import type { OrderEntry, OrderValidationIssue, OrderWorkbenchState } from '@/types';
import { computeProjectedShipSectors, formatOrderLine } from './calculations';

type BattlePhase = 'combat' | 'strikes';

type BattleCard = {
    battle: OrderEntry;
    children: OrderEntry[];
};

type Sector = { x: number; y: number; z: number };

const ENGAGE_OPTIONS: { option: number; label: string; needsPlanet: boolean; description: string }[] = [
    { option: 0, label: 'Defense in place', needsPlanet: false, description: 'Fight only if attacked here.' },
    { option: 1, label: 'Deep space defense', needsPlanet: false, description: 'Meet attackers in deep space.' },
    { option: 2, label: 'Planet defense', needsPlanet: true, description: 'Defend the planet in this orbit.' },
    { option: 3, label: 'Deep space fight', needsPlanet: false, description: 'Seek out the enemy in deep space.' },
    { option: 4, label: 'Planet attack', needsPlanet: true, description: 'Hit military targets at the planet.' },
    { option: 5, label: 'Planet bombardment', needsPlanet: true, description: 'Attack, then bombard the colony.' },
    { option: 6, label: 'Germ warfare', needsPlanet: true, description: 'Attack, then drop every GW bomb.' },
    { option: 7, label: 'Siege', needsPlanet: true, description: 'Attack, then besiege the colony.' },
];

const TARGET_OPTIONS = [
    { value: 1, label: '1 · Warships' },
    { value: 2, label: '2 · Transports' },
    { value: 3, label: '3 · Starbases' },
    { value: 4, label: '4 · Planetary defenses' },
];

const CHILD_ORDER = ['engage', 'attack', 'hijack', 'target', 'withdraw', 'haven', 'hide', 'summary'];

function parseIntOrNull(v: string): number | null {
    if (v.trim() === '') {
        return null;
    }
    const n = Number.parseInt(v, 10);
    return Number.isNaN(n) ? null : n;
}

function sectorKey(s: Sector): string {
    return `${s.x},${s.y},${s.z}`;
}

function battleSector(o: OrderEntry): Sector | null {
    if (o.battle_x === null || o.battle_x === undefined) {
        return null;
    }
    if (o.battle_y === null || o.battle_y === undefined || o.battle_z === null || o.battle_z === undefined) {
        return null;
    }
    return { x: o.battle_x, y: o.battle_y, z: o.battle_z };
}

function groupBattleCards(rows: OrderEntry[]): { orphans: OrderEntry[]; cards: BattleCard[] } {
    const orphans: OrderEntry[] = [];
    const cards: BattleCard[] = [];
    for (const row of rows) {
        if (row.kind.toLowerCase() === 'battle') {
            cards.push({ battle: row, children: [] });
        } else if (cards.length === 0) {
            orphans.push(row);
        } else {
            cards[cards.length - 1].children.push(row);
        }
    }
    return { orphans, cards };
}

function flattenCards(orphans: OrderEntry[], cards: BattleCard[]): OrderEntry[] {
    return [...orphans, ...cards.flatMap((c) => [c.battle, ...c.children])];
}

type BattleEditorProps = {
    phase: BattlePhase;
    workbench: OrderWorkbenchState;
    orders: OrderEntry[];
    editable: boolean;
    onReplacePhaseOrders: (phase: BattlePhase, rows: Omit<OrderEntry, 'seq'>[]) => void;
};

export function BattleEditor({ phase, workbench, orders, editable, onReplacePhaseOrders }: BattleEditorProps) {
    const isStrikes = phase === 'strikes';
    const phaseRows = useMemo(() => orders.filter((o) => o.phase === phase), [orders, phase]);
    const { orphans, cards } = useMemo(() => groupBattleCards(phaseRows), [phaseRows]);

    const projected = useMemo(() => computeProjectedShipSectors(workbench, orders), [workbench, orders]);

    // Sectors where the species will be when the phase's battles start.
    const presenceSectors = useMemo(() => {
        const map = new Map<string, { sector: Sector; ships: number; colonies: string[] }>();
        const touch = (s: Sector) => {
            const k = sectorKey(s);
            let entry = map.get(k);
            if (!entry) {
                entry = { sector: s, ships: 0, colonies: [] };
                map.set(k, entry);
            }
            return entry;
        };
        for (const col of workbench.colonies) {
            if (col.is_populated) {
                touch({ x: col.x, y: col.y, z: col.z }).colonies.push(col.name);
            }
        }
        for (const sh of workbench.ships) {
            if (sh.status_label === 'jumped_in_combat' || sh.status_label === 'forced_jump') {
                continue;
            }
            const pos = isStrikes ? projected.get(sh.idx) : { x: sh.x, y: sh.y, z: sh.z };
            if (pos) {
                touch({ x: pos.x, y: pos.y, z: pos.z }).ships++;
            }
        }
        return map;
    }, [workbench, projected, isStrikes]);

    const suggestedSectors = useMemo(
        () => [...presenceSectors.values()].filter((p) => !cards.some((c) => keyOf(c.battle) === sectorKey(p.sector))),
        [presenceSectors, cards],
    );

    const issuesByOrderId = useMemo(() => {
        const map = new Map<number, OrderValidationIssue[]>();
        for (const iss of [...workbench.validation.errors, ...workbench.validation.warnings]) {
            if (iss.order_id && iss.phase === phase) {
                map.set(iss.order_id, [...(map.get(iss.order_id) ?? []), iss]);
            }
        }
        return map;
    }, [workbench.validation, phase]);

    const [newSectorKey, setNewSectorKey] = useState('');
    const [manualX, setManualX] = useState('');
    const [manualY, setManualY] = useState('');
    const [manualZ, setManualZ] = useState('');
    const [formError, setFormError] = useState<string | null>(null);

    const selectedNewSector = newSectorKey || (suggestedSectors[0] ? sectorKey(suggestedSectors[0].sector) : 'manual');

    function commit(nextOrphans: OrderEntry[], nextCards: BattleCard[]) {
        onReplacePhaseOrders(phase, flattenCards(nextOrphans, nextCards));
    }

    function updateCard(index: number, fn: (card: BattleCard) => BattleCard) {
        commit(
            orphans,
            cards.map((c, i) => (i === index ? fn(c) : c)),
        );
    }

    function childRow(card: BattleCard, kind: string, fields: Partial<OrderEntry> = {}): OrderEntry {
        return {
            phase,
            seq: 0,
            kind,
            battle_x: card.battle.battle_x,
            battle_y: card.battle.battle_y,
            battle_z: card.battle.battle_z,
            ...fields,
        };
    }

    function withChild(card: BattleCard, row: OrderEntry): BattleCard {
        const rank = (k: string) => CHILD_ORDER.indexOf(k.toLowerCase());
        const children = [...card.children];
        let insertAt = children.length;
        for (let i = 0; i < children.length; i++) {
            if (rank(children[i].kind) > rank(row.kind)) {
                insertAt = i;
                break;
            }
        }
        children.splice(insertAt, 0, row);
        return { ...card, children };
    }

    function setSingleChild(index: number, kind: string, fields: Partial<OrderEntry> | null) {
        updateCard(index, (card) => {
            const existing = card.children.find((c) => c.kind.toLowerCase() === kind);
            if (fields === null) {
                return { ...card, children: card.children.filter((c) => c !== existing) };
            }
            if (existing) {
                return {
                    ...card,
                    children: card.children.map((c) => (c === existing ? { ...c, ...fields } : c)),
                };
            }
            return withChild(card, childRow(card, kind, fields));
        });
    }

    function handleAddBattle() {
        let sector: Sector | null = null;
        if (selectedNewSector === 'manual') {
            const x = parseIntOrNull(manualX);
            const y = parseIntOrNull(manualY);
            const z = parseIntOrNull(manualZ);
            if (x === null || y === null || z === null || x < 0 || y < 0 || z < 0) {
                setFormError('Enter X, Y and Z coordinates (0 or more).');
                return;
            }
            sector = { x, y, z };
        } else {
            sector = presenceSectors.get(selectedNewSector)?.sector ?? null;
        }
        if (!sector) {
            setFormError('Choose a sector.');
            return;
        }
        if (cards.some((c) => keyOf(c.battle) === sectorKey(sector))) {
            setFormError(`Sector ${sector.x} ${sector.y} ${sector.z} already has a battle card.`);
            return;
        }
        setFormError(null);
        setNewSectorKey('');
        setManualX('');
        setManualY('');
        setManualZ('');
        commit(orphans, [
            ...cards,
            {
                battle: { phase, seq: 0, kind: 'battle', battle_x: sector.x, battle_y: sector.y, battle_z: sector.z },
                children: [],
            },
        ]);
    }

    return (
        <div className="space-y-6">
            <section className="rounded-xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-zinc-900">
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <div>
                        <Subheading>{isStrikes ? 'Strike Battles' : 'Combat Battles'}</Subheading>
                        <Text className="mt-0.5 text-xs">
                            {isStrikes
                                ? 'Strikes run after ships arrive. Only Engage options 0–4 are allowed; sectors are suggested from where your ships will be after jumps.'
                                : 'Combat runs before ships depart. Each card opens a battle in one sector where you have ships or populated colonies.'}
                        </Text>
                    </div>
                    <Badge color="zinc">
                        {cards.length} {cards.length === 1 ? 'battle' : 'battles'}
                    </Badge>
                </div>

                {orphans.length > 0 && (
                    <div className="mt-4 rounded-lg border border-red-200 bg-red-50 px-3.5 py-3 text-sm text-red-900 dark:border-red-500/30 dark:bg-red-950/30 dark:text-red-200">
                        <p className="flex items-center gap-1.5 font-medium">
                            <ExclamationCircleIcon className="size-4" />
                            These orders come before any Battle order, so the engine ignores them.
                        </p>
                        <ul className="mt-2 space-y-1">
                            {orphans.map((ord, i) => (
                                <li key={ord.client_id ?? ord.id ?? i} className="flex items-center justify-between">
                                    <span className="font-mono text-xs">{formatOrderLine(ord, workbench)}</span>
                                    {editable && (
                                        <button
                                            type="button"
                                            onClick={() =>
                                                commit(
                                                    orphans.filter((o) => o !== ord),
                                                    cards,
                                                )
                                            }
                                            className="rounded p-1 hover:bg-red-100 dark:hover:bg-red-900/40"
                                            aria-label="Remove order"
                                        >
                                            <TrashIcon className="size-4" />
                                        </button>
                                    )}
                                </li>
                            ))}
                        </ul>
                    </div>
                )}

                {cards.length === 0 && (
                    <div className="mt-4 rounded-lg border border-dashed border-zinc-200 px-4 py-6 text-center text-sm text-zinc-500 dark:border-zinc-800 dark:text-zinc-400">
                        No {isStrikes ? 'strike' : 'combat'} battles ordered. Your ships defend in place by default if
                        attacked.
                    </div>
                )}
            </section>

            {cards.map((card, index) => (
                <BattleCardView
                    key={card.battle.client_id ?? card.battle.id ?? index}
                    card={card}
                    phase={phase}
                    workbench={workbench}
                    projected={projected}
                    presence={presenceSectors.get(keyOf(card.battle))}
                    duplicate={cards.some((c, i) => i < index && keyOf(c.battle) === keyOf(card.battle))}
                    issuesByOrderId={issuesByOrderId}
                    editable={editable}
                    onRemove={() =>
                        commit(
                            orphans,
                            cards.filter((_, i) => i !== index),
                        )
                    }
                    onToggleEngage={(option, pn, on) =>
                        updateCard(index, (c) => {
                            const children = c.children.filter(
                                (ch) => !(ch.kind.toLowerCase() === 'engage' && ch.engage_option === option),
                            );
                            const next = { ...c, children };
                            return on ? withChild(next, childRow(c, 'engage', { engage_option: option, pn })) : next;
                        })
                    }
                    onSetEngagePlanet={(option, pn) =>
                        updateCard(index, (c) => ({
                            ...c,
                            children: c.children.map((ch) =>
                                ch.kind.toLowerCase() === 'engage' && ch.engage_option === option ? { ...ch, pn } : ch,
                            ),
                        }))
                    }
                    onAddAttack={(kind, fields) => updateCard(index, (c) => withChild(c, childRow(c, kind, fields)))}
                    onAddHide={(shipIdx) =>
                        updateCard(index, (c) => withChild(c, childRow(c, 'hide', { ship_idx: shipIdx })))
                    }
                    onRemoveChild={(row) =>
                        updateCard(index, (c) => ({ ...c, children: c.children.filter((ch) => ch !== row) }))
                    }
                    onSetSingle={(kind, fields) => setSingleChild(index, kind, fields)}
                />
            ))}

            {editable && (
                <section className="rounded-xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-zinc-900">
                    <Subheading>Add Battle Sector</Subheading>
                    <div className="mt-3 grid gap-3 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-end">
                        <Field>
                            <Label>Sector</Label>
                            <Select value={selectedNewSector} onChange={(e) => setNewSectorKey(e.target.value)}>
                                {suggestedSectors.map((p) => (
                                    <option key={sectorKey(p.sector)} value={sectorKey(p.sector)}>
                                        {p.sector.x} {p.sector.y} {p.sector.z}
                                        {p.colonies.length > 0 ? ` · PL ${p.colonies.join(', PL ')}` : ''}
                                        {p.ships > 0 ? ` · ${p.ships} ship${p.ships === 1 ? '' : 's'}` : ''}
                                    </option>
                                ))}
                                <option value="manual">Enter coordinates…</option>
                            </Select>
                        </Field>
                        <Button type="button" color="dark/zinc" onClick={handleAddBattle}>
                            <PlusIcon />
                            Add Battle
                        </Button>
                    </div>
                    {selectedNewSector === 'manual' && (
                        <div className="mt-3 grid grid-cols-3 gap-3">
                            <Field>
                                <Label>X</Label>
                                <Input
                                    type="number"
                                    min={0}
                                    value={manualX}
                                    onChange={(e) => setManualX(e.target.value)}
                                />
                            </Field>
                            <Field>
                                <Label>Y</Label>
                                <Input
                                    type="number"
                                    min={0}
                                    value={manualY}
                                    onChange={(e) => setManualY(e.target.value)}
                                />
                            </Field>
                            <Field>
                                <Label>Z</Label>
                                <Input
                                    type="number"
                                    min={0}
                                    value={manualZ}
                                    onChange={(e) => setManualZ(e.target.value)}
                                />
                            </Field>
                        </div>
                    )}
                    {formError && <p className="mt-2 text-xs text-red-600 dark:text-red-400">{formError}</p>}
                </section>
            )}
        </div>
    );
}

function keyOf(row: OrderEntry): string {
    const s = battleSector(row);
    return s ? sectorKey(s) : '?';
}

type BattleCardViewProps = {
    card: BattleCard;
    phase: BattlePhase;
    workbench: OrderWorkbenchState;
    projected: ReturnType<typeof computeProjectedShipSectors>;
    presence: { sector: Sector; ships: number; colonies: string[] } | undefined;
    duplicate: boolean;
    issuesByOrderId: Map<number, OrderValidationIssue[]>;
    editable: boolean;
    onRemove: () => void;
    onToggleEngage: (option: number, pn: number | null, on: boolean) => void;
    onSetEngagePlanet: (option: number, pn: number) => void;
    onAddAttack: (kind: 'attack' | 'hijack', fields: Partial<OrderEntry>) => void;
    onAddHide: (shipIdx: number) => void;
    onRemoveChild: (row: OrderEntry) => void;
    onSetSingle: (kind: string, fields: Partial<OrderEntry> | null) => void;
};

function BattleCardView({
    card,
    phase,
    workbench,
    projected,
    presence,
    duplicate,
    issuesByOrderId,
    editable,
    onRemove,
    onToggleEngage,
    onSetEngagePlanet,
    onAddAttack,
    onAddHide,
    onRemoveChild,
    onSetSingle,
}: BattleCardViewProps) {
    const isStrikes = phase === 'strikes';
    const sector = battleSector(card.battle);
    const byKind = (k: string) => card.children.filter((c) => c.kind.toLowerCase() === k);
    const engages = byKind('engage');
    const attacks = card.children.filter((c) => ['attack', 'hijack'].includes(c.kind.toLowerCase()));
    const targetRow = byKind('target')[0];
    const withdrawRow = byKind('withdraw')[0];
    const havenRow = byKind('haven')[0];
    const hides = byKind('hide');
    const summaryRow = byKind('summary')[0];

    const sectorColonyPN = useMemo(() => {
        if (!sector) {
            return null;
        }
        const col = workbench.colonies.find((c) => c.x === sector.x && c.y === sector.y && c.z === sector.z);
        return col?.pn ?? null;
    }, [workbench.colonies, sector]);

    const hideCandidates = useMemo(() => {
        if (!sector) {
            return [];
        }
        return workbench.ships.filter((sh) => {
            if (hides.some((h) => h.ship_idx === sh.idx)) {
                return false;
            }
            const pos = isStrikes ? projected.get(sh.idx) : { x: sh.x, y: sh.y, z: sh.z };
            if (!pos || pos.x !== sector.x || pos.y !== sector.y || pos.z !== sector.z) {
                return false;
            }
            return isStrikes || sh.status_label === 'on_surface';
        });
    }, [workbench.ships, projected, sector, hides, isStrikes]);

    const [attackKind, setAttackKind] = useState<'attack' | 'hijack'>('attack');
    const [attackTarget, setAttackTarget] = useState('all');
    const [distortedNo, setDistortedNo] = useState('');
    const [hideShip, setHideShip] = useState('');
    const [attackError, setAttackError] = useState<string | null>(null);

    // Tier 1 checks that the server repeats on save.
    const localIssues: { severity: 'error' | 'warning'; message: string }[] = [];
    if (duplicate) {
        localIssues.push({ severity: 'error', message: 'Another card already opens a battle in this sector.' });
    }
    if (!presence) {
        localIssues.push(
            isStrikes
                ? {
                      severity: 'warning',
                      message: 'None of your ships or populated colonies are expected here after jumps.',
                  }
                : {
                      severity: 'error',
                      message: 'You have no ships or populated colonies here, so the engine ignores this battle.',
                  },
        );
    }
    for (const eng of engages) {
        const meta = ENGAGE_OPTIONS.find((o) => o.option === eng.engage_option);
        if (meta?.needsPlanet && (!eng.pn || eng.pn < 1 || eng.pn > 9)) {
            localIssues.push({ severity: 'error', message: `${meta.label} needs a planet orbit from 1 to 9.` });
        }
    }
    if (withdrawRow) {
        for (const v of [withdrawRow.transport_age, withdrawRow.warship_age, withdrawRow.fleet_percent]) {
            if (v === null || v === undefined || v < 0 || v > 100) {
                localIssues.push({ severity: 'error', message: 'Withdraw conditions must each be from 0 to 100.' });
                break;
            }
        }
    }
    if (havenRow) {
        for (const v of [havenRow.haven_x, havenRow.haven_y, havenRow.haven_z]) {
            if (v === null || v === undefined || v < 0) {
                localIssues.push({ severity: 'error', message: 'Haven needs X, Y and Z coordinates (0 or more).' });
                break;
            }
        }
    }

    const serverIssues = [card.battle, ...card.children].flatMap((row) =>
        row.id ? (issuesByOrderId.get(row.id) ?? []) : [],
    );
    const allIssues = [
        ...localIssues,
        ...serverIssues.filter((s) => !localIssues.some((l) => l.message === s.message)),
    ];
    const hasError = allIssues.some((i) => i.severity === 'error');

    function handleAddAttack() {
        if (attackTarget === 'distorted') {
            const n = parseIntOrNull(distortedNo);
            if (n === null || n < 1) {
                setAttackError('Enter the distorted species number from your report.');
                return;
            }
            onAddAttack(attackKind, { distorted_no: n });
        } else if (attackTarget === 'all') {
            onAddAttack(attackKind, {});
        } else {
            onAddAttack(attackKind, { target_species_id: Number(attackTarget) });
        }
        setAttackError(null);
        setDistortedNo('');
    }

    const numberField = (
        label: string,
        value: number | null | undefined,
        onChange: (v: number | null) => void,
        props: { min?: number; max?: number } = {},
    ) => (
        <Field>
            <Label>{label}</Label>
            <Input
                type="number"
                {...props}
                disabled={!editable}
                value={value ?? ''}
                onChange={(e) => onChange(parseIntOrNull(e.target.value))}
            />
        </Field>
    );

    return (
        <section
            className={`rounded-xl border bg-white p-5 dark:bg-zinc-900 ${
                hasError ? 'border-red-300 dark:border-red-500/40' : 'border-zinc-200 dark:border-zinc-800'
            }`}
        >
            <div className="flex flex-wrap items-start justify-between gap-3">
                <div>
                    <div className="flex flex-wrap items-center gap-2">
                        <ShieldExclamationIcon className="size-4 text-zinc-500" />
                        <Subheading>Battle at {sector ? `${sector.x} ${sector.y} ${sector.z}` : '?'}</Subheading>
                        <Badge color="zinc">
                            {1 + card.children.length} {card.children.length === 0 ? 'order' : 'orders'}
                        </Badge>
                    </div>
                    <Text className="mt-0.5 text-xs">
                        {presence
                            ? [
                                  presence.colonies.length > 0 ? `PL ${presence.colonies.join(', PL ')}` : null,
                                  presence.ships > 0
                                      ? `${presence.ships} ship${presence.ships === 1 ? '' : 's'}${isStrikes ? ' expected' : ''}`
                                      : null,
                              ]
                                  .filter(Boolean)
                                  .join(' · ')
                            : 'No known presence in this sector.'}
                    </Text>
                </div>
                {editable && (
                    <Button outline type="button" onClick={onRemove}>
                        <TrashIcon />
                        Remove Battle
                    </Button>
                )}
            </div>

            {allIssues.length > 0 && (
                <div className="mt-3 space-y-1">
                    {allIssues.map((iss, i) => (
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

            <div className="mt-5 grid gap-6 md:grid-cols-2">
                <div>
                    <p className="text-sm font-medium text-zinc-900 dark:text-white">Engage</p>
                    <p className="text-xs text-zinc-500 dark:text-zinc-400">
                        With none checked, your forces defend in place.
                    </p>
                    <div className="mt-3 space-y-2.5">
                        {ENGAGE_OPTIONS.map((opt) => {
                            const row = engages.find((e) => e.engage_option === opt.option);
                            const disallowed = isStrikes && opt.option > 4;
                            return (
                                <div key={opt.option} className="flex items-start justify-between gap-3">
                                    <CheckboxField disabled={!editable || (disallowed && !row)}>
                                        <Checkbox
                                            checked={!!row}
                                            onChange={(on) =>
                                                onToggleEngage(
                                                    opt.option,
                                                    opt.needsPlanet ? (sectorColonyPN ?? 1) : null,
                                                    on,
                                                )
                                            }
                                        />
                                        <Label>
                                            {opt.option} · {opt.label}
                                        </Label>
                                        <Description>{disallowed ? 'Combat phase only.' : opt.description}</Description>
                                    </CheckboxField>
                                    {opt.needsPlanet && row && (
                                        <div className="w-24 shrink-0">
                                            <Select
                                                aria-label={`Orbit for engage ${opt.option}`}
                                                disabled={!editable}
                                                value={String(row.pn ?? '')}
                                                onChange={(e) => onSetEngagePlanet(opt.option, Number(e.target.value))}
                                            >
                                                {[1, 2, 3, 4, 5, 6, 7, 8, 9].map((pn) => (
                                                    <option key={pn} value={pn}>
                                                        Orbit {pn}
                                                    </option>
                                                ))}
                                            </Select>
                                        </div>
                                    )}
                                </div>
                            );
                        })}
                    </div>
                </div>

                <div className="space-y-5">
                    <div>
                        <p className="text-sm font-medium text-zinc-900 dark:text-white">Attack &amp; Hijack</p>
                        {attacks.length === 0 ? (
                            <p className="mt-1 text-xs text-zinc-500 dark:text-zinc-400">
                                No targets. You fight only species that attack you.
                            </p>
                        ) : (
                            <ul className="mt-2 space-y-1">
                                {attacks.map((row, i) => (
                                    <li
                                        key={row.client_id ?? row.id ?? i}
                                        className="flex items-center justify-between rounded-md bg-zinc-50 px-2.5 py-1 dark:bg-zinc-800/60"
                                    >
                                        <span className="font-mono text-xs text-zinc-800 dark:text-zinc-200">
                                            {formatOrderLine(row, workbench)}
                                            {row.target_species_id === null || row.target_species_id === undefined
                                                ? row.distorted_no
                                                    ? ''
                                                    : '  (all declared enemies)'
                                                : ''}
                                        </span>
                                        {editable && (
                                            <button
                                                type="button"
                                                onClick={() => onRemoveChild(row)}
                                                className="rounded p-1 text-zinc-500 hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-950/40"
                                                aria-label="Remove attack"
                                            >
                                                <TrashIcon className="size-3.5" />
                                            </button>
                                        )}
                                    </li>
                                ))}
                            </ul>
                        )}
                        {editable && (
                            <div className="mt-2 grid grid-cols-[6.5rem_minmax(0,1fr)] items-start gap-2">
                                <Select
                                    aria-label="Attack or hijack"
                                    value={attackKind}
                                    onChange={(e) => setAttackKind(e.target.value as 'attack' | 'hijack')}
                                >
                                    <option value="attack">Attack</option>
                                    <option value="hijack">Hijack</option>
                                </Select>
                                <div className="space-y-2">
                                    <Select
                                        aria-label="Attack target"
                                        value={attackTarget}
                                        onChange={(e) => setAttackTarget(e.target.value)}
                                    >
                                        <option value="all">All declared enemies</option>
                                        {workbench.known_species.map((sp) => (
                                            <option key={sp.species_id} value={String(sp.species_id)}>
                                                SP {sp.name} ({sp.relation})
                                            </option>
                                        ))}
                                        <option value="distorted">Distorted species number…</option>
                                    </Select>
                                    {attackTarget === 'distorted' && (
                                        <Input
                                            type="number"
                                            min={1}
                                            aria-label="Distorted species number"
                                            placeholder="e.g. 4471"
                                            value={distortedNo}
                                            onChange={(e) => setDistortedNo(e.target.value)}
                                        />
                                    )}
                                </div>
                                <div className="col-span-2 flex justify-end">
                                    <Button outline type="button" onClick={handleAddAttack}>
                                        <PlusIcon />
                                        Add {attackKind === 'hijack' ? 'Hijack' : 'Attack'}
                                    </Button>
                                </div>
                            </div>
                        )}
                        {attackError && <p className="mt-1 text-xs text-red-600 dark:text-red-400">{attackError}</p>}
                    </div>

                    <Field>
                        <Label>Target priority</Label>
                        <Select
                            disabled={!editable}
                            value={targetRow?.target ? String(targetRow.target) : ''}
                            onChange={(e) =>
                                onSetSingle('target', e.target.value ? { target: Number(e.target.value) } : null)
                            }
                        >
                            <option value="">No preference</option>
                            {TARGET_OPTIONS.map((t) => (
                                <option key={t.value} value={t.value}>
                                    {t.label}
                                </option>
                            ))}
                        </Select>
                    </Field>

                    <SwitchField disabled={!editable}>
                        <Label>Summary report only</Label>
                        <Description>Report a summary of this battle instead of every round.</Description>
                        <Switch checked={!!summaryRow} onChange={(on) => onSetSingle('summary', on ? {} : null)} />
                    </SwitchField>
                </div>
            </div>

            <div className="mt-6 grid gap-6 border-t border-zinc-200 pt-5 md:grid-cols-2 dark:border-zinc-800">
                <div>
                    <SwitchField disabled={!editable}>
                        <Label>Withdraw conditions</Label>
                        <Description>Without this, no ship withdraws (engine default 0 100 100).</Description>
                        <Switch
                            checked={!!withdrawRow}
                            onChange={(on) =>
                                onSetSingle(
                                    'withdraw',
                                    on ? { transport_age: 0, warship_age: 100, fleet_percent: 100 } : null,
                                )
                            }
                        />
                    </SwitchField>
                    {withdrawRow && (
                        <div className="mt-3 grid grid-cols-3 gap-3">
                            {numberField(
                                'Transport age',
                                withdrawRow.transport_age,
                                (v) => onSetSingle('withdraw', { transport_age: v }),
                                { min: 0, max: 100 },
                            )}
                            {numberField(
                                'Warship age',
                                withdrawRow.warship_age,
                                (v) => onSetSingle('withdraw', { warship_age: v }),
                                { min: 0, max: 100 },
                            )}
                            {numberField(
                                'Fleet loss %',
                                withdrawRow.fleet_percent,
                                (v) => onSetSingle('withdraw', { fleet_percent: v }),
                                { min: 0, max: 100 },
                            )}
                        </div>
                    )}
                </div>

                <div>
                    <SwitchField disabled={!editable}>
                        <Label>Haven sector</Label>
                        <Description>Where withdrawing ships jump. Without it, a random nearby sector.</Description>
                        <Switch
                            checked={!!havenRow}
                            onChange={(on) =>
                                onSetSingle(
                                    'haven',
                                    on
                                        ? {
                                              haven_x: sector?.x ?? 0,
                                              haven_y: sector?.y ?? 0,
                                              haven_z: sector?.z ?? 0,
                                          }
                                        : null,
                                )
                            }
                        />
                    </SwitchField>
                    {havenRow && (
                        <div className="mt-3 grid grid-cols-3 gap-3">
                            {numberField('X', havenRow.haven_x, (v) => onSetSingle('haven', { haven_x: v }), {
                                min: 0,
                            })}
                            {numberField('Y', havenRow.haven_y, (v) => onSetSingle('haven', { haven_y: v }), {
                                min: 0,
                            })}
                            {numberField('Z', havenRow.haven_z, (v) => onSetSingle('haven', { haven_z: v }), {
                                min: 0,
                            })}
                        </div>
                    )}
                </div>
            </div>

            <div className="mt-6 border-t border-zinc-200 pt-5 dark:border-zinc-800">
                <p className="text-sm font-medium text-zinc-900 dark:text-white">Hide ships</p>
                <p className="text-xs text-zinc-500 dark:text-zinc-400">
                    Landed ships stay out of the battle unless your fleet starts to lose.
                </p>
                {hides.length > 0 && (
                    <ul className="mt-2 flex flex-wrap gap-2">
                        {hides.map((row, i) => (
                            <li
                                key={row.client_id ?? row.id ?? i}
                                className="inline-flex items-center gap-1 rounded-md bg-zinc-50 py-0.5 pr-1 pl-2.5 font-mono text-xs dark:bg-zinc-800/60"
                            >
                                {formatOrderLine(row, workbench)}
                                {editable && (
                                    <button
                                        type="button"
                                        onClick={() => onRemoveChild(row)}
                                        className="rounded p-0.5 text-zinc-500 hover:text-red-600"
                                        aria-label="Remove hide"
                                    >
                                        <TrashIcon className="size-3.5" />
                                    </button>
                                )}
                            </li>
                        ))}
                    </ul>
                )}
                {editable && (
                    <div className="mt-2 flex max-w-md gap-2">
                        <Select
                            aria-label="Ship to hide"
                            value={hideShip}
                            onChange={(e) => setHideShip(e.target.value)}
                            disabled={hideCandidates.length === 0}
                        >
                            <option value="">
                                {hideCandidates.length === 0
                                    ? isStrikes
                                        ? 'No ships expected in this sector'
                                        : 'No landed ships in this sector'
                                    : 'Select ship…'}
                            </option>
                            {hideCandidates.map((sh) => (
                                <option key={sh.idx} value={String(sh.idx)}>
                                    {sh.ship_ref} · {sh.status_label.replaceAll('_', ' ')}
                                </option>
                            ))}
                        </Select>
                        <Button
                            outline
                            type="button"
                            disabled={!hideShip}
                            onClick={() => {
                                onAddHide(Number(hideShip));
                                setHideShip('');
                            }}
                        >
                            <PlusIcon />
                            Hide
                        </Button>
                    </div>
                )}
            </div>
        </section>
    );
}
