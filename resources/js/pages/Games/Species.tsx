import {
    ArrowLeftIcon,
    ArrowPathIcon,
    CheckCircleIcon,
    SparklesIcon,
    XMarkIcon,
} from '@heroicons/react/16/solid';
import { Head, router, useForm, usePage } from '@inertiajs/react';
import { type FormEvent, useEffect, useMemo, useState } from 'react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { DescriptionDetails, DescriptionList, DescriptionTerm } from '@/components/catalyst/description-list';
import { Divider } from '@/components/catalyst/divider';
import { Description, ErrorMessage, Field, Fieldset, Label } from '@/components/catalyst/fieldset';
import { Heading, Subheading } from '@/components/catalyst/heading';
import { Select } from '@/components/catalyst/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';
import type {
    Game,
    SpeciesAssignmentPreview,
    SpeciesRosterItem,
    UnclaimedHomeSystem,
    User,
    WorldPlanetGas,
} from '@/types';

type GamesSpeciesProps = {
    game: Game;
    species: SpeciesRosterItem[];
    unassignedPlayers: User[];
    unclaimedSystems: UnclaimedHomeSystem[];
    canAssign: boolean;
};

const STAR_TYPE_PREFIX: Record<number, string> = {
    1: 'd',
    2: 'D',
    3: '',
    4: 'g',
};

const STAR_COLOR_CODES: Record<number, string> = {
    1: 'O',
    2: 'B',
    3: 'A',
    4: 'F',
    5: 'G',
    6: 'K',
    7: 'M',
};

const GAS_LABELS: Record<number, string> = {
    1: 'H₂',
    2: 'CH₄',
    3: 'He',
    4: 'NH₃',
    5: 'N₂',
    6: 'CO₂',
    7: 'O₂',
    8: 'HCl',
    9: 'Cl₂',
    10: 'F₂',
    11: 'H₂O',
    12: 'SO₂',
    13: 'H₂S',
};

function formatStarCode(starType: number, color: number, size: number): string {
    const prefix = STAR_TYPE_PREFIX[starType] ?? '';
    const colorCode = STAR_COLOR_CODES[color] ?? '?';
    return `${prefix}${colorCode}${size}`;
}

function formatGases(gases: WorldPlanetGas[]): string {
    if (gases.length === 0) {
        return 'None';
    }
    return gases.map((g) => `${GAS_LABELS[g.gas] ?? `G${g.gas}`} ${g.percent}%`).join(', ');
}

function formatGasList(gases: number[]): string {
    if (gases.length === 0) {
        return 'None';
    }
    return gases.map((g) => GAS_LABELS[g] ?? `G${g}`).join(', ');
}

function coordKey(sys: { x: number; y: number; z: number }): string {
    return `${sys.x},${sys.y},${sys.z}`;
}

