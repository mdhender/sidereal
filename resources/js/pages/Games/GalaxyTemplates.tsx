import {
    ArrowLeftIcon,
    ArrowPathIcon,
    LockClosedIcon,
    PencilSquareIcon,
    PlusIcon,
    SparklesIcon,
    TrashIcon,
} from '@heroicons/react/16/solid';
import { Head, router, useForm } from '@inertiajs/react';
import { type FormEvent, useState } from 'react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Checkbox, CheckboxField } from '@/components/catalyst/checkbox';
import { Dialog, DialogActions, DialogBody, DialogDescription, DialogTitle } from '@/components/catalyst/dialog';
import { Divider } from '@/components/catalyst/divider';
import { ErrorMessage, Field, Fieldset, Label } from '@/components/catalyst/fieldset';
import { Heading, Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Select } from '@/components/catalyst/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';
import type { Game, HomeTemplateView, TemplatePlanetView, WorldTemplatePlanetGas } from '@/types';

type GalaxyTemplatesProps = {
    game: Game;
    templates: HomeTemplateView[];
    canEdit: boolean;
};

type GasRow = {
    gas: number;
    percent: number;
};

const GAS_OPTIONS: Array<{ code: number; label: string }> = [
    { code: 1, label: 'H₂ (Hydrogen)' },
    { code: 2, label: 'CH₄ (Methane)' },
    { code: 3, label: 'He (Helium)' },
    { code: 4, label: 'NH₃ (Ammonia)' },
    { code: 5, label: 'N₂ (Nitrogen)' },
    { code: 6, label: 'CO₂ (Carbon Dioxide)' },
    { code: 7, label: 'O₂ (Oxygen)' },
    { code: 8, label: 'HCl (Hydrogen Chloride)' },
    { code: 9, label: 'Cl₂ (Chlorine)' },
    { code: 10, label: 'F₂ (Fluorine)' },
    { code: 11, label: 'H₂O (Water Vapor)' },
    { code: 12, label: 'SO₂ (Sulfur Dioxide)' },
    { code: 13, label: 'H₂S (Hydrogen Sulfide)' },
];

