import {
    ArrowDownIcon,
    ArrowUpIcon,
    ChatBubbleLeftRightIcon,
    ExclamationCircleIcon,
    ExclamationTriangleIcon,
    PlusIcon,
    TrashIcon,
} from '@heroicons/react/16/solid';
import { useMemo, useState } from 'react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Divider } from '@/components/catalyst/divider';
import { Description, Field, Label } from '@/components/catalyst/fieldset';
import { Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Select } from '@/components/catalyst/select';
import { Switch, SwitchField } from '@/components/catalyst/switch';
import { Text } from '@/components/catalyst/text';
import { Textarea } from '@/components/catalyst/textarea';
import type { OrderEntry, OrderValidationIssue, OrderWorkbenchState } from '@/types';
import {
    collectDraftBuiltShips,
    collectDraftNamedPlanets,
    computeProjectedShipSectors,
    findZzzViolationLine,
    formatOrderLine,
    validateEntityName,
    type WorkbenchBudgetSummary,
} from './calculations';

type SequencePhase = 'pre_departure' | 'post_arrival';
type OrderCategory = 'fleet' | 'cargo' | 'diplomacy' | 'tech';

type SequenceVerb =
    | 'orbit'
    | 'land'
    | 'deep'
    | 'scan'
    | 'repair'
    | 'base'
    | 'telescope'
    | 'destroy'
    | 'transfer'
    | 'unload'
    | 'install'
    | 'name'
    | 'disband'
    | 'terraform'
    | 'message'
    | 'send'
    | 'ally'
    | 'enemy'
    | 'neutral'
    | 'teach';

type VerbMeta = {
    verb: SequenceVerb;
    label: string;
    category: OrderCategory;
    description: string;
    phases: SequencePhase[];
};

const VERB_CATALOG: VerbMeta[] = [
    // Fleet
    {
        verb: 'orbit',
        label: 'Orbit',
        category: 'fleet',
        description: 'Move a ship or starbase into orbit around a planet in its current system.',
        phases: ['pre_departure', 'post_arrival'],
    },
    {
        verb: 'land',
        label: 'Land',
        category: 'fleet',
        description: 'Land a ship on a populated own or allied colony in its current system.',
        phases: ['pre_departure', 'post_arrival'],
    },
    {
        verb: 'deep',
        label: 'Deep Space',
        category: 'fleet',
        description: 'Move a ship into deep space within its current star system.',
        phases: ['pre_departure', 'post_arrival'],
    },
    {
        verb: 'scan',
        label: 'Scan',
        category: 'fleet',
        description: 'Scan the star system where the ship is currently located.',
        phases: ['pre_departure', 'post_arrival'],
    },
    {
        verb: 'repair',
        label: 'Repair',
        category: 'fleet',
        description: 'Repair one ship using its carried DRs, or pool DRs across all ships in a sector.',
        phases: ['pre_departure', 'post_arrival'],
    },
    {
        verb: 'base',
        label: 'Base (SU)',
        category: 'fleet',
        description: 'Convert starbase units (SU) from a ship or colony into a new or existing starbase.',
        phases: ['pre_departure'],
    },
    {
        verb: 'telescope',
        label: 'Telescope',
        category: 'fleet',
        description: 'Operate a starbase gravitic telescope to detect alien ships and colonies in range.',
        phases: ['post_arrival'],
    },
    {
        verb: 'destroy',
        label: 'Destroy',
        category: 'fleet',
        description: 'Permanently scuttle one of your own ships or starbases.',
        phases: ['pre_departure', 'post_arrival'],
    },
    // Cargo & Colonies
    {
        verb: 'transfer',
        label: 'Transfer',
        category: 'cargo',
        description: 'Move cargo items between ships and colonies in the same sector (0 = all available).',
        phases: ['pre_departure', 'post_arrival'],
    },
    {
        verb: 'unload',
        label: 'Unload',
        category: 'cargo',
        description: 'Unload all CUs, IUs, and AUs from a ship onto the planet it is at and begin installing.',
        phases: ['pre_departure'],
    },
    {
        verb: 'install',
        label: 'Install',
        category: 'cargo',
        description: 'Begin installing mining (IU) and/or agricultural (AU) units on a colony using colonists.',
        phases: ['pre_departure'],
    },
    {
        verb: 'name',
        label: 'Name Planet',
        category: 'cargo',
        description: 'Name an unnamed planet at (X, Y, Z) orbit PN so later orders can reference it.',
        phases: ['pre_departure', 'post_arrival'],
    },
    {
        verb: 'disband',
        label: 'Disband',
        category: 'cargo',
        description: 'Abandon a colony, converting its economic base into CUs, IUs, and AUs.',
        phases: ['pre_departure'],
    },
    {
        verb: 'terraform',
        label: 'Terraform',
        category: 'cargo',
        description: 'Use Terraforming Plants (TP, in multiples of 3) to improve a colony environment.',
        phases: ['post_arrival'],
    },
    // Diplomacy & Messages
    {
        verb: 'message',
        label: 'Message',
        category: 'diplomacy',
        description: 'Send a multiline diplomatic message to a met species.',
        phases: ['pre_departure', 'post_arrival'],
    },
    {
        verb: 'send',
        label: 'Send EUs',
        category: 'diplomacy',
        description: 'Transfer economic units (EUs) from your treasury to a met non-enemy species.',
        phases: ['pre_departure', 'post_arrival'],
    },
    {
        verb: 'ally',
        label: 'Ally',
        category: 'diplomacy',
        description: 'Declare a met species an ally.',
        phases: ['pre_departure', 'post_arrival'],
    },
    {
        verb: 'enemy',
        label: 'Enemy',
        category: 'diplomacy',
        description: 'Declare a met species (or all species) an enemy.',
        phases: ['pre_departure', 'post_arrival'],
    },
    {
        verb: 'neutral',
        label: 'Neutral',
        category: 'diplomacy',
        description: 'Declare neutrality towards a met species (or all species).',
        phases: ['pre_departure', 'post_arrival'],
    },
    // Tech
    {
        verb: 'teach',
        label: 'Teach Tech',
        category: 'tech',
        description: 'Share knowledge of one technology (optionally capped at a level) with a met species.',
        phases: ['post_arrival'],
    },
];

const CATEGORY_TABS: { key: OrderCategory; label: string; phases: SequencePhase[] }[] = [
    { key: 'fleet', label: 'Fleet', phases: ['pre_departure', 'post_arrival'] },
    { key: 'cargo', label: 'Cargo & Colonies', phases: ['pre_departure', 'post_arrival'] },
    { key: 'diplomacy', label: 'Diplomacy & Messages', phases: ['pre_departure', 'post_arrival'] },
    { key: 'tech', label: 'Tech', phases: ['post_arrival'] },
];

const TECH_LIST: { code: 'MI' | 'MA' | 'ML' | 'GV' | 'LS' | 'BI'; name: string }[] = [
    { code: 'MI', name: 'Mining' },
    { code: 'MA', name: 'Manufacturing' },
    { code: 'ML', name: 'Military' },
    { code: 'GV', name: 'Gravitics' },
    { code: 'LS', name: 'Life Support' },
    { code: 'BI', name: 'Biology' },
];

function categoryBadgeForKind(kind: string): { label: string; color: 'zinc' | 'sky' | 'amber' | 'emerald' | 'purple' } {
    const k = kind.toLowerCase();
    if (['orbit', 'land', 'deep', 'scan', 'repair', 'base', 'telescope', 'destroy'].includes(k)) {
        return { label: 'Fleet', color: 'sky' };
    }
    if (['transfer', 'unload', 'install', 'name', 'disband', 'terraform'].includes(k)) {
        return { label: 'Cargo & Colony', color: 'amber' };
    }
    if (k === 'message') {
        return { label: 'Message', color: 'purple' };
    }
    if (['ally', 'enemy', 'neutral', 'send'].includes(k)) {
        return { label: 'Diplomacy', color: 'emerald' };
    }
    if (k === 'teach') {
        return { label: 'Tech', color: 'purple' };
    }
    return { label: k, color: 'zinc' };
}

function relationBadgeColor(relation: 'ally' | 'enemy' | 'neutral'): 'emerald' | 'red' | 'zinc' {
    switch (relation) {
        case 'ally':
            return 'emerald';
        case 'enemy':
            return 'red';
        default:
            return 'zinc';
    }
}

type SelectableShip = {
    value: string;
    idx: number | null;
    name: string;
    shipRef: string;
    isStarbase: boolean;
    x: number | null;
    y: number | null;
    z: number | null;
    moved: boolean;
    age: number;
    tonnage: number;
    statusLabel: string;
    items: Record<string, number>;
    isDraftBuilt: boolean;
};

type SelectableColony = {
    value: string;
    idx: number | null;
    name: string;
    x: number;
    y: number;
    z: number;
    pn: number;
    isHomeworld: boolean;
    isBesieged: boolean;
    miBase: number;
    maBase: number;
    items: Record<string, number>;
    isDraftNamed: boolean;
};

type PhaseSequenceEditorProps = {
    phase: SequencePhase;
    workbench: OrderWorkbenchState;
    orders: OrderEntry[];
    budget: WorkbenchBudgetSummary;
    editable: boolean;
    onAddOrder: (order: Omit<OrderEntry, 'seq'>) => void;
    onRemoveOrder: (clientId: string) => void;
    onMoveOrder: (clientId: string, direction: 'up' | 'down') => void;
    onToggleAuto?: (enabled: boolean) => void;
};

