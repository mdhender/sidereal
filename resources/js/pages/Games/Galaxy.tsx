import {
    ArrowLeftIcon,
    ArrowPathIcon,
    CheckCircleIcon,
    GlobeAltIcon,
    LockClosedIcon,
    SparklesIcon,
    TrashIcon,
} from '@heroicons/react/16/solid';
import { Head, router, useForm } from '@inertiajs/react';
import { type FormEvent, useEffect, useMemo, useState } from 'react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Checkbox, CheckboxField } from '@/components/catalyst/checkbox';
import { DescriptionDetails, DescriptionList, DescriptionTerm } from '@/components/catalyst/description-list';
import { Dialog, DialogActions, DialogDescription, DialogTitle } from '@/components/catalyst/dialog';
import { Divider } from '@/components/catalyst/divider';
import { Description, ErrorMessage, Field, Fieldset, Label } from '@/components/catalyst/fieldset';
import { Heading, Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';
import type { GalaxySummary, GalaxySystemView, GalaxyWorkflowState, Game, WorldPlanetGas } from '@/types';

type GamesGalaxyProps = {
    game: Game;
    summary: GalaxySummary;
    systems: GalaxySystemView[];
    suggestedSeed: string;
};

type Projection = 'xy' | 'xz' | 'yz';

type GalaxyPreset = {
    name: string;
    description: string;
    radius: number;
    stars: number;
    species: number;
};

const PRESETS: GalaxyPreset[] = [
    { name: 'Compact', description: '8 species · 48 stars', radius: 16, stars: 48, species: 8 },
    { name: 'Standard', description: '15 species · 90 stars', radius: 20, stars: 90, species: 15 },
    { name: 'Large', description: '25 species · 150 stars', radius: 24, stars: 150, species: 25 },
    { name: 'Vast', description: '40 species · 360 stars', radius: 32, stars: 360, species: 40 },
];

const STAR_TYPE_LABELS: Record<number, string> = {
    1: 'Dwarf',
    2: 'Degenerate',
    3: 'Main Sequence',
    4: 'Giant',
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

const STAR_COLOR_LABELS: Record<number, string> = {
    1: 'O (Blue)',
    2: 'B (Blue-White)',
    3: 'A (White)',
    4: 'F (Yellow-White)',
    5: 'G (Yellow)',
    6: 'K (Orange)',
    7: 'M (Red)',
};

const STAR_COLOR_HEX: Record<number, string> = {
    1: '#7dd3fc',
    2: '#bae6fd',
    3: '#f8fafc',
    4: '#fef08a',
    5: '#fde047',
    6: '#fdba74',
    7: '#fca5a5',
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

function suggestGalaxy(species: number, lessCrowded: boolean): { stars: number; radius: number } {
    const rawStars = lessCrowded ? Math.floor((3 * species * 90) / (2 * 15)) : Math.floor((species * 90) / 15);
    const stars = Math.min(1000, Math.max(12, rawStars));
    const target = Math.floor((stars * 8000) / 90);
    let radius = 6;
    while (radius < 50 && radius * radius * radius < target) {
        radius++;
    }
    return { stars, radius };
}

function stateMeta(state: GalaxyWorkflowState): {
    label: string;
    color: 'zinc' | 'amber' | 'sky' | 'emerald';
} {
    switch (state) {
        case 'unconfigured':
            return { label: 'Not generated', color: 'zinc' };
        case 'configured':
            return { label: 'Parameters saved', color: 'sky' };
        case 'preview':
            return { label: 'Preview ready', color: 'amber' };
        case 'committed':
            return { label: 'Committed', color: 'emerald' };
        case 'launched':
            return { label: 'Launched', color: 'emerald' };
    }
}

function generateClientSeed(): string {
    const arr = new Uint32Array(2);
    crypto.getRandomValues(arr);
    const value = (BigInt(arr[0] & 0x000fffff) << 32n) | BigInt(arr[1]);
    return (value === 0n ? 197721n : value).toString(10);
}

function systemKey(sys: Pick<GalaxySystemView, 'x' | 'y' | 'z'>): string {
    return `${sys.x},${sys.y},${sys.z}`;
}

function projectCoord(sys: Pick<GalaxySystemView, 'x' | 'y' | 'z'>, projection: Projection): [number, number] {
    switch (projection) {
        case 'xy':
            return [sys.x, sys.y];
        case 'xz':
            return [sys.x, sys.z];
        case 'yz':
            return [sys.y, sys.z];
    }
}

function formatStarCode(starType: number, color: number, size: number): string {
    const prefix = STAR_TYPE_PREFIX[starType] ?? '';
    const colorCode = STAR_COLOR_CODES[color] ?? '?';
    return `${prefix}${colorCode}${size}`;
}

function formatStarType(starType: number, color: number, size: number): string {
    const code = formatStarCode(starType, color, size);
    const typeLabel = STAR_TYPE_LABELS[starType] ?? `Type ${starType}`;
    const colorLabel = STAR_COLOR_LABELS[color] ?? `Color ${color}`;
    return `${code} · ${typeLabel}, ${colorLabel}`;
}

function formatGases(gases: WorldPlanetGas[]): string {
    if (gases.length === 0) {
        return 'None';
    }
    return gases.map((g) => `${GAS_LABELS[g.gas] ?? `G${g.gas}`} ${g.percent}%`).join(', ');
}

export default function Galaxy({ game, summary, systems, suggestedSeed }: GamesGalaxyProps) {
    const locked = summary.state === 'committed' || summary.state === 'launched';
    const badge = stateMeta(summary.state);

    const form = useForm({
        seed: game.seed ?? suggestedSeed,
        galaxy_radius: game.galaxy_radius || 20,
        star_count: game.star_count || 90,
        species_capacity: game.species_capacity || 15,
        species_radius: game.species_radius || 6,
        less_crowded: false,
    });

    useEffect(() => {
        form.setData((prev) => ({
            ...prev,
            seed: game.seed ?? prev.seed,
            galaxy_radius: game.galaxy_radius || prev.galaxy_radius,
            star_count: game.star_count || prev.star_count,
            species_capacity: game.species_capacity || prev.species_capacity,
            species_radius: game.species_radius || prev.species_radius,
        }));
    }, [game.seed, game.galaxy_radius, game.star_count, game.species_capacity, game.species_radius]);

    const [projection, setProjection] = useState<Projection>('xy');
    const [showHomes, setShowHomes] = useState(true);
    const [showPotentialHomes, setShowPotentialHomes] = useState(false);
    const [showWormholes, setShowWormholes] = useState(true);
    const [showGrid, setShowGrid] = useState(true);

    const hasPotentialHomes = useMemo(
        () => systems.some((sys) => sys.home_system !== 0 && !sys.claimed_home),
        [systems],
    );
    const [selectedKey, setSelectedKey] = useState<string | null>(systems.length > 0 ? systemKey(systems[0]) : null);
    const [commitOpen, setCommitOpen] = useState(false);
    const [resetOpen, setResetOpen] = useState(false);
    const [committing, setCommitting] = useState(false);
    const [resetting, setResetting] = useState(false);

    const selectedSystem = useMemo(() => {
        if (systems.length === 0) {
            return null;
        }
        if (selectedKey) {
            const match = systems.find((s) => systemKey(s) === selectedKey);
            if (match) {
                return match;
            }
        }
        return systems[0];
    }, [systems, selectedKey]);

    const selectedIndex = selectedSystem ? systems.findIndex((s) => systemKey(s) === systemKey(selectedSystem)) : -1;

    const mapCoords = useMemo(() => {
        const width = 760;
        const height = 440;
        const padX = 48;
        const padY = 36;
        const spanX = width - padX * 2;
        const spanY = height - padY * 2;

        const radius = summary.world_galaxy?.radius || game.galaxy_radius || 20;
        const maxVal = Math.max(radius * 2 - 1, 1);

        const toSvg = (u: number, v: number): [number, number] => {
            const cx = padX + (u / maxVal) * spanX;
            const cy = height - padY - (v / maxVal) * spanY;
            return [cx, cy];
        };

        return { width, height, toSvg };
    }, [summary.world_galaxy, game.galaxy_radius]);

    const handleGenerate = (e: FormEvent) => {
        e.preventDefault();
        form.post(`/games/${game.id}/galaxy`, {
            preserveScroll: true,
        });
    };

    const handleRegenerateWithNewSeed = () => {
        const nextSeed = generateClientSeed();
        form.setData('seed', nextSeed);
        router.post(
            `/games/${game.id}/galaxy`,
            {
                ...form.data,
                seed: nextSeed,
            },
            { preserveScroll: true },
        );
    };

    const handleCommit = () => {
        setCommitting(true);
        router.post(
            `/games/${game.id}/galaxy/commit`,
            {},
            {
                preserveScroll: true,
                onFinish: () => {
                    setCommitting(false);
                    setCommitOpen(false);
                },
            },
        );
    };

    const handleReset = () => {
        setResetting(true);
        router.delete(`/games/${game.id}/galaxy`, {
            preserveScroll: true,
            onFinish: () => {
                setResetting(false);
                setResetOpen(false);
            },
        });
    };

    const applyPreset = (preset: GalaxyPreset) => {
        if (locked) {
            return;
        }
        const maxSpeciesRadius = Math.max(1, Math.floor(preset.radius / 2));
        form.setData({
            ...form.data,
            galaxy_radius: preset.radius,
            star_count: preset.stars,
            species_capacity: preset.species,
            species_radius: Math.min(form.data.species_radius || 6, maxSpeciesRadius),
        });
    };

    const applySuggestion = () => {
        if (locked) {
            return;
        }
        const suggested = suggestGalaxy(form.data.species_capacity || 15, form.data.less_crowded);
        const maxSpeciesRadius = Math.max(1, Math.floor(suggested.radius / 2));
        form.setData({
            ...form.data,
            star_count: suggested.stars,
            galaxy_radius: suggested.radius,
            species_radius: Math.min(form.data.species_radius || 6, maxSpeciesRadius),
        });
    };

    const steps = [
        {
            number: 1,
            title: 'Configure parameters',
            detail: 'Set seed, radius, star count, and species capacity.',
            done: summary.state !== 'unconfigured',
            active: summary.state === 'unconfigured' || summary.state === 'configured',
        },
        {
            number: 2,
            title: 'Preview & inspect',
            detail: 'Review star distribution, templates, and wormholes.',
            done: summary.state === 'committed' || summary.state === 'launched',
            active: summary.state === 'preview',
        },
        {
            number: 3,
            title: 'Commit galaxy',
            detail: 'Lock Turn 0 star map before placing species and launching.',
            done: summary.state === 'committed' || summary.state === 'launched',
            active: false,
        },
    ];

    const galaxyError = (form.errors as Record<string, string | undefined>).galaxy;

    return (
        <AppLayout>
            <Head title={`Create Galaxy · ${game.name}`} />

            <div className="flex flex-wrap items-start justify-between gap-4">
                <div>
                    <p className="text-xs/6 font-medium text-zinc-500 dark:text-zinc-400">
                        Games / {game.name} / Galaxy
                    </p>
                    <div className="mt-1 flex flex-wrap items-center gap-3">
                        <Heading>Create Galaxy</Heading>
                        <Badge color={badge.color}>{badge.label}</Badge>
                    </div>
                    <Text className="mt-1">
                        Turn 0 · Configure generation parameters, inspect the star map, and commit the galaxy before
                        assigning species.
                    </Text>
                </div>

                <div className="flex flex-wrap items-center gap-2">
                    {locked && (
                        <Button href={`/games/${game.id}/species`} color="dark/zinc">
                            Manage species
                        </Button>
                    )}
                    {summary.template_count > 0 && (
                        <Button href={`/games/${game.id}/galaxy/templates`} outline>
                            <GlobeAltIcon />
                            {locked ? 'Review home templates' : 'Manage home templates'}
                        </Button>
                    )}
                    <Button href={`/games/${game.id}`} outline>
                        <ArrowLeftIcon />
                        Back to game
                    </Button>
                </div>
            </div>

            <ol className="mt-8 grid gap-4 sm:grid-cols-3">
                {steps.map((step) => (
                    <li
                        key={step.number}
                        className={
                            step.active
                                ? 'rounded-xl border border-zinc-950/20 bg-white p-4 shadow-xs dark:border-white/25 dark:bg-zinc-900'
                                : 'rounded-xl border border-zinc-950/10 bg-zinc-50/70 p-4 dark:border-white/10 dark:bg-zinc-900/50'
                        }
                    >
                        <div className="flex items-center gap-2.5">
                            {step.done ? (
                                <CheckCircleIcon className="size-5 shrink-0 text-emerald-600 dark:text-emerald-400" />
                            ) : (
                                <span
                                    className={
                                        step.active
                                            ? 'flex size-5 shrink-0 items-center justify-center rounded-full bg-zinc-900 text-xs font-semibold text-white dark:bg-white dark:text-zinc-900'
                                            : 'flex size-5 shrink-0 items-center justify-center rounded-full border border-zinc-300 text-xs font-medium text-zinc-500 dark:border-zinc-700 dark:text-zinc-400'
                                    }
                                >
                                    {step.number}
                                </span>
                            )}
                            <span className="text-sm font-semibold text-zinc-950 dark:text-white">{step.title}</span>
                        </div>
                        <p className="mt-1.5 text-xs/5 text-zinc-600 dark:text-zinc-400">{step.detail}</p>
                    </li>
                ))}
            </ol>

            {galaxyError && (
                <div className="mt-6 rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800 dark:border-red-500/30 dark:bg-red-500/10 dark:text-red-200">
                    {galaxyError}
                </div>
            )}

            <section className="mt-8 rounded-xl border border-zinc-950/10 bg-white p-6 shadow-xs dark:border-white/10 dark:bg-zinc-900">
                <div className="flex flex-wrap items-start justify-between gap-4">
                    <div>
                        <Subheading>Generation parameters</Subheading>
                        <Text className="mt-1">
                            {locked
                                ? 'Galaxy parameters are locked because this galaxy has been committed.'
                                : 'Choose a deterministic seed and galaxy scale, then generate a Turn 0 preview.'}
                        </Text>
                    </div>

                    {!locked && (
                        <div className="flex flex-wrap items-center gap-2">
                            <span className="text-xs font-medium text-zinc-500 dark:text-zinc-400">Presets:</span>
                            {PRESETS.map((preset) => (
                                <Button
                                    key={preset.name}
                                    type="button"
                                    outline
                                    onClick={() => applyPreset(preset)}
                                    title={preset.description}
                                >
                                    {preset.name}
                                </Button>
                            ))}
                        </div>
                    )}
                </div>

                <Divider className="my-6" soft />

                <form onSubmit={handleGenerate}>
                    <Fieldset disabled={locked || form.processing}>
                        <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-5">
                            <Field>
                                <Label>Random seed</Label>
                                <Description>Non-zero integer seed for reproducible PCG generation.</Description>
                                <div data-slot="control" className="mt-3 flex items-center gap-2">
                                    <Input
                                        name="seed"
                                        type="text"
                                        inputMode="numeric"
                                        value={form.data.seed}
                                        onChange={(e) => form.setData('seed', e.target.value)}
                                        invalid={Boolean(form.errors.seed)}
                                        required
                                    />
                                    {!locked && (
                                        <Button
                                            type="button"
                                            outline
                                            onClick={() => form.setData('seed', generateClientSeed())}
                                            title="Generate random seed"
                                            aria-label="Generate random seed"
                                        >
                                            <ArrowPathIcon />
                                        </Button>
                                    )}
                                </div>
                                {form.errors.seed && <ErrorMessage>{form.errors.seed}</ErrorMessage>}
                            </Field>

                            <Field>
                                <Label>Species capacity</Label>
                                <Description>Species slots to create (1–100).</Description>
                                <Input
                                    name="species_capacity"
                                    type="number"
                                    min={1}
                                    max={100}
                                    value={form.data.species_capacity}
                                    onChange={(e) => form.setData('species_capacity', Number(e.target.value))}
                                    invalid={Boolean(form.errors.species_capacity)}
                                    required
                                />
                                {form.errors.species_capacity && (
                                    <ErrorMessage>{form.errors.species_capacity}</ErrorMessage>
                                )}
                            </Field>

                            <Field>
                                <Label>Min home distance</Label>
                                <Description>
                                    Minimum parsecs between home systems (1–
                                    {Math.max(1, Math.floor((form.data.galaxy_radius || 20) / 2))}).
                                </Description>
                                <Input
                                    name="species_radius"
                                    type="number"
                                    min={1}
                                    max={Math.max(1, Math.floor((form.data.galaxy_radius || 20) / 2))}
                                    value={form.data.species_radius}
                                    onChange={(e) => form.setData('species_radius', Number(e.target.value))}
                                    invalid={Boolean(form.errors.species_radius)}
                                    required
                                />
                                {form.errors.species_radius && (
                                    <ErrorMessage>{form.errors.species_radius}</ErrorMessage>
                                )}
                            </Field>

                            <Field>
                                <Label>Number of stars</Label>
                                <Description>Star systems to place (12–1000).</Description>
                                <Input
                                    name="star_count"
                                    type="number"
                                    min={12}
                                    max={1000}
                                    value={form.data.star_count}
                                    onChange={(e) => form.setData('star_count', Number(e.target.value))}
                                    invalid={Boolean(form.errors.star_count)}
                                    required
                                />
                                {form.errors.star_count && <ErrorMessage>{form.errors.star_count}</ErrorMessage>}
                            </Field>

                            <Field>
                                <Label>Galaxy radius</Label>
                                <Description>Parsecs from center (6–50).</Description>
                                <Input
                                    name="galaxy_radius"
                                    type="number"
                                    min={6}
                                    max={50}
                                    value={form.data.galaxy_radius}
                                    onChange={(e) => form.setData('galaxy_radius', Number(e.target.value))}
                                    invalid={Boolean(form.errors.galaxy_radius)}
                                    required
                                />
                                {form.errors.galaxy_radius && <ErrorMessage>{form.errors.galaxy_radius}</ErrorMessage>}
                            </Field>
                        </div>

                        {!locked && (
                            <div className="mt-5 flex flex-wrap items-center gap-4">
                                <CheckboxField>
                                    <Checkbox
                                        checked={form.data.less_crowded}
                                        onChange={(checked) => form.setData('less_crowded', checked)}
                                    />
                                    <Label>Less crowded (50% more stars when suggesting)</Label>
                                </CheckboxField>
                                <Button type="button" outline onClick={applySuggestion}>
                                    Suggest stars &amp; radius
                                </Button>
                            </div>
                        )}
                    </Fieldset>

                    <div className="mt-6 flex flex-wrap items-center justify-between gap-3">
                        <div className="flex flex-wrap items-center gap-3">
                            {!locked && (
                                <Button type="submit" color="dark/zinc" disabled={form.processing}>
                                    <SparklesIcon />
                                    {form.processing
                                        ? 'Generating...'
                                        : summary.system_count > 0
                                          ? 'Regenerate preview'
                                          : 'Generate preview'}
                                </Button>
                            )}

                            {!locked && summary.system_count > 0 && (
                                <Button
                                    type="button"
                                    outline
                                    disabled={form.processing}
                                    onClick={handleRegenerateWithNewSeed}
                                >
                                    <ArrowPathIcon />
                                    New seed
                                </Button>
                            )}

                            {!locked && (
                                <Button
                                    type="button"
                                    color="emerald"
                                    disabled={summary.system_count === 0 || committing}
                                    onClick={() => setCommitOpen(true)}
                                >
                                    <LockClosedIcon />
                                    Commit galaxy
                                </Button>
                            )}

                            {locked && (
                                <span className="inline-flex items-center gap-1.5 text-sm font-medium text-emerald-700 dark:text-emerald-400">
                                    <LockClosedIcon className="size-4" />
                                    Committed for Turn 0 · Seed <span className="font-mono">{game.seed}</span>
                                </span>
                            )}
                        </div>

                        {!locked && (summary.system_count > 0 || game.seed) && (
                            <Button type="button" plain onClick={() => setResetOpen(true)} disabled={resetting}>
                                <TrashIcon />
                                Reset preview
                            </Button>
                        )}
                    </div>
                </form>
            </section>

            <div className="mt-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                <div className="rounded-xl border border-zinc-950/10 bg-white p-5 shadow-xs dark:border-white/10 dark:bg-zinc-900">
                    <div className="text-sm/6 font-medium text-zinc-500 dark:text-zinc-400">Star Systems</div>
                    <div className="mt-1 text-2xl/8 font-semibold tracking-tight text-zinc-950 dark:text-white">
                        {summary.system_count}
                    </div>
                    <div className="mt-1 text-xs text-zinc-500 dark:text-zinc-400">
                        Radius {summary.world_galaxy?.radius ?? game.galaxy_radius} parsecs · Seed{' '}
                        <span className="font-mono">{game.seed ?? '—'}</span>
                    </div>
                </div>

                <div className="rounded-xl border border-zinc-950/10 bg-white p-5 shadow-xs dark:border-white/10 dark:bg-zinc-900">
                    <div className="text-sm/6 font-medium text-zinc-500 dark:text-zinc-400">Planets</div>
                    <div className="mt-1 text-2xl/8 font-semibold tracking-tight text-zinc-950 dark:text-white">
                        {summary.planet_count}
                    </div>
                    <div className="mt-1 text-xs text-zinc-500 dark:text-zinc-400">
                        {summary.system_count > 0
                            ? `${(summary.planet_count / summary.system_count).toFixed(1)} avg per system`
                            : 'No planets generated yet'}
                    </div>
                </div>

                <div className="rounded-xl border border-zinc-950/10 bg-white p-5 shadow-xs dark:border-white/10 dark:bg-zinc-900">
                    <div className="text-sm/6 font-medium text-zinc-500 dark:text-zinc-400">Home Templates</div>
                    <div className="mt-1 text-2xl/8 font-semibold tracking-tight text-zinc-950 dark:text-white">
                        {summary.template_count} / 7
                    </div>
                    <div className="mt-1 text-xs text-zinc-500 dark:text-zinc-400">
                        Capacity {game.species_capacity} species · 3–9 planet templates
                    </div>
                </div>

                <div className="rounded-xl border border-zinc-950/10 bg-white p-5 shadow-xs dark:border-white/10 dark:bg-zinc-900">
                    <div className="text-sm/6 font-medium text-zinc-500 dark:text-zinc-400">Wormhole Ends</div>
                    <div className="mt-1 text-2xl/8 font-semibold tracking-tight text-zinc-950 dark:text-white">
                        {summary.wormhole_count}
                    </div>
                    <div className="mt-1 text-xs text-zinc-500 dark:text-zinc-400">
                        {summary.wormhole_count / 2} natural wormhole pairs
                    </div>
                </div>
            </div>

            <div className="mt-8 grid gap-6 lg:grid-cols-3">
                <section className="rounded-xl border border-zinc-950/10 bg-white p-6 shadow-xs lg:col-span-2 dark:border-white/10 dark:bg-zinc-900">
                    <div className="flex flex-wrap items-center justify-between gap-4">
                        <div>
                            <Subheading>Galactic map preview</Subheading>
                            <Text className="mt-0.5">
                                {projection.toUpperCase()} projection · Select any star to inspect its system.
                            </Text>
                        </div>

                        <div className="flex items-center gap-1.5">
                            {(['xy', 'xz', 'yz'] as const).map((plane) =>
                                projection === plane ? (
                                    <Button
                                        key={plane}
                                        type="button"
                                        color="dark/zinc"
                                        onClick={() => setProjection(plane)}
                                    >
                                        {plane.toUpperCase()}
                                    </Button>
                                ) : (
                                    <Button key={plane} type="button" outline onClick={() => setProjection(plane)}>
                                        {plane.toUpperCase()}
                                    </Button>
                                ),
                            )}
                        </div>
                    </div>

                    <div className="mt-4 overflow-hidden rounded-lg border border-slate-800 bg-slate-950">
                        {systems.length > 0 ? (
                            <svg
                                viewBox={`0 0 ${mapCoords.width} ${mapCoords.height}`}
                                className="block h-auto w-full select-none"
                                role="img"
                                aria-label="Galactic star map preview"
                            >
                                {showGrid &&
                                    Array.from({ length: 19 }, (_, idx) => (
                                        <line
                                            key={`v-${idx}`}
                                            x1={idx * 40}
                                            y1={0}
                                            x2={idx * 40}
                                            y2={mapCoords.height}
                                            stroke="#1e293b"
                                            strokeWidth={1}
                                        />
                                    ))}
                                {showGrid &&
                                    Array.from({ length: 11 }, (_, idx) => (
                                        <line
                                            key={`h-${idx}`}
                                            x1={0}
                                            y1={idx * 40}
                                            x2={mapCoords.width}
                                            y2={idx * 40}
                                            stroke="#1e293b"
                                            strokeWidth={1}
                                        />
                                    ))}

                                {showWormholes &&
                                    systems
                                        .filter((sys) => sys.worm_here !== 0)
                                        .map((sys) => {
                                            const [u1, v1] = projectCoord(sys, projection);
                                            const [u2, v2] = projectCoord(
                                                { x: sys.worm_x, y: sys.worm_y, z: sys.worm_z },
                                                projection,
                                            );
                                            const [x1, y1] = mapCoords.toSvg(u1, v1);
                                            const [x2, y2] = mapCoords.toSvg(u2, v2);
                                            return (
                                                <line
                                                    key={`worm-${systemKey(sys)}`}
                                                    x1={x1}
                                                    y1={y1}
                                                    x2={x2}
                                                    y2={y2}
                                                    stroke="#a78bfa"
                                                    strokeOpacity={0.45}
                                                    strokeDasharray="4 4"
                                                    strokeWidth={1.25}
                                                />
                                            );
                                        })}

                                {systems.map((sys) => {
                                    const key = systemKey(sys);
                                    const [u, v] = projectCoord(sys, projection);
                                    const [cx, cy] = mapCoords.toSvg(u, v);
                                    const isClaimedHome = sys.home_system !== 0 && sys.claimed_home;
                                    const isPotentialHome = sys.home_system !== 0 && !sys.claimed_home;
                                    const isWormhole = sys.worm_here !== 0;
                                    const isSelected = selectedSystem ? systemKey(selectedSystem) === key : false;
                                    const fill =
                                        isClaimedHome && showHomes
                                            ? '#38bdf8'
                                            : isWormhole && showWormholes
                                              ? '#c084fc'
                                              : (STAR_COLOR_HEX[sys.color] ?? '#cbd5e1');
                                    const radius = isClaimedHome && showHomes ? 5 : 2.75;

                                    return (
                                        <g key={key} onClick={() => setSelectedKey(key)} className="cursor-pointer">
                                            <circle cx={cx} cy={cy} r={8} fill="transparent" />
                                            {isPotentialHome && showPotentialHomes && (
                                                <circle
                                                    cx={cx}
                                                    cy={cy}
                                                    r={7}
                                                    fill="none"
                                                    stroke="#34d399"
                                                    strokeWidth={1.5}
                                                />
                                            )}
                                            <circle cx={cx} cy={cy} r={radius} fill={fill}>
                                                <title>{`${formatStarCode(sys.star_type, sys.color, sys.size)} (${sys.x}, ${sys.y}, ${sys.z}) · ${sys.planets.length} planets${isPotentialHome ? ' · Potential home system' : isClaimedHome ? ' · Assigned home system' : ''}`}</title>
                                            </circle>
                                            {isSelected && (
                                                <>
                                                    <circle
                                                        cx={cx}
                                                        cy={cy}
                                                        r={10}
                                                        fill="none"
                                                        stroke="#38bdf8"
                                                        strokeWidth={1.75}
                                                    />
                                                    <text
                                                        x={Math.min(cx + 14, mapCoords.width - 110)}
                                                        y={Math.max(cy - 6, 18)}
                                                        fill="#7dd3fc"
                                                        fontSize={12}
                                                        fontFamily="ui-monospace, SFMono-Regular, monospace"
                                                    >
                                                        {`${formatStarCode(sys.star_type, sys.color, sys.size)} (${sys.x}, ${sys.y}, ${sys.z})`}
                                                    </text>
                                                </>
                                            )}
                                        </g>
                                    );
                                })}
                            </svg>
                        ) : (
                            <div className="flex min-h-80 flex-col items-center justify-center px-6 py-12 text-center">
                                <GlobeAltIcon className="size-10 text-slate-600" />
                                <p className="mt-3 text-sm font-semibold text-slate-200">
                                    No star systems generated yet
                                </p>
                                <p className="mt-1 max-w-md text-xs/5 text-slate-400">
                                    Set your seed, species capacity, star count, and radius above, then click Generate
                                    preview to populate Turn 0 stars, planets, wormholes, and home system templates.
                                </p>
                            </div>
                        )}
                    </div>

                    <div className="mt-4 flex flex-wrap items-center justify-between gap-4">
                        <div className="flex flex-wrap items-center gap-4 text-xs text-zinc-600 dark:text-zinc-400">
                            <span className="inline-flex items-center gap-1.5">
                                <span className="size-2.5 rounded-full bg-slate-300" />
                                Stars
                            </span>
                            <span className="inline-flex items-center gap-1.5">
                                <span className="size-2.5 rounded-full bg-sky-400" />
                                Home systems
                            </span>
                            <span className="inline-flex items-center gap-1.5">
                                <span className="size-2.5 rounded-full border-2 border-emerald-400" />
                                Potential home systems
                            </span>
                            <span className="inline-flex items-center gap-1.5">
                                <span className="size-2.5 rounded-full bg-purple-400" />
                                Wormholes
                            </span>
                        </div>

                        <div className="flex flex-wrap items-center gap-4">
                            <CheckboxField>
                                <Checkbox checked={showHomes} onChange={setShowHomes} />
                                <Label>Home systems</Label>
                            </CheckboxField>
                            <CheckboxField>
                                <Checkbox
                                    checked={showPotentialHomes && hasPotentialHomes}
                                    onChange={setShowPotentialHomes}
                                    disabled={!hasPotentialHomes}
                                />
                                <Label>Potential home systems</Label>
                            </CheckboxField>
                            <CheckboxField>
                                <Checkbox checked={showWormholes} onChange={setShowWormholes} />
                                <Label>Wormholes</Label>
                            </CheckboxField>
                            <CheckboxField>
                                <Checkbox checked={showGrid} onChange={setShowGrid} />
                                <Label>Grid</Label>
                            </CheckboxField>
                        </div>
                    </div>
                </section>

                <section className="rounded-xl border border-zinc-950/10 bg-white p-6 shadow-xs dark:border-white/10 dark:bg-zinc-900">
                    <div className="flex items-center justify-between gap-2">
                        <Subheading>System inspector</Subheading>
                        {systems.length > 1 && selectedIndex >= 0 && (
                            <div className="flex items-center gap-1">
                                <Button
                                    type="button"
                                    plain
                                    onClick={() =>
                                        setSelectedKey(
                                            systemKey(systems[(selectedIndex - 1 + systems.length) % systems.length]),
                                        )
                                    }
                                >
                                    Prev
                                </Button>
                                <Button
                                    type="button"
                                    plain
                                    onClick={() =>
                                        setSelectedKey(systemKey(systems[(selectedIndex + 1) % systems.length]))
                                    }
                                >
                                    Next
                                </Button>
                            </div>
                        )}
                    </div>

                    {selectedSystem ? (
                        <div className="mt-4">
                            <div className="flex flex-wrap items-center gap-2">
                                <span className="font-mono text-base font-semibold text-zinc-950 dark:text-white">
                                    ({selectedSystem.x}, {selectedSystem.y}, {selectedSystem.z})
                                </span>
                                <Badge color="zinc">
                                    {formatStarCode(
                                        selectedSystem.star_type,
                                        selectedSystem.color,
                                        selectedSystem.size,
                                    )}
                                </Badge>
                                {selectedSystem.home_system !== 0 && <Badge color="sky">Home system</Badge>}
                                {selectedSystem.worm_here !== 0 && <Badge color="purple">Wormhole</Badge>}
                            </div>

                            <DescriptionList className="mt-4">
                                <DescriptionTerm>Star class</DescriptionTerm>
                                <DescriptionDetails>
                                    {formatStarType(
                                        selectedSystem.star_type,
                                        selectedSystem.color,
                                        selectedSystem.size,
                                    )}
                                </DescriptionDetails>

                                <DescriptionTerm>Planets</DescriptionTerm>
                                <DescriptionDetails>{selectedSystem.planets.length}</DescriptionDetails>

                                {selectedSystem.worm_here !== 0 && (
                                    <>
                                        <DescriptionTerm>Wormhole exit</DescriptionTerm>
                                        <DescriptionDetails className="font-mono">
                                            ({selectedSystem.worm_x}, {selectedSystem.worm_y}, {selectedSystem.worm_z})
                                        </DescriptionDetails>
                                    </>
                                )}
                            </DescriptionList>

                            {selectedSystem.planets.length > 0 && (
                                <div className="mt-6">
                                    <h3 className="text-xs font-semibold tracking-wider text-zinc-500 uppercase dark:text-zinc-400">
                                        Orbiting planets
                                    </h3>
                                    <div className="mt-2 divide-y divide-zinc-950/5 rounded-lg border border-zinc-950/10 text-xs dark:divide-white/5 dark:border-white/10">
                                        {selectedSystem.planets.map((planet) => (
                                            <div key={planet.orbit} className="px-3 py-2">
                                                <div className="flex items-center justify-between gap-2">
                                                    <div>
                                                        <span className="font-semibold text-zinc-950 dark:text-white">
                                                            Orbit {planet.orbit}
                                                        </span>
                                                        <span className="ml-2 text-zinc-500 dark:text-zinc-400">
                                                            TC {planet.temperature_class} · PC {planet.pressure_class}
                                                        </span>
                                                    </div>
                                                    <div className="font-mono text-zinc-600 dark:text-zinc-300">
                                                        D{planet.diameter} · MD{' '}
                                                        {(planet.mining_difficulty / 100).toFixed(2)}
                                                    </div>
                                                </div>
                                                <div className="mt-0.5 text-[11px] text-zinc-500 dark:text-zinc-400">
                                                    Gases: {formatGases(planet.gases)}
                                                </div>
                                            </div>
                                        ))}
                                    </div>
                                </div>
                            )}
                        </div>
                    ) : (
                        <Text className="mt-4">
                            Select a star on the galactic map once systems have been generated to inspect its star
                            class, wormhole links, and orbiting planets.
                        </Text>
                    )}
                </section>
            </div>

            {systems.length > 0 && (
                <section className="mt-8 rounded-xl border border-zinc-950/10 bg-white p-6 shadow-xs dark:border-white/10 dark:bg-zinc-900">
                    <Subheading>Star distribution</Subheading>
                    <Text className="mt-0.5">Breakdown of generated systems by stellar type and spectral color.</Text>

                    <div className="mt-5 grid gap-6 sm:grid-cols-2">
                        <div>
                            <h3 className="text-xs font-semibold tracking-wider text-zinc-500 uppercase dark:text-zinc-400">
                                By star type
                            </h3>
                            <div className="mt-3 grid grid-cols-2 gap-3">
                                {[1, 2, 3, 4].map((starType) => (
                                    <div
                                        key={starType}
                                        className="flex items-center justify-between rounded-lg border border-zinc-950/10 px-3 py-2 text-sm dark:border-white/10"
                                    >
                                        <span className="text-zinc-600 dark:text-zinc-400">
                                            {STAR_TYPE_LABELS[starType]}
                                        </span>
                                        <span className="font-mono font-semibold text-zinc-950 dark:text-white">
                                            {summary.star_type_counts[String(starType)] ?? 0}
                                        </span>
                                    </div>
                                ))}
                            </div>
                        </div>

                        <div>
                            <h3 className="text-xs font-semibold tracking-wider text-zinc-500 uppercase dark:text-zinc-400">
                                By spectral color
                            </h3>
                            <div className="mt-3 grid grid-cols-4 gap-2 sm:grid-cols-7">
                                {[1, 2, 3, 4, 5, 6, 7].map((color) => (
                                    <div
                                        key={color}
                                        className="flex flex-col items-center rounded-lg border border-zinc-950/10 px-2 py-2 text-center dark:border-white/10"
                                    >
                                        <span
                                            className="size-2.5 rounded-full"
                                            style={{ backgroundColor: STAR_COLOR_HEX[color] }}
                                        />
                                        <span className="mt-1 text-xs font-semibold text-zinc-700 dark:text-zinc-300">
                                            {STAR_COLOR_CODES[color]}
                                        </span>
                                        <span className="font-mono text-xs text-zinc-500 dark:text-zinc-400">
                                            {summary.star_color_counts[String(color)] ?? 0}
                                        </span>
                                    </div>
                                ))}
                            </div>
                        </div>
                    </div>
                </section>
            )}

            <Dialog open={commitOpen} onClose={() => setCommitOpen(false)}>
                <DialogTitle>Commit galaxy for Turn 0?</DialogTitle>
                <DialogDescription>
                    Committing locks the star map and generation parameters (seed{' '}
                    <span className="font-mono">{game.seed}</span>, {summary.system_count} star systems) so you can
                    begin initializing player species. You will not be able to regenerate the galaxy after committing.
                </DialogDescription>
                <DialogActions>
                    <Button plain onClick={() => setCommitOpen(false)}>
                        Cancel
                    </Button>
                    <Button color="emerald" onClick={handleCommit} disabled={committing}>
                        {committing ? 'Committing...' : 'Commit galaxy'}
                    </Button>
                </DialogActions>
            </Dialog>

            <Dialog open={resetOpen} onClose={() => setResetOpen(false)}>
                <DialogTitle>Reset galaxy preview?</DialogTitle>
                <DialogDescription>
                    This clears all Turn 0 star systems, planets, templates, and the current seed so you can start over
                    with fresh parameters.
                </DialogDescription>
                <DialogActions>
                    <Button plain onClick={() => setResetOpen(false)}>
                        Cancel
                    </Button>
                    <Button color="red" onClick={handleReset} disabled={resetting}>
                        {resetting ? 'Resetting...' : 'Reset preview'}
                    </Button>
                </DialogActions>
            </Dialog>
        </AppLayout>
    );
}