const GAS_SHORT: Record<number, string> = {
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

function formatGases(gases: WorldTemplatePlanetGas[]): string {
    if (gases.length === 0) {
        return 'None';
    }
    return gases.map((g) => `${GAS_SHORT[g.gas] ?? `G${g.gas}`} ${g.percent}%`).join(', ');
}

function isBalancedPotential(potential: number): boolean {
    return potential > 53 && potential < 57;
}

export default function GalaxyTemplates({ game, templates, canEdit }: GalaxyTemplatesProps) {
    const [selectedCount, setSelectedCount] = useState<number>(templates[0]?.num_planets ?? 3);
    const [editingPlanet, setEditingPlanet] = useState<TemplatePlanetView | null>(null);
    const [regenerating, setRegenerating] = useState(false);

    const activeTemplate = templates.find((t) => t.num_planets === selectedCount) ?? templates[0] ?? null;

    const editForm = useForm<{
        temperature_class: number;
        pressure_class: number;
        diameter: number;
        gravity: number;
        mining_difficulty: number;
        econ_efficiency: number;
        is_home: boolean;
        gases: GasRow[];
    }>({
        temperature_class: 10,
        pressure_class: 10,
        diameter: 12,
        gravity: 100,
        mining_difficulty: 220,
        econ_efficiency: 100,
        is_home: false,
        gases: [],
    });

    const openEditDialog = (planet: TemplatePlanetView) => {
        editForm.clearErrors();
        editForm.setData({
            temperature_class: planet.temperature_class,
            pressure_class: planet.pressure_class,
            diameter: planet.diameter,
            gravity: planet.gravity,
            mining_difficulty: planet.mining_difficulty,
            econ_efficiency: planet.econ_efficiency,
            is_home: planet.special === 1,
            gases: planet.gases.map((g) => ({ gas: g.gas, percent: g.percent })),
        });
        setEditingPlanet(planet);
    };

    const handleSavePlanet = (e: FormEvent) => {
        e.preventDefault();
        if (!editingPlanet) {
            return;
        }
        editForm.patch(`/games/${game.id}/galaxy/templates/${editingPlanet.num_planets}/${editingPlanet.orbit}`, {
            preserveScroll: true,
            onSuccess: () => setEditingPlanet(null),
        });
    };

    const handleRegenerateTemplate = (numPlanets: number) => {
        setRegenerating(true);
        router.post(
            `/games/${game.id}/galaxy/templates/${numPlanets}/regenerate`,
            {},
            {
                preserveScroll: true,
                onFinish: () => setRegenerating(false),
            },
        );
    };

    const addGasSlot = () => {
        if (editForm.data.gases.length >= 4) {
            return;
        }
        const usedCodes = new Set(editForm.data.gases.map((g) => g.gas));
        const nextGas = GAS_OPTIONS.find((opt) => !usedCodes.has(opt.code))?.code ?? 5;
        const currentSum = editForm.data.gases.reduce((sum, g) => sum + g.percent, 0);
        const remaining = Math.max(1, 100 - currentSum);
        editForm.setData('gases', [...editForm.data.gases, { gas: nextGas, percent: remaining }]);
    };

    const updateGasSlot = (index: number, patch: Partial<GasRow>) => {
        const next = editForm.data.gases.map((row, i) => (i === index ? { ...row, ...patch } : row));
        editForm.setData('gases', next);
    };

    const removeGasSlot = (index: number) => {
        editForm.setData(
            'gases',
            editForm.data.gases.filter((_, i) => i !== index),
        );
    };

    const gasTotal = editForm.data.gases.reduce((sum, g) => sum + (Number.isFinite(g.percent) ? g.percent : 0), 0);

    return (
        <AppLayout>
            <Head title={`Home System Templates · ${game.name}`} />

            <div className="flex flex-wrap items-start justify-between gap-4">
                <div>
                    <p className="text-xs/6 font-medium text-zinc-500 dark:text-zinc-400">
                        Games / {game.name} / Galaxy / Home Templates
                    </p>
                    <div className="mt-1 flex flex-wrap items-center gap-3">
                        <Heading>Home System Templates</Heading>
                        {canEdit ? (
                            <Badge color="amber">Editable (pre-commit)</Badge>
                        ) : (
                            <Badge color="emerald">
                                <LockClosedIcon className="size-3.5" />
                                Read-only (committed)
                            </Badge>
                        )}
                    </div>
                    <Text className="mt-1">
                        Balanced home system templates for 3–9 planet star systems. Each species placed in a home system
                        receives a slightly varied copy of the matching template.
                    </Text>
                </div>

                <Button href={`/games/${game.id}/galaxy`} outline>
                    <ArrowLeftIcon />
                    Back to galaxy
                </Button>
            </div>

            {templates.length === 0 ? (
                <section className="mt-8 rounded-xl border border-dashed border-zinc-950/15 bg-zinc-50/70 p-10 text-center dark:border-white/15 dark:bg-zinc-900/50">
                    <SparklesIcon className="mx-auto size-8 text-zinc-400" />
                    <Subheading className="mt-3">No home system templates generated yet</Subheading>
                    <Text className="mx-auto mt-1 max-w-md">
                        Generate a galaxy preview first to create balanced home system templates for 3 through 9
                        planets.
                    </Text>
                    <div className="mt-5">
                        <Button href={`/games/${game.id}/galaxy`} color="dark/zinc">
                            Go to galaxy setup
                        </Button>
                    </div>
                </section>
            ) : (
                <>
                    <div className="mt-8 flex flex-wrap items-center gap-2">
                        {templates.map((tpl) => {
                            const selected = activeTemplate?.num_planets === tpl.num_planets;
                            const balanced = isBalancedPotential(tpl.potential);
                            return selected ? (
                                <Button
                                    key={tpl.num_planets}
                                    type="button"
                                    color="dark/zinc"
                                    onClick={() => setSelectedCount(tpl.num_planets)}
                                >
                                    {tpl.num_planets} planets
                                    <Badge color={balanced ? 'emerald' : 'amber'}>{tpl.potential}</Badge>
                                </Button>
                            ) : (
                                <Button
                                    key={tpl.num_planets}
                                    type="button"
                                    outline
                                    onClick={() => setSelectedCount(tpl.num_planets)}
                                >
                                    {tpl.num_planets} planets
                                    <Badge color={balanced ? 'emerald' : 'amber'}>{tpl.potential}</Badge>
                                </Button>
                            );
                        })}
                    </div>

                    {activeTemplate && (
                        <section className="mt-6 rounded-xl border border-zinc-950/10 bg-white p-6 shadow-xs dark:border-white/10 dark:bg-zinc-900">
                            <div className="flex flex-wrap items-start justify-between gap-4">
                                <div>
                                    <div className="flex flex-wrap items-center gap-2.5">
                                        <Subheading>{activeTemplate.num_planets}-Planet Template</Subheading>
                                        <Badge
                                            color={isBalancedPotential(activeTemplate.potential) ? 'emerald' : 'amber'}
                                        >
                                            Potential {activeTemplate.potential}
                                        </Badge>
                                    </div>
                                    <Text className="mt-1">
                                        {isBalancedPotential(activeTemplate.potential)
                                            ? 'Within the standard Far Horizons balance band (54–56).'
                                            : 'Outside the standard 54–56 balance band after manual edits.'}
                                    </Text>
                                </div>

                                {canEdit && (
                                    <Button
                                        type="button"
                                        outline
                                        disabled={regenerating}
                                        onClick={() => handleRegenerateTemplate(activeTemplate.num_planets)}
                                    >
                                        <ArrowPathIcon />
                                        {regenerating ? 'Regenerating...' : 'Regenerate template'}
                                    </Button>
                                )}
                            </div>

                            <Divider className="my-5" soft />

                            <Table dense>
                                <TableHead>
                                    <TableRow>
                                        <TableHeader>Orbit</TableHeader>
                                        <TableHeader>Temp (TC)</TableHeader>
                                        <TableHeader>Pressure (PC)</TableHeader>
                                        <TableHeader>Diameter</TableHeader>
                                        <TableHeader>Gravity</TableHeader>
                                        <TableHeader>Mining Diff</TableHeader>
                                        <TableHeader>Econ Eff</TableHeader>
                                        <TableHeader>Atmosphere</TableHeader>
                                        {canEdit && <TableHeader className="text-right">Action</TableHeader>}
                                    </TableRow>
                                </TableHead>
                                <TableBody>
                                    {activeTemplate.planets.map((planet) => (
                                        <TableRow key={planet.orbit}>
                                            <TableCell className="font-medium">
                                                <div className="flex items-center gap-2">
                                                    <span>Orbit {planet.orbit}</span>
                                                    {planet.special === 1 && <Badge color="sky">Home</Badge>}
                                                </div>
                                            </TableCell>
                                            <TableCell className="font-mono">{planet.temperature_class}</TableCell>
                                            <TableCell className="font-mono">{planet.pressure_class}</TableCell>
                                            <TableCell className="font-mono">{planet.diameter}</TableCell>
                                            <TableCell className="font-mono">
                                                {(planet.gravity / 100).toFixed(2)}g
                                            </TableCell>
                                            <TableCell className="font-mono">
                                                {(planet.mining_difficulty / 100).toFixed(2)}
                                            </TableCell>
                                            <TableCell className="font-mono">{planet.econ_efficiency}%</TableCell>
                                            <TableCell className="text-xs text-zinc-600 dark:text-zinc-300">
                                                {formatGases(planet.gases)}
                                            </TableCell>
                                            {canEdit && (
                                                <TableCell className="text-right">
                                                    <Button type="button" plain onClick={() => openEditDialog(planet)}>
                                                        <PencilSquareIcon />
                                                        Edit
                                                    </Button>
                                                </TableCell>
                                            )}
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </section>
                    )}
                </>
            )}

            <Dialog open={editingPlanet !== null} onClose={() => setEditingPlanet(null)} size="2xl">
                <DialogTitle>
                    {editingPlanet
                        ? `Edit ${editingPlanet.num_planets}-Planet Template · Orbit ${editingPlanet.orbit}`
                        : 'Edit Template Planet'}
                </DialogTitle>
                <DialogDescription>
                    Adjust planetary characteristics or atmospheric composition before committing the galaxy.
                </DialogDescription>

                <form onSubmit={handleSavePlanet}>
                    <DialogBody>
                        <Fieldset disabled={editForm.processing}>
                            <div className="grid gap-4 sm:grid-cols-3">
                                <Field>
                                    <Label>Temperature class (1–30)</Label>
                                    <Input
                                        type="number"
                                        min={1}
                                        max={30}
                                        value={editForm.data.temperature_class}
                                        onChange={(e) => editForm.setData('temperature_class', Number(e.target.value))}
                                        invalid={Boolean(editForm.errors.temperature_class)}
                                        required
                                    />
                                    {editForm.errors.temperature_class && (
                                        <ErrorMessage>{editForm.errors.temperature_class}</ErrorMessage>
                                    )}
                                </Field>

                                <Field>
                                    <Label>Pressure class (0–29)</Label>
                                    <Input
                                        type="number"
                                        min={0}
                                        max={29}
                                        value={editForm.data.pressure_class}
                                        onChange={(e) => editForm.setData('pressure_class', Number(e.target.value))}
                                        invalid={Boolean(editForm.errors.pressure_class)}
                                        required
                                    />
                                    {editForm.errors.pressure_class && (
                                        <ErrorMessage>{editForm.errors.pressure_class}</ErrorMessage>
                                    )}
                                </Field>

                                <Field>
                                    <Label>Diameter (×1000 km)</Label>
                                    <Input
                                        type="number"
                                        min={3}
                                        max={250}
                                        value={editForm.data.diameter}
                                        onChange={(e) => editForm.setData('diameter', Number(e.target.value))}
                                        invalid={Boolean(editForm.errors.diameter)}
                                        required
                                    />
                                    {editForm.errors.diameter && (
                                        <ErrorMessage>{editForm.errors.diameter}</ErrorMessage>
                                    )}
                                </Field>

                                <Field>
                                    <Label>Gravity (×100, Earth = 100)</Label>
                                    <Input
                                        type="number"
                                        min={1}
                                        max={2000}
                                        value={editForm.data.gravity}
                                        onChange={(e) => editForm.setData('gravity', Number(e.target.value))}
                                        invalid={Boolean(editForm.errors.gravity)}
                                        required
                                    />
                                    {editForm.errors.gravity && <ErrorMessage>{editForm.errors.gravity}</ErrorMessage>}
                                </Field>

                                <Field>
                                    <Label>Mining difficulty (×100)</Label>
                                    <Input
                                        type="number"
                                        min={1}
                                        max={2000}
                                        value={editForm.data.mining_difficulty}
                                        onChange={(e) => editForm.setData('mining_difficulty', Number(e.target.value))}
                                        invalid={Boolean(editForm.errors.mining_difficulty)}
                                        required
                                    />
                                    {editForm.errors.mining_difficulty && (
                                        <ErrorMessage>{editForm.errors.mining_difficulty}</ErrorMessage>
                                    )}
                                </Field>

                                <Field>
                                    <Label>Econ efficiency (%)</Label>
                                    <Input
                                        type="number"
                                        min={0}
                                        max={200}
                                        value={editForm.data.econ_efficiency}
                                        onChange={(e) => editForm.setData('econ_efficiency', Number(e.target.value))}
                                        invalid={Boolean(editForm.errors.econ_efficiency)}
                                        required
                                    />
                                    {editForm.errors.econ_efficiency && (
                                        <ErrorMessage>{editForm.errors.econ_efficiency}</ErrorMessage>
                                    )}
                                </Field>
                            </div>

                            <div className="mt-5">
                                <CheckboxField>
                                    <Checkbox
                                        checked={editForm.data.is_home}
                                        onChange={(checked) => editForm.setData('is_home', checked)}
                                    />
                                    <Label>Designate as home planet for this template</Label>
                                </CheckboxField>
                            </div>

                            {editForm.data.pressure_class > 0 && (
                                <div className="mt-6">
                                    <div className="flex items-center justify-between gap-2">
                                        <div>
                                            <span className="text-sm font-medium text-zinc-950 dark:text-white">
                                                Atmospheric gases
                                            </span>
                                            <span className="ml-2 text-xs text-zinc-500 dark:text-zinc-400">
                                                Total: {gasTotal}% {gasTotal === 100 ? '✓' : '(must equal 100%)'}
                                            </span>
                                        </div>
                                        {editForm.data.gases.length < 4 && (
                                            <Button type="button" outline onClick={addGasSlot}>
                                                <PlusIcon />
                                                Add gas
                                            </Button>
                                        )}
                                    </div>

                                    {editForm.data.gases.length > 0 && (
                                        <div className="mt-3 space-y-2">
                                            {editForm.data.gases.map((row, idx) => (
                                                <div key={idx} className="flex items-center gap-2">
                                                    <div className="flex-1">
                                                        <Select
                                                            value={row.gas}
                                                            onChange={(e) =>
                                                                updateGasSlot(idx, { gas: Number(e.target.value) })
                                                            }
                                                        >
                                                            {GAS_OPTIONS.map((opt) => (
                                                                <option key={opt.code} value={opt.code}>
                                                                    {opt.label}
                                                                </option>
                                                            ))}
                                                        </Select>
                                                    </div>
                                                    <div className="w-24">
                                                        <Input
                                                            type="number"
                                                            min={1}
                                                            max={100}
                                                            value={row.percent}
                                                            onChange={(e) =>
                                                                updateGasSlot(idx, { percent: Number(e.target.value) })
                                                            }
                                                            aria-label="Gas percentage"
                                                        />
                                                    </div>
                                                    <Button
                                                        type="button"
                                                        plain
                                                        onClick={() => removeGasSlot(idx)}
                                                        aria-label="Remove gas"
                                                    >
                                                        <TrashIcon />
                                                    </Button>
                                                </div>
                                            ))}
                                        </div>
                                    )}

                                    {editForm.errors.gases && (
                                        <p className="mt-2 text-xs text-red-600 dark:text-red-400">
                                            {editForm.errors.gases}
                                        </p>
                                    )}
                                </div>
                            )}
                        </Fieldset>
                    </DialogBody>

                    <DialogActions>
                        <Button type="button" plain onClick={() => setEditingPlanet(null)}>
                            Cancel
                        </Button>
                        <Button type="submit" color="dark/zinc" disabled={editForm.processing}>
                            {editForm.processing ? 'Saving...' : 'Save planet'}
                        </Button>
                    </DialogActions>
                </form>
            </Dialog>
        </AppLayout>
    );
}