export default function Species({ game, species, unassignedPlayers, unclaimedSystems, canAssign }: GamesSpeciesProps) {
    const page = usePage();
    const flashedPreview = page.flash?.assignmentPreview as SpeciesAssignmentPreview | undefined;

    const unassignedSpecies = useMemo(() => species.filter((s) => !s.assigned), [species]);
    const assignedCount = species.length - unassignedSpecies.length;

    const [selectedSpeciesId, setSelectedSpeciesId] = useState<string>(
        unassignedSpecies[0] ? String(unassignedSpecies[0].id) : '',
    );
    const [selectedSystemKey, setSelectedSystemKey] = useState<string>(
        unclaimedSystems[0] ? coordKey(unclaimedSystems[0]) : '',
    );
    const [preview, setPreview] = useState<SpeciesAssignmentPreview | null>(flashedPreview ?? null);
    const [accepting, setAccepting] = useState(false);

    const form = useForm({
        user_id: unassignedPlayers[0] ? String(unassignedPlayers[0].id) : '',
        selection_mode: 'direct' as 'direct' | 'random',
        x: unclaimedSystems[0]?.x ?? 0,
        y: unclaimedSystems[0]?.y ?? 0,
        z: unclaimedSystems[0]?.z ?? 0,
        seed: '',
    });

    useEffect(() => {
        if (flashedPreview) {
            setPreview(flashedPreview);
        }
    }, [flashedPreview]);

    useEffect(() => {
        if (!unassignedSpecies.some((s) => String(s.id) === selectedSpeciesId)) {
            setSelectedSpeciesId(unassignedSpecies[0] ? String(unassignedSpecies[0].id) : '');
        }
    }, [unassignedSpecies, selectedSpeciesId]);

    useEffect(() => {
        if (!unassignedPlayers.some((u) => String(u.id) === form.data.user_id)) {
            form.setData('user_id', unassignedPlayers[0] ? String(unassignedPlayers[0].id) : '');
        }
    }, [unassignedPlayers]);

    useEffect(() => {
        if (!unclaimedSystems.some((sys) => coordKey(sys) === selectedSystemKey)) {
            const first = unclaimedSystems[0];
            if (first) {
                setSelectedSystemKey(coordKey(first));
                form.setData((prev) => ({ ...prev, x: first.x, y: first.y, z: first.z }));
            } else {
                setSelectedSystemKey('');
            }
        }
    }, [unclaimedSystems, selectedSystemKey]);

    const handleSystemChange = (value: string) => {
        setSelectedSystemKey(value);
        const match = unclaimedSystems.find((sys) => coordKey(sys) === value);
        if (match) {
            form.setData((prev) => ({ ...prev, x: match.x, y: match.y, z: match.z }));
        }
    };

    const submitPreview = (modeOverride?: 'direct' | 'random') => {
        if (!selectedSpeciesId) {
            return;
        }
        const mode = modeOverride ?? form.data.selection_mode;
        form.transform((data) => ({
            user_id: Number(data.user_id),
            selection_mode: mode,
            x: mode === 'direct' ? data.x : null,
            y: mode === 'direct' ? data.y : null,
            z: mode === 'direct' ? data.z : null,
            seed: '',
        }));
        form.post(`/games/${game.id}/species/${selectedSpeciesId}/assignment/preview`, {
            preserveScroll: true,
        });
    };

    const handlePreviewSubmit = (e: FormEvent) => {
        e.preventDefault();
        submitPreview();
    };

    const handleAccept = () => {
        if (!preview) {
            return;
        }
        setAccepting(true);
        router.post(
            `/games/${game.id}/species/${preview.species_id}/assignment`,
            {
                user_id: preview.user_id,
                x: preview.system.x,
                y: preview.system.y,
                z: preview.system.z,
                seed: preview.seed,
            },
            {
                preserveScroll: true,
                onSuccess: () => {
                    setPreview(null);
                },
                onFinish: () => {
                    setAccepting(false);
                },
            },
        );
    };

    const handleReject = () => {
        setPreview(null);
    };

    const formErrors = form.errors as Record<string, string | undefined>;
    const readyToAssign =
        canAssign && unassignedSpecies.length > 0 && unassignedPlayers.length > 0 && unclaimedSystems.length > 0;

    return (
        <AppLayout>
            <Head title={`Species & Homeworlds · ${game.name}`} />

            <div className="flex flex-wrap items-start justify-between gap-4">
                <div>
                    <p className="text-xs/6 font-medium text-zinc-500 dark:text-zinc-400">
                        Games / {game.name} / Species
                    </p>
                    <div className="mt-1 flex flex-wrap items-center gap-3">
                        <Heading>Species &amp; Homeworlds</Heading>
                        <Badge color={canAssign ? 'emerald' : 'amber'}>
                            {game.launched_at
                                ? 'Launched'
                                : game.galaxy_committed_at
                                  ? 'Ready for assignment'
                                  : 'Galaxy not committed'}
                        </Badge>
                    </div>
                    <Text className="mt-1">
                        Assign unassigned players to species slots and potential home systems. Review the generated
                        homeworld and atmosphere before accepting.
                    </Text>
                </div>

                <div className="flex flex-wrap items-center gap-2">
                    <Button outline href={`/games/${game.id}/galaxy`}>
                        Manage Galaxy
                    </Button>
                    <Button outline href={`/games/${game.id}`}>
                        <ArrowLeftIcon />
                        Back to Game
                    </Button>
                </div>
            </div>

            {!game.galaxy_committed_at && (
                <div className="mt-6 rounded-xl border border-amber-200 bg-amber-50 p-4 text-sm text-amber-900 dark:border-amber-500/30 dark:bg-amber-950/30 dark:text-amber-200">
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <p>
                            Commit the galaxy setup before assigning players to species and home systems. Species
                            capacity ({game.species_capacity}) is locked once the galaxy is committed.
                        </p>
                        <Button outline href={`/games/${game.id}/galaxy`}>
                            Go to Galaxy Setup
                        </Button>
                    </div>
                </div>
            )}

            <div className="mt-6 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                <div className="rounded-xl border border-zinc-200 bg-white p-4 dark:border-white/10 dark:bg-zinc-900">
                    <p className="text-xs font-medium text-zinc-500 dark:text-zinc-400">Species capacity</p>
                    <p className="mt-1 text-2xl font-semibold text-zinc-950 dark:text-white">{species.length}</p>
                </div>
                <div className="rounded-xl border border-zinc-200 bg-white p-4 dark:border-white/10 dark:bg-zinc-900">
                    <p className="text-xs font-medium text-zinc-500 dark:text-zinc-400">Assigned species</p>
                    <p className="mt-1 text-2xl font-semibold text-zinc-950 dark:text-white">
                        {assignedCount} / {species.length}
                    </p>
                </div>
                <div className="rounded-xl border border-zinc-200 bg-white p-4 dark:border-white/10 dark:bg-zinc-900">
                    <p className="text-xs font-medium text-zinc-500 dark:text-zinc-400">Available players</p>
                    <p className="mt-1 text-2xl font-semibold text-zinc-950 dark:text-white">
                        {unassignedPlayers.length}
                    </p>
                </div>
                <div className="rounded-xl border border-zinc-200 bg-white p-4 dark:border-white/10 dark:bg-zinc-900">
                    <p className="text-xs font-medium text-zinc-500 dark:text-zinc-400">Unclaimed home systems</p>
                    <p className="mt-1 text-2xl font-semibold text-zinc-950 dark:text-white">
                        {unclaimedSystems.length}
                    </p>
                </div>
            </div>

            {canAssign && (
                <section className="mt-6 rounded-xl border border-zinc-200 bg-white p-6 dark:border-white/10 dark:bg-zinc-900">
                    <Subheading>Assign Player &amp; Home System</Subheading>
                    <Text className="mt-1">
                        Choose an unassigned species slot, a player in this game, and either pick a specific potential
                        home system or let the system choose one randomly.
                    </Text>

                    <Divider className="my-5" soft />

                    {!readyToAssign ? (
                        <Text>
                            {unassignedSpecies.length === 0
                                ? 'All species slots have been assigned.'
                                : unassignedPlayers.length === 0
                                  ? 'No unassigned players in this game. Add players on the game page first.'
                                  : 'No unclaimed potential home systems remain.'}
                        </Text>
                    ) : (
                        <form onSubmit={handlePreviewSubmit}>
                            <Fieldset disabled={form.processing || accepting}>
                                <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-4">
                                    <Field>
                                        <Label>Species slot</Label>
                                        <Description>Unassigned species to populate.</Description>
                                        <Select
                                            name="species_id"
                                            value={selectedSpeciesId}
                                            onChange={(e) => setSelectedSpeciesId(e.target.value)}
                                        >
                                            {unassignedSpecies.map((sp) => (
                                                <option key={sp.id} value={sp.id}>
                                                    #{sp.species_no} · {sp.name}
                                                </option>
                                            ))}
                                        </Select>
                                        {formErrors.species && <ErrorMessage>{formErrors.species}</ErrorMessage>}
                                    </Field>

                                    <Field>
                                        <Label>Player</Label>
                                        <Description>Game player without a species.</Description>
                                        <Select
                                            name="user_id"
                                            value={form.data.user_id}
                                            onChange={(e) => form.setData('user_id', e.target.value)}
                                        >
                                            {unassignedPlayers.map((u) => (
                                                <option key={u.id} value={u.id}>
                                                    {u.name} ({u.email})
                                                </option>
                                            ))}
                                        </Select>
                                        {formErrors.user_id && <ErrorMessage>{formErrors.user_id}</ErrorMessage>}
                                    </Field>

                                    <Field>
                                        <Label>Home system selection</Label>
                                        <Description>Direct pick or random unclaimed system.</Description>
                                        <Select
                                            name="selection_mode"
                                            value={form.data.selection_mode}
                                            onChange={(e) =>
                                                form.setData('selection_mode', e.target.value as 'direct' | 'random')
                                            }
                                        >
                                            <option value="direct">Choose directly</option>
                                            <option value="random">Pick randomly</option>
                                        </Select>
                                    </Field>

                                    {form.data.selection_mode === 'direct' && (
                                        <Field>
                                            <Label>Potential home system</Label>
                                            <Description>Unclaimed tagged systems.</Description>
                                            <Select
                                                name="system"
                                                value={selectedSystemKey}
                                                onChange={(e) => handleSystemChange(e.target.value)}
                                            >
                                                {unclaimedSystems.map((sys) => (
                                                    <option key={coordKey(sys)} value={coordKey(sys)}>
                                                        ({sys.x}, {sys.y}, {sys.z}) ·{' '}
                                                        {formatStarCode(sys.star_type, sys.color, sys.size)} ·{' '}
                                                        {sys.planet_count} planets
                                                    </option>
                                                ))}
                                            </Select>
                                            {formErrors.system && <ErrorMessage>{formErrors.system}</ErrorMessage>}
                                        </Field>
                                    )}
                                </div>
                            </Fieldset>

                            <div className="mt-6 flex flex-wrap items-center gap-3">
                                <Button type="submit" color="dark/zinc" disabled={form.processing || accepting}>
                                    <SparklesIcon />
                                    {form.processing ? 'Generating preview...' : 'Preview assignment'}
                                </Button>
                                {formErrors.system && form.data.selection_mode === 'random' && (
                                    <span className="text-sm text-red-600">{formErrors.system}</span>
                                )}
                            </div>
                        </form>
                    )}
                </section>
            )}

            {preview && (
                <section className="mt-6 rounded-xl border-2 border-indigo-200 bg-white p-6 dark:border-indigo-500/40 dark:bg-zinc-900">
                    <div className="flex flex-wrap items-start justify-between gap-4">
                        <div>
                            <div className="flex items-center gap-2.5">
                                <Subheading>Assignment Preview</Subheading>
                                <Badge color="indigo">Not saved yet</Badge>
                            </div>
                            <Text className="mt-1">
                                Review the varied home system template, species atmosphere, and starting economy. Accept
                                to save or reject to discard without changes.
                            </Text>
                        </div>

                        <div className="flex flex-wrap items-center gap-2">
                            <Button
                                type="button"
                                color="emerald"
                                disabled={accepting}
                                onClick={handleAccept}
                            >
                                <CheckCircleIcon />
                                {accepting ? 'Saving...' : 'Accept & Save'}
                            </Button>
                            <Button
                                type="button"
                                outline
                                disabled={form.processing || accepting}
                                onClick={() => submitPreview(preview.selection_mode)}
                            >
                                <ArrowPathIcon />
                                Re-roll
                            </Button>
                            <Button type="button" outline disabled={accepting} onClick={handleReject}>
                                <XMarkIcon />
                                Reject
                            </Button>
                        </div>
                    </div>

                    <Divider className="my-5" soft />

                    <div className="grid gap-6 lg:grid-cols-2">
                        <DescriptionList>
                            <DescriptionTerm>Species slot</DescriptionTerm>
                            <DescriptionDetails>
                                #{preview.species_no} · {preview.species_name}
                            </DescriptionDetails>

                            <DescriptionTerm>Assigned player</DescriptionTerm>
                            <DescriptionDetails>
                                {preview.user_name} ({preview.user_email})
                            </DescriptionDetails>

                            <DescriptionTerm>Home system</DescriptionTerm>
                            <DescriptionDetails>
                                ({preview.system.x}, {preview.system.y}, {preview.system.z}) ·{' '}
                                {formatStarCode(preview.system.star_type, preview.system.color, preview.system.size)} ·
                                Orbit {preview.home_orbit}
                            </DescriptionDetails>

                            <DescriptionTerm>Preview seed</DescriptionTerm>
                            <DescriptionDetails className="font-mono text-xs">{preview.seed}</DescriptionDetails>
                        </DescriptionList>

                        <DescriptionList>
                            <DescriptionTerm>Required gas</DescriptionTerm>
                            <DescriptionDetails>
                                {GAS_LABELS[preview.required_gas] ?? `G${preview.required_gas}`}{' '}
                                ({preview.required_gas_min}%–{preview.required_gas_max}%)
                            </DescriptionDetails>

                            <DescriptionTerm>Neutral gases</DescriptionTerm>
                            <DescriptionDetails>{formatGasList(preview.neutral_gases)}</DescriptionDetails>

                            <DescriptionTerm>Poisonous gases</DescriptionTerm>
                            <DescriptionDetails>{formatGasList(preview.poison_gases)}</DescriptionDetails>

                            <DescriptionTerm>Starting economy</DescriptionTerm>
                            <DescriptionDetails>
                                MI Base {preview.mi_base} · MA Base {preview.ma_base} · Pop {preview.pop_units} ·{' '}
                                {preview.shipyards} Shipyard
                            </DescriptionDetails>
                        </DescriptionList>
                    </div>

                    <div className="mt-6">
                        <p className="mb-2 text-sm font-medium text-zinc-900 dark:text-white">
                            Varied Home System Planets ({preview.planets.length})
                        </p>
                        <Table dense>
                            <TableHead>
                                <TableRow>
                                    <TableHeader>Orbit</TableHeader>
                                    <TableHeader>Diameter</TableHeader>
                                    <TableHeader>Gravity</TableHeader>
                                    <TableHeader>TC</TableHeader>
                                    <TableHeader>PC</TableHeader>
                                    <TableHeader>MD</TableHeader>
                                    <TableHeader>Atmosphere</TableHeader>
                                </TableRow>
                            </TableHead>
                            <TableBody>
                                {preview.planets.map((p) => (
                                    <TableRow key={p.orbit}>
                                        <TableCell className="font-medium">
                                            Orbit {p.orbit}
                                            {p.special === 1 && (
                                                <Badge color="emerald" className="ml-2">
                                                    Homeworld
                                                </Badge>
                                            )}
                                        </TableCell>
                                        <TableCell>{p.diameter}</TableCell>
                                        <TableCell>{(p.gravity / 100).toFixed(2)}g</TableCell>
                                        <TableCell>{p.temperature_class}</TableCell>
                                        <TableCell>{p.pressure_class}</TableCell>
                                        <TableCell>{(p.mining_difficulty / 100).toFixed(2)}</TableCell>
                                        <TableCell>{formatGases(p.gases)}</TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    </div>
                </section>
            )}

            <section className="mt-6 rounded-xl border border-zinc-200 bg-white p-6 dark:border-white/10 dark:bg-zinc-900">
                <Subheading>Species Roster ({species.length})</Subheading>
                <Text className="mt-1">
                    All species slots created during galaxy setup. Once assigned, players can customize their species
                    name, government, homeworld name, and starting tech levels.
                </Text>

                <div className="mt-4">
                    <Table dense>
                        <TableHead>
                            <TableRow>
                                <TableHeader>#</TableHeader>
                                <TableHeader>Species</TableHeader>
                                <TableHeader>Player</TableHeader>
                                <TableHeader>Homeworld</TableHeader>
                                <TableHeader>Economy / Atmosphere</TableHeader>
                                <TableHeader>Status</TableHeader>
                                <TableHeader className="text-right">Action</TableHeader>
                            </TableRow>
                        </TableHead>
                        <TableBody>
                            {species.map((sp) => (
                                <TableRow key={sp.id}>
                                    <TableCell className="font-mono text-xs">{sp.species_no}</TableCell>
                                    <TableCell>
                                        <div className="font-medium text-zinc-950 dark:text-white">{sp.name}</div>
                                        <div className="text-xs text-zinc-500">
                                            {sp.govt_name} ({sp.govt_type})
                                        </div>
                                    </TableCell>
                                    <TableCell>
                                        {sp.user ? (
                                            <div>
                                                <div className="font-medium">{sp.user.name}</div>
                                                <div className="text-xs text-zinc-500">{sp.user.email}</div>
                                            </div>
                                        ) : (
                                            <span className="text-zinc-400">Unassigned</span>
                                        )}
                                    </TableCell>
                                    <TableCell>
                                        {sp.assigned ? (
                                            <div>
                                                <div className="font-medium">{sp.homeworld_name}</div>
                                                <div className="font-mono text-xs text-zinc-500">
                                                    ({sp.x}, {sp.y}, {sp.z}) · Orbit {sp.pn}
                                                </div>
                                            </div>
                                        ) : (
                                            <span className="text-zinc-400">—</span>
                                        )}
                                    </TableCell>
                                    <TableCell>
                                        {sp.assigned ? (
                                            <div className="text-xs">
                                                <div>
                                                    MI {sp.mi_base} · MA {sp.ma_base} · O₂ {sp.required_gas_min}–
                                                    {sp.required_gas_max}%
                                                </div>
                                                <div className="text-zinc-500">
                                                    Techs: MI {sp.techs.mi} MA {sp.techs.ma} ML {sp.techs.ml} GV{' '}
                                                    {sp.techs.gv} LS {sp.techs.ls} BI {sp.techs.bi}
                                                </div>
                                            </div>
                                        ) : (
                                            <span className="text-zinc-400">—</span>
                                        )}
                                    </TableCell>
                                    <TableCell>
                                        <Badge color={sp.assigned ? 'emerald' : 'zinc'}>
                                            {sp.assigned ? 'Assigned' : 'Unassigned'}
                                        </Badge>
                                    </TableCell>
                                    <TableCell className="text-right">
                                        {!sp.assigned && readyToAssign && (
                                            <Button
                                                type="button"
                                                outline
                                                onClick={() => {
                                                    setSelectedSpeciesId(String(sp.id));
                                                    window.scrollTo({ top: 0, behavior: 'smooth' });
                                                }}
                                            >
                                                Select
                                            </Button>
                                        )}
                                    </TableCell>
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                </div>
            </section>
        </AppLayout>
    );
}