export function PhaseSequenceEditor({
    phase,
    workbench,
    orders,
    budget,
    editable,
    onAddOrder,
    onRemoveOrder,
    onMoveOrder,
    onToggleAuto,
}: PhaseSequenceEditorProps) {
    const isPostArrival = phase === 'post_arrival';
    const { species, colonies, ships, visited_systems, known_species, catalog } = workbench;

    const projectedSectors = useMemo(() => computeProjectedShipSectors(workbench, orders), [workbench, orders]);
    const draftNamedPlanets = useMemo(() => collectDraftNamedPlanets(orders, phase), [orders, phase]);
    const draftBuiltShips = useMemo(() => collectDraftBuiltShips(workbench, orders, phase), [workbench, orders, phase]);

    const builtShipRefs = useMemo(() => {
        const map = new Map<string, string>();
        for (const s of draftBuiltShips) {
            map.set(s.name.toUpperCase(), s.shipRef);
        }
        return map;
    }, [draftBuiltShips]);

    const selectableShips: SelectableShip[] = useMemo(() => {
        const list: SelectableShip[] = ships
            .filter(
                (s) =>
                    s.status_label !== 'under_construction' &&
                    s.status_label !== 'jumped_in_combat' &&
                    s.status_label !== 'forced_jump',
            )
            .map((s) => {
                const proj = isPostArrival ? projectedSectors.get(s.idx) : { x: s.x, y: s.y, z: s.z, moved: false };
                return {
                    value: `ship:${s.idx}`,
                    idx: s.idx,
                    name: s.name,
                    shipRef: s.ship_ref,
                    isStarbase: s.is_starbase,
                    x: proj ? proj.x : null,
                    y: proj ? proj.y : null,
                    z: proj ? proj.z : null,
                    moved: proj?.moved ?? false,
                    age: s.age,
                    tonnage: s.tonnage,
                    statusLabel: s.status_label,
                    items: s.items,
                    isDraftBuilt: false,
                };
            });

        for (const b of draftBuiltShips) {
            list.push({
                value: `newship:${b.name}`,
                idx: null,
                name: b.name,
                shipRef: b.shipRef,
                isStarbase: b.isStarbase,
                x: b.x,
                y: b.y,
                z: b.z,
                moved: false,
                age: 0,
                tonnage: 0,
                statusLabel: 'built_this_turn',
                items: {},
                isDraftBuilt: true,
            });
        }
        return list;
    }, [ships, projectedSectors, isPostArrival, draftBuiltShips]);

    const allDestroyableShips: SelectableShip[] = useMemo(() => {
        const existing: SelectableShip[] = ships.map((s) => {
            const proj = isPostArrival ? projectedSectors.get(s.idx) : { x: s.x, y: s.y, z: s.z, moved: false };
            return {
                value: `ship:${s.idx}`,
                idx: s.idx,
                name: s.name,
                shipRef: s.ship_ref,
                isStarbase: s.is_starbase,
                x: proj ? proj.x : null,
                y: proj ? proj.y : null,
                z: proj ? proj.z : null,
                moved: proj?.moved ?? false,
                age: s.age,
                tonnage: s.tonnage,
                statusLabel: s.status_label,
                items: s.items,
                isDraftBuilt: false,
            };
        });
        for (const b of draftBuiltShips) {
            existing.push({
                value: `newship:${b.name}`,
                idx: null,
                name: b.name,
                shipRef: b.shipRef,
                isStarbase: b.isStarbase,
                x: b.x,
                y: b.y,
                z: b.z,
                moved: false,
                age: 0,
                tonnage: 0,
                statusLabel: 'built_this_turn',
                items: {},
                isDraftBuilt: true,
            });
        }
        return existing;
    }, [ships, projectedSectors, isPostArrival, draftBuiltShips]);

    const selectableColonies: SelectableColony[] = useMemo(() => {
        const list: SelectableColony[] = colonies.map((c) => ({
            value: `col:${c.idx}`,
            idx: c.idx,
            name: c.name,
            x: c.x,
            y: c.y,
            z: c.z,
            pn: c.pn,
            isHomeworld: c.is_homeworld,
            isBesieged: c.is_besieged,
            miBase: c.mi_base,
            maBase: c.ma_base,
            items: c.items,
            isDraftNamed: false,
        }));
        for (const np of draftNamedPlanets) {
            list.push({
                value: `named:${np.name}`,
                idx: null,
                name: np.name,
                x: np.x,
                y: np.y,
                z: np.z,
                pn: np.pn,
                isHomeworld: false,
                isBesieged: false,
                miBase: 0,
                maBase: 0,
                items: {},
                isDraftNamed: true,
            });
        }
        return list;
    }, [colonies, draftNamedPlanets]);

    const issuesByOrderId = useMemo(() => {
        const map = new Map<number, OrderValidationIssue[]>();
        for (const iss of [...workbench.validation.errors, ...workbench.validation.warnings]) {
            if (iss.order_id) {
                const list = map.get(iss.order_id) ?? [];
                list.push(iss);
                map.set(iss.order_id, list);
            }
        }
        return map;
    }, [workbench.validation.errors, workbench.validation.warnings]);

    const phaseOrders = orders.filter((o) => o.phase === phase);
    const hasAutoOrder = isPostArrival && phaseOrders.some((o) => o.kind.toLowerCase() === 'auto');
    const sequenceOrders = isPostArrival ? phaseOrders.filter((o) => o.kind.toLowerCase() !== 'auto') : phaseOrders;

    const categories = CATEGORY_TABS.filter((c) => c.phases.includes(phase));
    const [category, setCategory] = useState<OrderCategory>(() =>
        selectableShips.length > 0 ? 'fleet' : known_species.length > 0 ? 'diplomacy' : 'cargo',
    );
    const verbsInCategory = VERB_CATALOG.filter((v) => v.category === category && v.phases.includes(phase));
    const [verb, setVerb] = useState<SequenceVerb>(() => {
        const initialCat = selectableShips.length > 0 ? 'fleet' : known_species.length > 0 ? 'diplomacy' : 'cargo';
        return VERB_CATALOG.find((v) => v.category === initialCat && v.phases.includes(phase))?.verb ?? 'orbit';
    });

    const [formError, setFormError] = useState<string | null>(null);

    // Fleet fields
    const [shipValue, setShipValue] = useState<string>(selectableShips[0]?.value ?? '');
    const [orbitTargetMode, setOrbitTargetMode] = useState<'colony' | 'pn'>('colony');
    const [orbitColonyVal, setOrbitColonyVal] = useState<string>(selectableColonies[0]?.value ?? '');
    const [orbitPN, setOrbitPN] = useState<string>('1');
    const [repairMode, setRepairMode] = useState<'ship' | 'sector'>('ship');
    const [repairAmount, setRepairAmount] = useState<string>('');
    const [repairX, setRepairX] = useState<string>(colonies[0] ? String(colonies[0].x) : '0');
    const [repairY, setRepairY] = useState<string>(colonies[0] ? String(colonies[0].y) : '0');
    const [repairZ, setRepairZ] = useState<string>(colonies[0] ? String(colonies[0].z) : '0');
    const [repairAge, setRepairAge] = useState<string>('0');

    // Base fields (Pre-Departure)
    const [baseSrcVal, setBaseSrcVal] = useState<string>(
        selectableColonies[0]?.value ?? selectableShips[0]?.value ?? '',
    );
    const [baseTargetMode, setBaseTargetMode] = useState<'new' | 'existing'>('new');
    const [baseNewName, setBaseNewName] = useState<string>('');
    const [baseExistingIdx, setBaseExistingIdx] = useState<string>(
        ships.find((s) => s.is_starbase) ? String(ships.find((s) => s.is_starbase)!.idx) : '',
    );
    const [baseQty, setBaseQty] = useState<string>('');

    // Transfer fields
    const [transferSrcVal, setTransferSrcVal] = useState<string>(
        selectableColonies[0]?.value ?? selectableShips[0]?.value ?? '',
    );
    const [transferDstVal, setTransferDstVal] = useState<string>(
        selectableShips[0]?.value ?? selectableColonies[1]?.value ?? '',
    );
    const [transferItem, setTransferItem] = useState<string>('CU');
    const [transferQty, setTransferQty] = useState<string>('0');

    // Install / Disband / Terraform fields
    const [colonyVal, setColonyVal] = useState<string>(
        selectableColonies.find((c) => !c.isHomeworld)?.value ?? selectableColonies[0]?.value ?? '',
    );
    const [installMode, setInstallMode] = useState<'all' | 'specific'>('all');
    const [installItem, setInstallItem] = useState<'IU' | 'AU'>('IU');
    const [installQty, setInstallQty] = useState<string>('0');
    const [terraformQty, setTerraformQty] = useState<string>('');

    // Name Planet fields
    const [nameX, setNameX] = useState<string>(visited_systems[0] ? String(visited_systems[0].x) : '0');
    const [nameY, setNameY] = useState<string>(visited_systems[0] ? String(visited_systems[0].y) : '0');
    const [nameZ, setNameZ] = useState<string>(visited_systems[0] ? String(visited_systems[0].z) : '0');
    const [namePN, setNamePN] = useState<string>('1');
    const [newPlanetName, setNewPlanetName] = useState<string>('');

    // Diplomacy & Message fields
    const [targetSpeciesVal, setTargetSpeciesVal] = useState<string>(
        known_species[0] ? String(known_species[0].species_id) : '',
    );
    const [sendAmount, setSendAmount] = useState<string>('100');
    const [messageText, setMessageText] = useState<string>('');

    // Tech (Teach) fields
    const firstTeachableTech =
        TECH_LIST.find((t) => species.techs[t.code.toLowerCase() as keyof typeof species.techs] > 0)?.code ?? 'MI';
    const [teachTech, setTeachTech] = useState<string>(firstTeachableTech);
    const [teachLevel, setTeachLevel] = useState<string>('');

    const activeVerbMeta = VERB_CATALOG.find((v) => v.verb === verb);
    const zzzLine = verb === 'message' ? findZzzViolationLine(messageText) : null;

    function handleSelectCategory(nextCat: OrderCategory) {
        setCategory(nextCat);
        const firstVerb = VERB_CATALOG.find((v) => v.category === nextCat && v.phases.includes(phase));
        if (firstVerb) {
            setVerb(firstVerb.verb);
        }
        setFormError(null);
    }

    function parseShipSelection(val: string, pool: SelectableShip[] = selectableShips): SelectableShip | undefined {
        return pool.find((s) => s.value === val);
    }

    function parseColonySelection(val: string): SelectableColony | undefined {
        return selectableColonies.find((c) => c.value === val);
    }

    function describeShipOption(s: SelectableShip): string {
        const loc =
            s.x !== null && s.y !== null && s.z !== null
                ? `${s.moved ? '→ ' : ''}(${s.x}, ${s.y}, ${s.z})`
                : '(wormhole)';
        const suffix = s.isDraftBuilt ? ' · new' : '';
        return `${s.shipRef} — ${loc}${suffix}`;
    }

    function describeColonyOption(c: SelectableColony): string {
        const suffix = c.isDraftNamed ? ' · named this turn' : '';
        return `PL ${c.name} (${c.x}, ${c.y}, ${c.z} #${c.pn})${suffix}`;
    }

    function getSourceItems(val: string): Record<string, number> {
        if (val.startsWith('ship:') || val.startsWith('newship:')) {
            return parseShipSelection(val)?.items ?? {};
        }
        return parseColonySelection(val)?.items ?? {};
    }

    function getTransferPointSector(val: string): { x: number; y: number; z: number } | null {
        if (val.startsWith('ship:') || val.startsWith('newship:')) {
            const sh = parseShipSelection(val);
            if (sh && sh.x !== null && sh.y !== null && sh.z !== null) {
                return { x: sh.x, y: sh.y, z: sh.z };
            }
            return null;
        }
        const col = parseColonySelection(val);
        return col ? { x: col.x, y: col.y, z: col.z } : null;
    }

    function applyTransferPoint(val: string, prefix: 'src' | 'dst'): Partial<OrderEntry> | null {
        if (val.startsWith('ship:') || val.startsWith('newship:')) {
            const sh = parseShipSelection(val);
            if (!sh) {
                return null;
            }
            return prefix === 'src'
                ? { src_ship_idx: sh.idx, src_ship_name: sh.name }
                : { dst_ship_idx: sh.idx, dst_ship_name: sh.name };
        }
        const col = parseColonySelection(val);
        if (!col) {
            return null;
        }
        return prefix === 'src'
            ? { src_nampla_idx: col.idx, src_nampla_name: col.name }
            : { dst_nampla_idx: col.idx, dst_nampla_name: col.name };
    }

    // Unique sectors where player has ships or visited systems for quick-fill
    const knownSectors = useMemo(() => {
        const map = new Map<string, { x: number; y: number; z: number; label: string }>();
        for (const c of selectableColonies) {
            const key = `${c.x},${c.y},${c.z}`;
            if (!map.has(key)) {
                map.set(key, { x: c.x, y: c.y, z: c.z, label: `(${c.x}, ${c.y}, ${c.z}) — PL ${c.name}` });
            }
        }
        for (const s of selectableShips) {
            if (s.x === null || s.y === null || s.z === null) {
                continue;
            }
            const key = `${s.x},${s.y},${s.z}`;
            if (!map.has(key)) {
                map.set(key, { x: s.x, y: s.y, z: s.z, label: `(${s.x}, ${s.y}, ${s.z}) — ${s.shipRef}` });
            }
        }
        for (const vs of visited_systems) {
            const key = `${vs.x},${vs.y},${vs.z}`;
            if (!map.has(key)) {
                map.set(key, { x: vs.x, y: vs.y, z: vs.z, label: `(${vs.x}, ${vs.y}, ${vs.z}) — ${vs.star_code}` });
            }
        }
        return Array.from(map.values());
    }, [selectableColonies, selectableShips, visited_systems]);

    const starbases = selectableShips.filter((s) => s.isStarbase);
    const nonStarbaseShips = selectableShips.filter((s) => !s.isStarbase);

    const activeShipPool =
        verb === 'land' || verb === 'deep'
            ? nonStarbaseShips
            : verb === 'telescope'
              ? starbases
              : verb === 'destroy'
                ? allDestroyableShips
                : selectableShips;
    const effectiveShipVal = activeShipPool.some((s) => s.value === shipValue)
        ? shipValue
        : (activeShipPool[0]?.value ?? '');

    const allowAllSpecies = verb === 'enemy' || verb === 'neutral';
    const effectiveSpeciesVal =
        allowAllSpecies && (targetSpeciesVal === 'all' || targetSpeciesVal === '')
            ? 'all'
            : known_species.some((sp) => String(sp.species_id) === targetSpeciesVal)
              ? targetSpeciesVal
              : allowAllSpecies
                ? 'all'
                : known_species[0]
                  ? String(known_species[0].species_id)
                  : '';

    const effectiveColonyVal = selectableColonies.some((c) => c.value === colonyVal)
        ? colonyVal
        : (selectableColonies.find((c) => !c.isHomeworld)?.value ?? selectableColonies[0]?.value ?? '');

    const effectiveOrbitColonyVal = selectableColonies.some((c) => c.value === orbitColonyVal)
        ? orbitColonyVal
        : (selectableColonies[0]?.value ?? '');

    function handleAdd() {
        setFormError(null);

        if (verb === 'orbit' || verb === 'land') {
            const pool = verb === 'land' ? nonStarbaseShips : selectableShips;
            const sh = parseShipSelection(effectiveShipVal, pool);
            if (!sh) {
                setFormError(verb === 'land' ? 'No eligible non-starbase ship available.' : 'Select a ship.');
                return;
            }
            if (orbitTargetMode === 'colony') {
                const col = parseColonySelection(effectiveOrbitColonyVal);
                if (!col) {
                    setFormError('Select a target colony or switch to Orbit # mode.');
                    return;
                }
                if (
                    sh.x !== null &&
                    sh.y !== null &&
                    sh.z !== null &&
                    (sh.x !== col.x || sh.y !== col.y || sh.z !== col.z)
                ) {
                    setFormError(`${sh.shipRef} and PL ${col.name} are not in the same sector.`);
                    return;
                }
                onAddOrder({
                    phase,
                    kind: verb,
                    ship_idx: sh.idx,
                    ship_name: sh.name,
                    dest_nampla_idx: col.idx,
                    dest_nampla_name: col.name,
                });
                return;
            }
            const pn = Number.parseInt(orbitPN, 10);
            if (Number.isNaN(pn) || pn < 1 || pn > 9) {
                setFormError('Planet orbit number must be between 1 and 9.');
                return;
            }
            onAddOrder({
                phase,
                kind: verb,
                ship_idx: sh.idx,
                ship_name: sh.name,
                dest_pn: pn,
            });
            return;
        }

        if (verb === 'deep') {
            const sh = parseShipSelection(effectiveShipVal, nonStarbaseShips);
            if (!sh) {
                setFormError('No eligible non-starbase ship available.');
                return;
            }
            onAddOrder({ phase, kind: 'deep', ship_idx: sh.idx, ship_name: sh.name });
            return;
        }

        if (verb === 'scan' || verb === 'unload') {
            const sh = parseShipSelection(effectiveShipVal);
            if (!sh) {
                setFormError('Select a ship.');
                return;
            }
            onAddOrder({ phase, kind: verb, ship_idx: sh.idx, ship_name: sh.name });
            return;
        }

        if (verb === 'telescope') {
            const sb = parseShipSelection(effectiveShipVal, starbases);
            if (!sb) {
                setFormError('No starbase available for Telescope.');
                return;
            }
            const duplicate = sequenceOrders.some(
                (o) =>
                    o.kind.toLowerCase() === 'telescope' &&
                    ((sb.idx !== null && o.ship_idx === sb.idx) ||
                        (sb.idx === null && o.ship_name?.toUpperCase() === sb.name.toUpperCase())),
            );
            if (duplicate) {
                setFormError(`${sb.shipRef} already has a Telescope order this turn.`);
                return;
            }
            onAddOrder({ phase, kind: 'telescope', ship_idx: sb.idx, ship_name: sb.name });
            return;
        }

        if (verb === 'destroy') {
            const sh = parseShipSelection(effectiveShipVal, allDestroyableShips);
            if (!sh) {
                setFormError('Select a ship or starbase to destroy.');
                return;
            }
            onAddOrder({ phase, kind: 'destroy', ship_idx: sh.idx, ship_name: sh.name });
            return;
        }

        if (verb === 'repair') {
            if (repairMode === 'ship') {
                const sh = parseShipSelection(effectiveShipVal);
                if (!sh) {
                    setFormError('Select a ship to repair.');
                    return;
                }
                let amt: number | null = null;
                if (repairAmount.trim() !== '') {
                    const parsed = Number.parseInt(repairAmount, 10);
                    if (Number.isNaN(parsed) || parsed < 0) {
                        setFormError('DR count must be 0 (all carried) or positive.');
                        return;
                    }
                    amt = parsed;
                }
                onAddOrder({ phase, kind: 'repair', ship_idx: sh.idx, ship_name: sh.name, amount: amt });
                return;
            }
            const x = Number.parseInt(repairX, 10);
            const y = Number.parseInt(repairY, 10);
            const z = Number.parseInt(repairZ, 10);
            if (Number.isNaN(x) || Number.isNaN(y) || Number.isNaN(z) || x < 0 || y < 0 || z < 0) {
                setFormError('Enter non-negative sector coordinates (X, Y, Z).');
                return;
            }
            let age: number | null = null;
            if (repairAge.trim() !== '') {
                const parsed = Number.parseInt(repairAge, 10);
                if (Number.isNaN(parsed) || parsed < 0 || parsed > 99) {
                    setFormError('Target repair age must be between 0 and 99.');
                    return;
                }
                age = parsed;
            }
            onAddOrder({ phase, kind: 'repair', x, y, z, amount: age });
            return;
        }

        if (verb === 'base') {
            const srcFields = applyTransferPoint(baseSrcVal, 'src');
            if (!srcFields) {
                setFormError('Select a source ship or colony carrying starbase units (SU).');
                return;
            }
            let qty: number | null = null;
            if (baseQty.trim() !== '') {
                const parsed = Number.parseInt(baseQty, 10);
                if (Number.isNaN(parsed) || parsed < 0) {
                    setFormError('SU count must be 0 (all available) or positive.');
                    return;
                }
                qty = parsed;
            }
            const maxTonnage = Math.floor(species.techs.ma / 2);
            if (baseTargetMode === 'existing') {
                const targetBase = ships.find((s) => s.is_starbase && String(s.idx) === baseExistingIdx);
                if (!targetBase) {
                    setFormError('Select an existing starbase to enlarge.');
                    return;
                }
                const srcSec = getTransferPointSector(baseSrcVal);
                if (srcSec && (srcSec.x !== targetBase.x || srcSec.y !== targetBase.y || srcSec.z !== targetBase.z)) {
                    setFormError(`${targetBase.ship_ref} is not in the source's sector.`);
                    return;
                }
                if (qty && targetBase.tonnage + qty > maxTonnage) {
                    setFormError(`Adding ${qty} SU exceeds your MA/2 tonnage limit (${maxTonnage}).`);
                    return;
                }
                onAddOrder({
                    phase,
                    kind: 'base',
                    ...srcFields,
                    target_ship_idx: targetBase.idx,
                    ship_name: targetBase.name,
                    quantity: qty,
                });
                return;
            }
            const nameErr = validateEntityName(baseNewName, 'Starbase name');
            if (nameErr) {
                setFormError(nameErr);
                return;
            }
            if (qty && qty > maxTonnage) {
                setFormError(`Starbase tonnage ${qty} exceeds your MA/2 limit (${maxTonnage}).`);
                return;
            }
            onAddOrder({
                phase,
                kind: 'base',
                ...srcFields,
                target_ship_idx: null,
                ship_name: baseNewName.trim(),
                quantity: qty,
            });
            setBaseNewName('');
            return;
        }

        if (verb === 'transfer') {
            const srcFields = applyTransferPoint(transferSrcVal, 'src');
            const dstFields = applyTransferPoint(transferDstVal, 'dst');
            if (!srcFields) {
                setFormError('Select a transfer source.');
                return;
            }
            if (!dstFields) {
                setFormError('Select a transfer destination.');
                return;
            }
            if (transferSrcVal === transferDstVal) {
                setFormError('Source and destination must be different.');
                return;
            }
            const srcSec = getTransferPointSector(transferSrcVal);
            const dstSec = getTransferPointSector(transferDstVal);
            if (srcSec && dstSec && (srcSec.x !== dstSec.x || srcSec.y !== dstSec.y || srcSec.z !== dstSec.z)) {
                setFormError('Source and destination are not in the same sector.');
                return;
            }
            const qty = Number.parseInt(transferQty, 10);
            if (Number.isNaN(qty) || qty < 0) {
                setFormError('Transfer quantity must be 0 (all available) or positive.');
                return;
            }
            onAddOrder({
                phase,
                kind: 'transfer',
                item: transferItem,
                quantity: qty,
                ...srcFields,
                ...dstFields,
            });
            return;
        }

        if (verb === 'install') {
            const col = parseColonySelection(effectiveColonyVal);
            if (!col) {
                setFormError('Select a planet to install units on.');
                return;
            }
            if (col.isHomeworld && species.hp_original_base <= col.miBase + col.maBase) {
                setFormError('Installation is not allowed on a healthy homeworld.');
                return;
            }
            if (installMode === 'all') {
                onAddOrder({
                    phase,
                    kind: 'install',
                    dst_nampla_idx: col.idx,
                    dst_nampla_name: col.name,
                    item: null,
                    quantity: null,
                });
                return;
            }
            const qty = Number.parseInt(installQty, 10);
            if (Number.isNaN(qty) || qty < 0) {
                setFormError('Install quantity must be 0 (all) or positive.');
                return;
            }
            onAddOrder({
                phase,
                kind: 'install',
                dst_nampla_idx: col.idx,
                dst_nampla_name: col.name,
                item: installItem,
                quantity: qty,
            });
            return;
        }

        if (verb === 'name') {
            const x = Number.parseInt(nameX, 10);
            const y = Number.parseInt(nameY, 10);
            const z = Number.parseInt(nameZ, 10);
            const pn = Number.parseInt(namePN, 10);
            if (Number.isNaN(x) || Number.isNaN(y) || Number.isNaN(z) || x < 0 || y < 0 || z < 0) {
                setFormError('Enter non-negative sector coordinates (X, Y, Z).');
                return;
            }
            if (Number.isNaN(pn) || pn < 1 || pn > 9) {
                setFormError('Planet orbit number must be between 1 and 9.');
                return;
            }
            const nameErr = validateEntityName(newPlanetName, 'Planet name');
            if (nameErr) {
                setFormError(nameErr);
                return;
            }
            const trimmed = newPlanetName.trim();
            if (selectableColonies.some((c) => c.name.toLowerCase() === trimmed.toLowerCase())) {
                setFormError(`Planet name "${trimmed}" is already in use.`);
                return;
            }
            if (selectableColonies.some((c) => c.x === x && c.y === y && c.z === z && c.pn === pn)) {
                setFormError(`Planet #${pn} at (${x}, ${y}, ${z}) is already named.`);
                return;
            }
            onAddOrder({
                phase,
                kind: 'name',
                x,
                y,
                z,
                pn,
                planet_name: trimmed,
            });
            setNewPlanetName('');
            return;
        }

        if (verb === 'disband') {
            const col = parseColonySelection(effectiveColonyVal);
            if (!col) {
                setFormError('Select a colony to disband.');
                return;
            }
            if (col.isHomeworld) {
                setFormError('You cannot disband your homeworld.');
                return;
            }
            if (col.isBesieged) {
                setFormError('You cannot disband a besieged colony.');
                return;
            }
            onAddOrder({
                phase,
                kind: 'disband',
                nampla_idx: col.idx,
                nampla_name: col.name,
            });
            return;
        }

        if (verb === 'terraform') {
            const col = parseColonySelection(effectiveColonyVal);
            if (!col) {
                setFormError('Select a colony to terraform.');
                return;
            }
            if (col.isHomeworld) {
                setFormError('You may not terraform your homeworld.');
                return;
            }
            let amt: number | null = null;
            if (terraformQty.trim() !== '') {
                const parsed = Number.parseInt(terraformQty, 10);
                if (Number.isNaN(parsed) || parsed < 0) {
                    setFormError('TP count must be 0 (all needed) or at least 3.');
                    return;
                }
                if (parsed > 0 && parsed < 3) {
                    setFormError('At least 3 Terraforming Plants (TP) are needed to terraform.');
                    return;
                }
                amt = parsed;
            }
            onAddOrder({
                phase,
                kind: 'terraform',
                nampla_idx: col.idx,
                nampla_name: col.name,
                amount: amt,
            });
            return;
        }

        if (verb === 'ally') {
            const spId = Number.parseInt(effectiveSpeciesVal, 10);
            if (Number.isNaN(spId)) {
                setFormError('Select a met species to declare as an ally.');
                return;
            }
            onAddOrder({ phase, kind: 'ally', target_species_id: spId });
            return;
        }

        if (verb === 'enemy' || verb === 'neutral') {
            if (effectiveSpeciesVal === 'all' || effectiveSpeciesVal === '') {
                onAddOrder({ phase, kind: verb, target_species_id: null });
                return;
            }
            const spId = Number.parseInt(effectiveSpeciesVal, 10);
            if (Number.isNaN(spId)) {
                setFormError('Select a target species or All species.');
                return;
            }
            onAddOrder({ phase, kind: verb, target_species_id: spId });
            return;
        }

        if (verb === 'send') {
            const spId = Number.parseInt(effectiveSpeciesVal, 10);
            if (Number.isNaN(spId)) {
                setFormError('Select a met species to send EUs to.');
                return;
            }
            const amt = Number.parseInt(sendAmount, 10);
            if (Number.isNaN(amt) || amt <= 0) {
                setFormError('Enter an EU amount greater than 0.');
                return;
            }
            onAddOrder({ phase, kind: 'send', target_species_id: spId, amount: amt });
            return;
        }

        if (verb === 'message') {
            const spId = Number.parseInt(effectiveSpeciesVal, 10);
            if (Number.isNaN(spId)) {
                setFormError('Select a met species to message.');
                return;
            }
            if (messageText.trim() === '') {
                setFormError('Write a message before adding this order.');
                return;
            }
            const badLine = findZzzViolationLine(messageText);
            if (badLine !== null) {
                setFormError(
                    `Line ${badLine} starts with "ZZZ", which terminates messages in the engine format. Remove or reword that line.`,
                );
                return;
            }
            onAddOrder({
                phase,
                kind: 'message',
                target_species_id: spId,
                message_text: messageText,
            });
            setMessageText('');
            return;
        }

        if (verb === 'teach') {
            const spId = Number.parseInt(effectiveSpeciesVal, 10);
            if (Number.isNaN(spId)) {
                setFormError('Select a met species to teach.');
                return;
            }
            const ownLevel = species.techs[teachTech.toLowerCase() as keyof typeof species.techs] ?? 0;
            if (ownLevel <= 0) {
                setFormError(`You cannot teach ${teachTech} while your level is 0.`);
                return;
            }
            let capLevel: number | null = null;
            if (teachLevel.trim() !== '') {
                const parsed = Number.parseInt(teachLevel, 10);
                if (Number.isNaN(parsed) || parsed < 1) {
                    setFormError('Teach cap level must be at least 1, or leave blank for your full level.');
                    return;
                }
                capLevel = parsed;
            }
            onAddOrder({
                phase,
                kind: 'teach',
                tech: teachTech,
                amount: capLevel,
                target_species_id: spId,
            });
            return;
        }
    }

    // Derived helper info for active form
    const transferSourceItems = getSourceItems(transferSrcVal);
    const transferSourceSector = getTransferPointSector(transferSrcVal);
    const selectedTelescopeBase = parseShipSelection(effectiveShipVal, starbases);
    const telescopeMaxRange = selectedTelescopeBase
        ? Math.min(Math.floor((selectedTelescopeBase.items.GT ?? 0) / 2), Math.floor(species.techs.gv / 10))
        : 0;
    const messageLineCount = messageText === '' ? 0 : messageText.replace(/\r\n/g, '\n').split('\n').length;

    return (
        <div className="space-y-5">
            {isPostArrival && (
                <section className="rounded-xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-zinc-900">
                    <SwitchField>
                        <Label className="flex items-center gap-2">
                            <span>Generate auto-order hints for next turn</span>
                            {species.auto_orders && <Badge color="sky">Active last turn</Badge>}
                        </Label>
                        <Description>
                            Emits an <code className="font-mono text-xs">Auto</code> order in Post-Arrival so the engine
                            prepares auto-order suggestions for Turn {workbench.turn.turn_no + 1}.
                        </Description>
                        <Switch
                            color="emerald"
                            checked={hasAutoOrder}
                            disabled={!editable}
                            onChange={(checked) => onToggleAuto?.(checked)}
                        />
                    </SwitchField>
                </section>
            )}

            <section className="rounded-xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-zinc-900">
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <div>
                        <Subheading>
                            {isPostArrival ? 'Post-Arrival Order Sequence' : 'Pre-Departure Order Sequence'}
                        </Subheading>
                        <Text className="mt-0.5 text-xs">
                            {isPostArrival
                                ? 'Executes top to bottom after Jumps and Production complete. Reorder rows when sequence matters (e.g. Name before Land, Transfer before Terraform).'
                                : 'Executes top to bottom before ships jump. Reorder rows when sequence matters (e.g. Transfer before Unload, Name before Land).'}
                        </Text>
                    </div>
                    <Badge color="zinc">
                        {sequenceOrders.length} {sequenceOrders.length === 1 ? 'order' : 'orders'}
                    </Badge>
                </div>

                {sequenceOrders.length === 0 ? (
                    <div className="mt-4 rounded-lg border border-dashed border-zinc-200 px-4 py-6 text-center text-sm text-zinc-500 dark:border-zinc-800 dark:text-zinc-400">
                        No {isPostArrival ? 'post-arrival' : 'pre-departure'} orders queued yet.
                        {hasAutoOrder && ' Auto-order hints are enabled above.'}
                    </div>
                ) : (
                    <ol className="mt-4 divide-y divide-zinc-200 rounded-lg border border-zinc-200 dark:divide-zinc-800 dark:border-zinc-800">
                        {sequenceOrders.map((ord, idx) => {
                            const rowIssues = ord.id ? (issuesByOrderId.get(ord.id) ?? []) : [];
                            const hasError = rowIssues.some((i) => i.severity === 'error');
                            const badge = categoryBadgeForKind(ord.kind);
                            const isMessage = ord.kind.toLowerCase() === 'message';
                            return (
                                <li
                                    key={ord.client_id ?? ord.id ?? idx}
                                    className={`px-3.5 py-3 ${hasError ? 'bg-red-50/50 dark:bg-red-950/20' : ''}`}
                                >
                                    <div className="flex flex-wrap items-start justify-between gap-2">
                                        <div className="min-w-0 flex-1 space-y-1.5">
                                            <div className="flex flex-wrap items-center gap-2">
                                                <span className="font-mono text-xs text-zinc-400">{idx + 1}.</span>
                                                <Badge color={badge.color}>{badge.label}</Badge>
                                                <span className="font-mono text-xs text-zinc-900 dark:text-zinc-100">
                                                    {formatOrderLine(ord, workbench, builtShipRefs)}
                                                </span>
                                            </div>
                                            {isMessage && ord.message_text && (
                                                <div className="ml-6 rounded-lg border border-zinc-200 bg-zinc-50 px-3 py-2 font-mono text-xs whitespace-pre-wrap text-zinc-700 dark:border-zinc-800 dark:bg-zinc-950 dark:text-zinc-300">
                                                    {ord.message_text}
                                                </div>
                                            )}
                                        </div>

                                        {editable && ord.client_id && (
                                            <div className="flex items-center gap-1">
                                                <button
                                                    type="button"
                                                    disabled={idx === 0}
                                                    onClick={() => onMoveOrder(ord.client_id!, 'up')}
                                                    className="rounded p-1 text-zinc-500 hover:bg-zinc-100 hover:text-zinc-900 disabled:opacity-30 dark:hover:bg-zinc-800 dark:hover:text-white"
                                                    aria-label="Move order up"
                                                    title="Move up"
                                                >
                                                    <ArrowUpIcon className="size-4" />
                                                </button>
                                                <button
                                                    type="button"
                                                    disabled={idx === sequenceOrders.length - 1}
                                                    onClick={() => onMoveOrder(ord.client_id!, 'down')}
                                                    className="rounded p-1 text-zinc-500 hover:bg-zinc-100 hover:text-zinc-900 disabled:opacity-30 dark:hover:bg-zinc-800 dark:hover:text-white"
                                                    aria-label="Move order down"
                                                    title="Move down"
                                                >
                                                    <ArrowDownIcon className="size-4" />
                                                </button>
                                                <button
                                                    type="button"
                                                    onClick={() => onRemoveOrder(ord.client_id!)}
                                                    className="rounded p-1 text-zinc-500 hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-950/40 dark:hover:text-red-400"
                                                    aria-label="Remove order"
                                                    title="Remove"
                                                >
                                                    <TrashIcon className="size-4" />
                                                </button>
                                            </div>
                                        )}
                                    </div>

                                    {rowIssues.length > 0 && (
                                        <div className="mt-2 space-y-1 pl-6">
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
            </section>

            {editable && (
                <section className="rounded-xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-zinc-900">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                        <Subheading>Add {isPostArrival ? 'Post-Arrival' : 'Pre-Departure'} Order</Subheading>
                        <div
                            className="inline-flex flex-wrap rounded-lg border border-zinc-200 bg-zinc-50 p-1 dark:border-zinc-800 dark:bg-zinc-950"
                            role="tablist"
                            aria-label="Order categories"
                        >
                            {categories.map((cat) => (
                                <button
                                    key={cat.key}
                                    type="button"
                                    role="tab"
                                    aria-selected={category === cat.key}
                                    onClick={() => handleSelectCategory(cat.key)}
                                    className={`rounded-md px-2.5 py-1 text-xs font-medium transition ${
                                        category === cat.key
                                            ? 'bg-white text-zinc-900 shadow-xs dark:bg-zinc-800 dark:text-white'
                                            : 'text-zinc-600 hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-white'
                                    }`}
                                >
                                    {cat.label}
                                </button>
                            ))}
                        </div>
                    </div>

                    <div className="mt-4 flex flex-wrap gap-1.5">
                        {verbsInCategory.map((item) => (
                            <button
                                key={item.verb}
                                type="button"
                                onClick={() => {
                                    setVerb(item.verb);
                                    setFormError(null);
                                }}
                                className={`rounded-lg border px-3 py-1.5 text-xs font-medium transition ${
                                    verb === item.verb
                                        ? 'border-zinc-900 bg-zinc-900 text-white dark:border-white dark:bg-white dark:text-zinc-900'
                                        : 'border-zinc-200 bg-white text-zinc-700 hover:bg-zinc-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-300 dark:hover:bg-zinc-800'
                                }`}
                            >
                                {item.label}
                            </button>
                        ))}
                    </div>

                    {activeVerbMeta && <Text className="mt-2.5 text-xs">{activeVerbMeta.description}</Text>}

                    <Divider className="my-4" soft />

                    <div className="space-y-4">
                        {/* ORBIT & LAND */}
                        {(verb === 'orbit' || verb === 'land') && (
                            <div className="grid gap-4 sm:grid-cols-2">
                                <Field>
                                    <Label>Ship</Label>
                                    <Select value={effectiveShipVal} onChange={(e) => setShipValue(e.target.value)}>
                                        {(verb === 'land' ? nonStarbaseShips : selectableShips).length === 0 ? (
                                            <option value="">No eligible ships</option>
                                        ) : (
                                            (verb === 'land' ? nonStarbaseShips : selectableShips).map((s) => (
                                                <option key={s.value} value={s.value}>
                                                    {describeShipOption(s)}
                                                </option>
                                            ))
                                        )}
                                    </Select>
                                </Field>

                                <Field>
                                    <Label>Target Type</Label>
                                    <Select
                                        value={orbitTargetMode}
                                        onChange={(e) => setOrbitTargetMode(e.target.value as 'colony' | 'pn')}
                                    >
                                        <option value="colony">Named Colony</option>
                                        <option value="pn">Planet Orbit # (1–9)</option>
                                    </Select>
                                </Field>

                                {orbitTargetMode === 'colony' ? (
                                    <Field className="sm:col-span-2">
                                        <Label>Destination Planet</Label>
                                        <Select
                                            value={effectiveOrbitColonyVal}
                                            onChange={(e) => setOrbitColonyVal(e.target.value)}
                                        >
                                            {selectableColonies.length === 0 ? (
                                                <option value="">No named colonies</option>
                                            ) : (
                                                selectableColonies.map((c) => (
                                                    <option key={c.value} value={c.value}>
                                                        {describeColonyOption(c)}
                                                    </option>
                                                ))
                                            )}
                                        </Select>
                                    </Field>
                                ) : (
                                    <Field>
                                        <Label>Planet Orbit Number (1–9)</Label>
                                        <Input
                                            type="number"
                                            min={1}
                                            max={9}
                                            value={orbitPN}
                                            onChange={(e) => setOrbitPN(e.target.value)}
                                        />
                                    </Field>
                                )}
                            </div>
                        )}

                        {/* DEEP, SCAN, UNLOAD, DESTROY */}
                        {(verb === 'deep' || verb === 'scan' || verb === 'unload' || verb === 'destroy') && (
                            <div className="space-y-3">
                                <Field>
                                    <Label>{verb === 'destroy' ? 'Ship or Starbase' : 'Ship'}</Label>
                                    <Select value={effectiveShipVal} onChange={(e) => setShipValue(e.target.value)}>
                                        {(verb === 'deep'
                                            ? nonStarbaseShips
                                            : verb === 'destroy'
                                              ? allDestroyableShips
                                              : selectableShips
                                        ).length === 0 ? (
                                            <option value="">No eligible ships</option>
                                        ) : (
                                            (verb === 'deep'
                                                ? nonStarbaseShips
                                                : verb === 'destroy'
                                                  ? allDestroyableShips
                                                  : selectableShips
                                            ).map((s) => (
                                                <option key={s.value} value={s.value}>
                                                    {describeShipOption(s)}
                                                    {verb === 'unload'
                                                        ? ` · CU:${s.items.CU ?? 0} IU:${s.items.IU ?? 0} AU:${s.items.AU ?? 0}`
                                                        : ''}
                                                </option>
                                            ))
                                        )}
                                    </Select>
                                </Field>
                                {verb === 'destroy' && (
                                    <p className="flex items-center gap-1.5 text-xs text-amber-700 dark:text-amber-300">
                                        <ExclamationTriangleIcon className="size-4 shrink-0" />
                                        <span>Destroying a ship or starbase is permanent and yields no salvage.</span>
                                    </p>
                                )}
                            </div>
                        )}

                        {/* TELESCOPE (Post-Arrival) */}
                        {verb === 'telescope' && (
                            <div className="space-y-3">
                                <Field>
                                    <Label>Starbase</Label>
                                    <Select value={effectiveShipVal} onChange={(e) => setShipValue(e.target.value)}>
                                        {starbases.length === 0 ? (
                                            <option value="">No starbases available</option>
                                        ) : (
                                            starbases.map((s) => (
                                                <option key={s.value} value={s.value}>
                                                    {describeShipOption(s)} · {s.items.GT ?? 0} GT
                                                </option>
                                            ))
                                        )}
                                    </Select>
                                </Field>
                                {selectedTelescopeBase && (
                                    <p className="text-xs text-zinc-600 dark:text-zinc-400">
                                        Estimated max range:{' '}
                                        <strong className="text-zinc-900 dark:text-white">
                                            {telescopeMaxRange} {telescopeMaxRange === 1 ? 'parsec' : 'parsecs'}
                                        </strong>{' '}
                                        (min of GT/2 = {Math.floor((selectedTelescopeBase.items.GT ?? 0) / 2)} and GV/10
                                        = {Math.floor(species.techs.gv / 10)}). One Telescope order per starbase per
                                        turn.
                                    </p>
                                )}
                            </div>
                        )}

                        {/* REPAIR */}
                        {verb === 'repair' && (
                            <div className="space-y-4">
                                <div className="inline-flex rounded-lg border border-zinc-200 bg-zinc-50 p-0.5 text-xs dark:border-zinc-800 dark:bg-zinc-950">
                                    <button
                                        type="button"
                                        onClick={() => setRepairMode('ship')}
                                        className={`rounded-md px-3 py-1 font-medium transition ${
                                            repairMode === 'ship'
                                                ? 'bg-white text-zinc-900 shadow-xs dark:bg-zinc-800 dark:text-white'
                                                : 'text-zinc-600 dark:text-zinc-400'
                                        }`}
                                    >
                                        Single Ship
                                    </button>
                                    <button
                                        type="button"
                                        onClick={() => setRepairMode('sector')}
                                        className={`rounded-md px-3 py-1 font-medium transition ${
                                            repairMode === 'sector'
                                                ? 'bg-white text-zinc-900 shadow-xs dark:bg-zinc-800 dark:text-white'
                                                : 'text-zinc-600 dark:text-zinc-400'
                                        }`}
                                    >
                                        Sector DR Pool
                                    </button>
                                </div>

                                {repairMode === 'ship' ? (
                                    <div className="grid gap-4 sm:grid-cols-2">
                                        <Field>
                                            <Label>Ship or Starbase</Label>
                                            <Select
                                                value={effectiveShipVal}
                                                onChange={(e) => setShipValue(e.target.value)}
                                            >
                                                {selectableShips.length === 0 ? (
                                                    <option value="">No eligible ships</option>
                                                ) : (
                                                    selectableShips.map((s) => (
                                                        <option key={s.value} value={s.value}>
                                                            {s.shipRef} · Age {s.age} · {s.items.DR ?? 0} DR
                                                        </option>
                                                    ))
                                                )}
                                            </Select>
                                        </Field>
                                        <Field>
                                            <Label>DR Units (blank = full repair, 0 = all carried)</Label>
                                            <Input
                                                type="number"
                                                min={0}
                                                placeholder="Full repair"
                                                value={repairAmount}
                                                onChange={(e) => setRepairAmount(e.target.value)}
                                            />
                                        </Field>
                                    </div>
                                ) : (
                                    <div className="space-y-3">
                                        {knownSectors.length > 0 && (
                                            <Field>
                                                <Label>Quick-fill Sector</Label>
                                                <Select
                                                    value=""
                                                    onChange={(e) => {
                                                        if (!e.target.value) {
                                                            return;
                                                        }
                                                        const [sx, sy, sz] = e.target.value.split(',');
                                                        setRepairX(sx);
                                                        setRepairY(sy);
                                                        setRepairZ(sz);
                                                    }}
                                                >
                                                    <option value="">Choose a known sector…</option>
                                                    {knownSectors.map((sec) => (
                                                        <option
                                                            key={`${sec.x},${sec.y},${sec.z}`}
                                                            value={`${sec.x},${sec.y},${sec.z}`}
                                                        >
                                                            {sec.label}
                                                        </option>
                                                    ))}
                                                </Select>
                                            </Field>
                                        )}
                                        <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
                                            <Field>
                                                <Label>X</Label>
                                                <Input
                                                    type="number"
                                                    min={0}
                                                    value={repairX}
                                                    onChange={(e) => setRepairX(e.target.value)}
                                                />
                                            </Field>
                                            <Field>
                                                <Label>Y</Label>
                                                <Input
                                                    type="number"
                                                    min={0}
                                                    value={repairY}
                                                    onChange={(e) => setRepairY(e.target.value)}
                                                />
                                            </Field>
                                            <Field>
                                                <Label>Z</Label>
                                                <Input
                                                    type="number"
                                                    min={0}
                                                    value={repairZ}
                                                    onChange={(e) => setRepairZ(e.target.value)}
                                                />
                                            </Field>
                                            <Field>
                                                <Label>Target Age</Label>
                                                <Input
                                                    type="number"
                                                    min={0}
                                                    max={99}
                                                    placeholder="0"
                                                    value={repairAge}
                                                    onChange={(e) => setRepairAge(e.target.value)}
                                                />
                                            </Field>
                                        </div>
                                    </div>
                                )}
                            </div>
                        )}

                        {/* BASE (Pre-Departure) */}
                        {verb === 'base' && (
                            <div className="space-y-4">
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <Field>
                                        <Label>Source (Ship or Colony with SUs)</Label>
                                        <Select value={baseSrcVal} onChange={(e) => setBaseSrcVal(e.target.value)}>
                                            <optgroup label="Colonies">
                                                {selectableColonies.map((c) => (
                                                    <option key={c.value} value={c.value}>
                                                        {describeColonyOption(c)} · {c.items.SU ?? 0} SU
                                                    </option>
                                                ))}
                                            </optgroup>
                                            {selectableShips.length > 0 && (
                                                <optgroup label="Ships">
                                                    {selectableShips.map((s) => (
                                                        <option key={s.value} value={s.value}>
                                                            {describeShipOption(s)} · {s.items.SU ?? 0} SU
                                                        </option>
                                                    ))}
                                                </optgroup>
                                            )}
                                        </Select>
                                    </Field>

                                    <Field>
                                        <Label>SU Count (blank or 0 = all available)</Label>
                                        <Input
                                            type="number"
                                            min={0}
                                            placeholder="All available SUs"
                                            value={baseQty}
                                            onChange={(e) => setBaseQty(e.target.value)}
                                        />
                                    </Field>
                                </div>

                                <div className="flex flex-wrap items-center gap-3">
                                    <div className="inline-flex rounded-lg border border-zinc-200 bg-zinc-50 p-0.5 text-xs dark:border-zinc-800 dark:bg-zinc-950">
                                        <button
                                            type="button"
                                            onClick={() => setBaseTargetMode('new')}
                                            className={`rounded-md px-3 py-1 font-medium transition ${
                                                baseTargetMode === 'new'
                                                    ? 'bg-white text-zinc-900 shadow-xs dark:bg-zinc-800 dark:text-white'
                                                    : 'text-zinc-600 dark:text-zinc-400'
                                            }`}
                                        >
                                            New Starbase
                                        </button>
                                        <button
                                            type="button"
                                            disabled={ships.filter((s) => s.is_starbase).length === 0}
                                            onClick={() => setBaseTargetMode('existing')}
                                            className={`rounded-md px-3 py-1 font-medium transition disabled:opacity-40 ${
                                                baseTargetMode === 'existing'
                                                    ? 'bg-white text-zinc-900 shadow-xs dark:bg-zinc-800 dark:text-white'
                                                    : 'text-zinc-600 dark:text-zinc-400'
                                            }`}
                                        >
                                            Expand Existing Starbase
                                        </button>
                                    </div>
                                    <span className="text-xs text-zinc-500 dark:text-zinc-400">
                                        Max starbase tonnage: {Math.floor(species.techs.ma / 2)} (MA/2)
                                    </span>
                                </div>

                                {baseTargetMode === 'new' ? (
                                    <Field>
                                        <Label>New Starbase Name</Label>
                                        <Input
                                            type="text"
                                            placeholder="e.g. Citadel One"
                                            maxLength={31}
                                            value={baseNewName}
                                            onChange={(e) => setBaseNewName(e.target.value)}
                                        />
                                    </Field>
                                ) : (
                                    <Field>
                                        <Label>Existing Starbase</Label>
                                        <Select
                                            value={baseExistingIdx}
                                            onChange={(e) => setBaseExistingIdx(e.target.value)}
                                        >
                                            {ships
                                                .filter((s) => s.is_starbase)
                                                .map((s) => (
                                                    <option key={s.idx} value={String(s.idx)}>
                                                        {s.ship_ref} ({s.x}, {s.y}, {s.z}) · {s.tonnage}t
                                                    </option>
                                                ))}
                                        </Select>
                                    </Field>
                                )}
                            </div>
                        )}

                        {/* TRANSFER */}
                        {verb === 'transfer' && (
                            <div className="space-y-4">
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <Field>
                                        <Label>Source (From)</Label>
                                        <Select
                                            value={transferSrcVal}
                                            onChange={(e) => setTransferSrcVal(e.target.value)}
                                        >
                                            <optgroup label="Colonies">
                                                {selectableColonies.map((c) => (
                                                    <option key={c.value} value={c.value}>
                                                        {describeColonyOption(c)}
                                                    </option>
                                                ))}
                                            </optgroup>
                                            {selectableShips.length > 0 && (
                                                <optgroup label="Ships">
                                                    {selectableShips.map((s) => (
                                                        <option key={s.value} value={s.value}>
                                                            {describeShipOption(s)}
                                                        </option>
                                                    ))}
                                                </optgroup>
                                            )}
                                        </Select>
                                    </Field>

                                    <Field>
                                        <Label>Destination (To)</Label>
                                        <Select
                                            value={transferDstVal}
                                            onChange={(e) => setTransferDstVal(e.target.value)}
                                        >
                                            <optgroup label="Ships">
                                                {selectableShips.map((s) => {
                                                    const sameSec =
                                                        transferSourceSector &&
                                                        s.x === transferSourceSector.x &&
                                                        s.y === transferSourceSector.y &&
                                                        s.z === transferSourceSector.z;
                                                    return (
                                                        <option key={s.value} value={s.value}>
                                                            {describeShipOption(s)}
                                                            {sameSec ? ' ✓ same sector' : ''}
                                                        </option>
                                                    );
                                                })}
                                            </optgroup>
                                            <optgroup label="Colonies">
                                                {selectableColonies.map((c) => {
                                                    const sameSec =
                                                        transferSourceSector &&
                                                        c.x === transferSourceSector.x &&
                                                        c.y === transferSourceSector.y &&
                                                        c.z === transferSourceSector.z;
                                                    return (
                                                        <option key={c.value} value={c.value}>
                                                            {describeColonyOption(c)}
                                                            {sameSec ? ' ✓ same sector' : ''}
                                                        </option>
                                                    );
                                                })}
                                            </optgroup>
                                        </Select>
                                    </Field>

                                    <Field>
                                        <Label>Item</Label>
                                        <Select value={transferItem} onChange={(e) => setTransferItem(e.target.value)}>
                                            {catalog.items.map((it) => {
                                                const have = transferSourceItems[it.code] ?? 0;
                                                return (
                                                    <option key={it.code} value={it.code}>
                                                        {it.code} — {it.name}
                                                        {have > 0 ? ` (have ${have})` : ''}
                                                    </option>
                                                );
                                            })}
                                        </Select>
                                    </Field>

                                    <Field>
                                        <Label>Quantity (0 = all available)</Label>
                                        <Input
                                            type="number"
                                            min={0}
                                            value={transferQty}
                                            onChange={(e) => setTransferQty(e.target.value)}
                                        />
                                    </Field>
                                </div>
                            </div>
                        )}

                        {/* INSTALL (Pre-Departure) */}
                        {verb === 'install' && (
                            <div className="space-y-4">
                                <Field>
                                    <Label>Colony</Label>
                                    <Select value={effectiveColonyVal} onChange={(e) => setColonyVal(e.target.value)}>
                                        {selectableColonies.map((c) => {
                                            const healthyHome =
                                                c.isHomeworld && species.hp_original_base <= c.miBase + c.maBase;
                                            return (
                                                <option key={c.value} value={c.value} disabled={healthyHome}>
                                                    {describeColonyOption(c)} · CU:{c.items.CU ?? 0} IU:
                                                    {c.items.IU ?? 0} AU:{c.items.AU ?? 0}
                                                    {healthyHome ? ' (healthy homeworld)' : ''}
                                                </option>
                                            );
                                        })}
                                    </Select>
                                </Field>

                                <div className="inline-flex rounded-lg border border-zinc-200 bg-zinc-50 p-0.5 text-xs dark:border-zinc-800 dark:bg-zinc-950">
                                    <button
                                        type="button"
                                        onClick={() => setInstallMode('all')}
                                        className={`rounded-md px-3 py-1 font-medium transition ${
                                            installMode === 'all'
                                                ? 'bg-white text-zinc-900 shadow-xs dark:bg-zinc-800 dark:text-white'
                                                : 'text-zinc-600 dark:text-zinc-400'
                                        }`}
                                    >
                                        All IU &amp; AU
                                    </button>
                                    <button
                                        type="button"
                                        onClick={() => setInstallMode('specific')}
                                        className={`rounded-md px-3 py-1 font-medium transition ${
                                            installMode === 'specific'
                                                ? 'bg-white text-zinc-900 shadow-xs dark:bg-zinc-800 dark:text-white'
                                                : 'text-zinc-600 dark:text-zinc-400'
                                        }`}
                                    >
                                        Specific Item
                                    </button>
                                </div>

                                {installMode === 'specific' && (
                                    <div className="grid gap-4 sm:grid-cols-2">
                                        <Field>
                                            <Label>Item Type</Label>
                                            <Select
                                                value={installItem}
                                                onChange={(e) => setInstallItem(e.target.value as 'IU' | 'AU')}
                                            >
                                                <option value="IU">IU — Industrial Unit</option>
                                                <option value="AU">AU — Agricultural Unit</option>
                                            </Select>
                                        </Field>
                                        <Field>
                                            <Label>Quantity (0 = all)</Label>
                                            <Input
                                                type="number"
                                                min={0}
                                                value={installQty}
                                                onChange={(e) => setInstallQty(e.target.value)}
                                            />
                                        </Field>
                                    </div>
                                )}
                            </div>
                        )}

                        {/* NAME PLANET */}
                        {verb === 'name' && (
                            <div className="space-y-4">
                                {knownSectors.length > 0 && (
                                    <Field>
                                        <Label>Quick-fill Star System</Label>
                                        <Select
                                            value=""
                                            onChange={(e) => {
                                                if (!e.target.value) {
                                                    return;
                                                }
                                                const [sx, sy, sz] = e.target.value.split(',');
                                                setNameX(sx);
                                                setNameY(sy);
                                                setNameZ(sz);
                                            }}
                                        >
                                            <option value="">Choose a visited system or ship sector…</option>
                                            {knownSectors.map((sec) => (
                                                <option
                                                    key={`${sec.x},${sec.y},${sec.z}`}
                                                    value={`${sec.x},${sec.y},${sec.z}`}
                                                >
                                                    {sec.label}
                                                </option>
                                            ))}
                                        </Select>
                                    </Field>
                                )}
                                <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
                                    <Field>
                                        <Label>X</Label>
                                        <Input
                                            type="number"
                                            min={0}
                                            value={nameX}
                                            onChange={(e) => setNameX(e.target.value)}
                                        />
                                    </Field>
                                    <Field>
                                        <Label>Y</Label>
                                        <Input
                                            type="number"
                                            min={0}
                                            value={nameY}
                                            onChange={(e) => setNameY(e.target.value)}
                                        />
                                    </Field>
                                    <Field>
                                        <Label>Z</Label>
                                        <Input
                                            type="number"
                                            min={0}
                                            value={nameZ}
                                            onChange={(e) => setNameZ(e.target.value)}
                                        />
                                    </Field>
                                    <Field>
                                        <Label>Orbit # (1–9)</Label>
                                        <Input
                                            type="number"
                                            min={1}
                                            max={9}
                                            value={namePN}
                                            onChange={(e) => setNamePN(e.target.value)}
                                        />
                                    </Field>
                                </div>
                                <Field>
                                    <Label>New Planet Name</Label>
                                    <Input
                                        type="text"
                                        maxLength={31}
                                        placeholder="e.g. New Horizon"
                                        value={newPlanetName}
                                        onChange={(e) => setNewPlanetName(e.target.value)}
                                    />
                                </Field>
                            </div>
                        )}

                        {/* DISBAND (Pre-Departure) */}
                        {verb === 'disband' && (
                            <div className="space-y-3">
                                <Field>
                                    <Label>Colony to Disband</Label>
                                    <Select value={effectiveColonyVal} onChange={(e) => setColonyVal(e.target.value)}>
                                        {selectableColonies.map((c) => (
                                            <option
                                                key={c.value}
                                                value={c.value}
                                                disabled={c.isHomeworld || c.isBesieged}
                                            >
                                                {describeColonyOption(c)}
                                                {c.isHomeworld
                                                    ? ' (homeworld — cannot disband)'
                                                    : c.isBesieged
                                                      ? ' (besieged — cannot disband)'
                                                      : ''}
                                            </option>
                                        ))}
                                    </Select>
                                </Field>
                                <p className="flex items-center gap-1.5 text-xs text-amber-700 dark:text-amber-300">
                                    <ExclamationTriangleIcon className="size-4 shrink-0" />
                                    <span>
                                        Disbanding turns the colony&apos;s MI and MA base into CUs plus half into
                                        IUs/AUs.
                                    </span>
                                </p>
                            </div>
                        )}

                        {/* TERRAFORM (Post-Arrival) */}
                        {verb === 'terraform' && (
                            <div className="grid gap-4 sm:grid-cols-2">
                                <Field>
                                    <Label>Colony</Label>
                                    <Select value={effectiveColonyVal} onChange={(e) => setColonyVal(e.target.value)}>
                                        {selectableColonies.map((c) => (
                                            <option key={c.value} value={c.value} disabled={c.isHomeworld}>
                                                {describeColonyOption(c)} · {c.items.TP ?? 0} TP
                                                {c.isHomeworld ? ' (homeworld)' : ''}
                                            </option>
                                        ))}
                                    </Select>
                                </Field>
                                <Field>
                                    <Label>TP Count (blank = all needed, min 3)</Label>
                                    <Input
                                        type="number"
                                        min={0}
                                        step={3}
                                        placeholder="All needed TPs"
                                        value={terraformQty}
                                        onChange={(e) => setTerraformQty(e.target.value)}
                                    />
                                </Field>
                            </div>
                        )}

                        {/* DIPLOMACY & MESSAGE & TEACH */}
                        {(category === 'diplomacy' || verb === 'teach') && (
                            <div className="space-y-4">
                                {known_species.length > 0 && (
                                    <div className="flex flex-wrap items-center gap-2 rounded-lg border border-zinc-200 bg-zinc-50 px-3 py-2 text-xs dark:border-zinc-800 dark:bg-zinc-950">
                                        <span className="font-medium text-zinc-600 dark:text-zinc-400">
                                            Current stance:
                                        </span>
                                        {known_species.map((sp) => (
                                            <Badge key={sp.species_id} color={relationBadgeColor(sp.relation)}>
                                                SP {sp.name} · {sp.relation}
                                            </Badge>
                                        ))}
                                    </div>
                                )}

                                {known_species.length === 0 && verb !== 'enemy' && verb !== 'neutral' ? (
                                    <div className="rounded-lg border border-dashed border-zinc-200 px-4 py-4 text-sm text-zinc-500 dark:border-zinc-800 dark:text-zinc-400">
                                        You have not met any other species yet. Contact another species before sending
                                        diplomatic orders or messages.
                                    </div>
                                ) : (
                                    <>
                                        <Field>
                                            <Label>Target Species</Label>
                                            <Select
                                                value={effectiveSpeciesVal}
                                                onChange={(e) => setTargetSpeciesVal(e.target.value)}
                                            >
                                                {(verb === 'enemy' || verb === 'neutral') && (
                                                    <option value="all">All species (0)</option>
                                                )}
                                                {known_species.map((sp) => (
                                                    <option key={sp.species_id} value={String(sp.species_id)}>
                                                        SP {sp.name} (#{sp.species_no}) — currently {sp.relation}
                                                    </option>
                                                ))}
                                            </Select>
                                        </Field>

                                        {verb === 'send' && (
                                            <div className="grid gap-4 sm:grid-cols-2">
                                                <Field>
                                                    <Label>Economic Units (EUs)</Label>
                                                    <Input
                                                        type="number"
                                                        min={1}
                                                        value={sendAmount}
                                                        onChange={(e) => setSendAmount(e.target.value)}
                                                    />
                                                </Field>
                                                <div className="flex flex-col justify-end pb-1 text-xs text-zinc-600 dark:text-zinc-400">
                                                    <span>
                                                        Starting treasury:{' '}
                                                        <strong className="tabular-nums text-zinc-900 dark:text-white">
                                                            {species.econ_units.toLocaleString()} EUs
                                                        </strong>
                                                    </span>
                                                    <span>
                                                        Projected after draft:{' '}
                                                        <strong
                                                            className={`tabular-nums ${
                                                                budget.projectedTreasury < 0
                                                                    ? 'text-red-600 dark:text-red-400'
                                                                    : 'text-zinc-900 dark:text-white'
                                                            }`}
                                                        >
                                                            {budget.projectedTreasury.toLocaleString()} EUs
                                                        </strong>
                                                    </span>
                                                </div>
                                            </div>
                                        )}

                                        {verb === 'message' && (
                                            <Field>
                                                <Label className="flex items-center justify-between gap-2">
                                                    <span className="inline-flex items-center gap-1.5">
                                                        <ChatBubbleLeftRightIcon className="size-4 text-zinc-500" />
                                                        Message Body
                                                    </span>
                                                    <span className="text-xs font-normal tabular-nums text-zinc-500 dark:text-zinc-400">
                                                        {messageLineCount} {messageLineCount === 1 ? 'line' : 'lines'} ·{' '}
                                                        {messageText.length} chars
                                                    </span>
                                                </Label>
                                                <Textarea
                                                    rows={5}
                                                    placeholder="Write your diplomatic message… (Do not start any line with ZZZ)"
                                                    value={messageText}
                                                    invalid={zzzLine !== null}
                                                    onChange={(e) => setMessageText(e.target.value)}
                                                />
                                                {zzzLine !== null ? (
                                                    <p className="mt-1.5 flex items-center gap-1.5 text-xs font-medium text-red-600 dark:text-red-400">
                                                        <ExclamationCircleIcon className="size-4 shrink-0" />
                                                        <span>
                                                            Line {zzzLine} starts with &ldquo;ZZZ&rdquo;, which
                                                            terminates messages in the engine format.
                                                        </span>
                                                    </p>
                                                ) : (
                                                    <Description>
                                                        Lines starting with{' '}
                                                        <code className="font-mono text-xs">ZZZ</code> are forbidden
                                                        because the engine uses ZZZ as the end-of-message marker.
                                                    </Description>
                                                )}
                                            </Field>
                                        )}

                                        {verb === 'teach' && (
                                            <div className="grid gap-4 sm:grid-cols-2">
                                                <Field>
                                                    <Label>Technology</Label>
                                                    <Select
                                                        value={teachTech}
                                                        onChange={(e) => setTeachTech(e.target.value)}
                                                    >
                                                        {TECH_LIST.map((t) => {
                                                            const lvl =
                                                                species.techs[
                                                                    t.code.toLowerCase() as keyof typeof species.techs
                                                                ] ?? 0;
                                                            return (
                                                                <option key={t.code} value={t.code} disabled={lvl <= 0}>
                                                                    {t.code} — {t.name} (Level {lvl})
                                                                    {lvl <= 0 ? ' · locked' : ''}
                                                                </option>
                                                            );
                                                        })}
                                                    </Select>
                                                </Field>
                                                <Field>
                                                    <Label>Max Level Cap (optional)</Label>
                                                    <Input
                                                        type="number"
                                                        min={1}
                                                        max={
                                                            species.techs[
                                                                teachTech.toLowerCase() as keyof typeof species.techs
                                                            ] || undefined
                                                        }
                                                        placeholder="Up to your full level"
                                                        value={teachLevel}
                                                        onChange={(e) => setTeachLevel(e.target.value)}
                                                    />
                                                </Field>
                                            </div>
                                        )}
                                    </>
                                )}
                            </div>
                        )}

                        {formError && (
                            <p className="flex items-center gap-1.5 text-xs font-medium text-red-600 dark:text-red-400">
                                <ExclamationCircleIcon className="size-4 shrink-0" />
                                <span>{formError}</span>
                            </p>
                        )}

                        <div className="flex justify-end">
                            <Button
                                type="button"
                                outline
                                onClick={handleAdd}
                                disabled={verb === 'message' && zzzLine !== null}
                            >
                                <PlusIcon />
                                Add {activeVerbMeta?.label ?? 'Order'}
                            </Button>
                        </div>
                    </div>
                </section>
            )}
        </div>
    );
}
