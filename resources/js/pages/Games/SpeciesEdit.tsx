import { ArrowLeftIcon } from '@heroicons/react/16/solid';
import { Head, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { DescriptionDetails, DescriptionList, DescriptionTerm } from '@/components/catalyst/description-list';
import { Divider } from '@/components/catalyst/divider';
import { Description, ErrorMessage, Field, Fieldset, Label } from '@/components/catalyst/fieldset';
import { Heading, Subheading } from '@/components/catalyst/heading';
import { Input } from '@/components/catalyst/input';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';
import type { GalaxySystemView, Game, SpeciesRosterItem, WorldPlanetGas } from '@/types';

type GamesSpeciesEditProps = {
    game: Game;
    species: SpeciesRosterItem;
    homeSystem: GalaxySystemView | null;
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

export default function SpeciesEdit({ game, species, homeSystem }: GamesSpeciesEditProps) {
    const form = useForm({
        name: species.name,
        govt_name: species.govt_name,
        govt_type: species.govt_type,
        homeworld_name: species.homeworld_name,
        ml: species.techs.ml,
        gv: species.techs.gv,
        ls: species.techs.ls,
        bi: species.techs.bi,
    });

    const allocated = (form.data.ml || 0) + (form.data.gv || 0) + (form.data.ls || 0) + (form.data.bi || 0);
    const remaining = 15 - allocated;

    const handleSubmit = (e: FormEvent) => {
        e.preventDefault();
        form.patch(`/games/${game.id}/species/${species.id}`, {
            preserveScroll: true,
        });
    };

    return (
        <AppLayout>
            <Head title={`Configure Species · ${game.name}`} />

            <div className="flex flex-wrap items-start justify-between gap-4">
                <div>
                    <p className="text-xs/6 font-medium text-zinc-500 dark:text-zinc-400">
                        Games / {game.name} / Species #{species.species_no}
                    </p>
                    <Heading className="mt-1">Configure Your Species</Heading>
                    <Text className="mt-1">
                        Customize your species identity, homeworld name, and starting tech levels before the game
                        launches. Homeworld location, atmosphere, and starting economy are fixed by the galaxy setup.
                    </Text>
                </div>

                <Button outline href={`/games/${game.id}`}>
                    <ArrowLeftIcon />
                    Back to Game
                </Button>
            </div>

            <div className="mt-6 grid gap-6 lg:grid-cols-3">
                <section className="rounded-xl border border-zinc-200 bg-white p-6 lg:col-span-2 dark:border-white/10 dark:bg-zinc-900">
                    <Subheading>Editable Species Configuration</Subheading>
                    <Divider className="my-5" soft />

                    <form onSubmit={handleSubmit}>
                        <Fieldset disabled={form.processing}>
                            <div className="grid gap-5 sm:grid-cols-2">
                                <Field>
                                    <Label>Species name</Label>
                                    <Description>5–31 characters, unique in this game.</Description>
                                    <Input
                                        name="name"
                                        value={form.data.name}
                                        onChange={(e) => form.setData('name', e.target.value)}
                                        invalid={Boolean(form.errors.name)}
                                        required
                                    />
                                    {form.errors.name && <ErrorMessage>{form.errors.name}</ErrorMessage>}
                                </Field>

                                <Field>
                                    <Label>Homeworld name</Label>
                                    <Description>5–31 characters.</Description>
                                    <Input
                                        name="homeworld_name"
                                        value={form.data.homeworld_name}
                                        onChange={(e) => form.setData('homeworld_name', e.target.value)}
                                        invalid={Boolean(form.errors.homeworld_name)}
                                        required
                                    />
                                    {form.errors.homeworld_name && (
                                        <ErrorMessage>{form.errors.homeworld_name}</ErrorMessage>
                                    )}
                                </Field>

                                <Field>
                                    <Label>Government name</Label>
                                    <Description>5–31 characters.</Description>
                                    <Input
                                        name="govt_name"
                                        value={form.data.govt_name}
                                        onChange={(e) => form.setData('govt_name', e.target.value)}
                                        invalid={Boolean(form.errors.govt_name)}
                                        required
                                    />
                                    {form.errors.govt_name && <ErrorMessage>{form.errors.govt_name}</ErrorMessage>}
                                </Field>

                                <Field>
                                    <Label>Government type</Label>
                                    <Description>5–31 characters (e.g., Federal Republic).</Description>
                                    <Input
                                        name="govt_type"
                                        value={form.data.govt_type}
                                        onChange={(e) => form.setData('govt_type', e.target.value)}
                                        invalid={Boolean(form.errors.govt_type)}
                                        required
                                    />
                                    {form.errors.govt_type && <ErrorMessage>{form.errors.govt_type}</ErrorMessage>}
                                </Field>
                            </div>

                            <Divider className="my-6" soft />

                            <div className="flex flex-wrap items-center justify-between gap-2">
                                <div>
                                    <Subheading>Starting Tech Levels</Subheading>
                                    <Text className="mt-1">
                                        MI ({species.techs.mi}) and MA ({species.techs.ma}) are fixed at start. Allocate
                                        up to 15 points across ML, GV, LS, and BI.
                                    </Text>
                                </div>
                                <Badge color={remaining < 0 ? 'red' : remaining === 0 ? 'emerald' : 'zinc'}>
                                    {allocated} / 15 allocated
                                </Badge>
                            </div>

                            <div className="mt-4 grid gap-4 sm:grid-cols-4">
                                <Field>
                                    <Label>ML (Military)</Label>
                                    <Input
                                        name="ml"
                                        type="number"
                                        min={0}
                                        max={15}
                                        value={form.data.ml}
                                        onChange={(e) => form.setData('ml', Number(e.target.value))}
                                        invalid={Boolean(form.errors.ml)}
                                    />
                                    {form.errors.ml && <ErrorMessage>{form.errors.ml}</ErrorMessage>}
                                </Field>

                                <Field>
                                    <Label>GV (Gravitics)</Label>
                                    <Input
                                        name="gv"
                                        type="number"
                                        min={0}
                                        max={15}
                                        value={form.data.gv}
                                        onChange={(e) => form.setData('gv', Number(e.target.value))}
                                        invalid={Boolean(form.errors.gv)}
                                    />
                                    {form.errors.gv && <ErrorMessage>{form.errors.gv}</ErrorMessage>}
                                </Field>

                                <Field>
                                    <Label>LS (Life Support)</Label>
                                    <Input
                                        name="ls"
                                        type="number"
                                        min={0}
                                        max={15}
                                        value={form.data.ls}
                                        onChange={(e) => form.setData('ls', Number(e.target.value))}
                                        invalid={Boolean(form.errors.ls)}
                                    />
                                    {form.errors.ls && <ErrorMessage>{form.errors.ls}</ErrorMessage>}
                                </Field>

                                <Field>
                                    <Label>BI (Biology)</Label>
                                    <Input
                                        name="bi"
                                        type="number"
                                        min={0}
                                        max={15}
                                        value={form.data.bi}
                                        onChange={(e) => form.setData('bi', Number(e.target.value))}
                                        invalid={Boolean(form.errors.bi)}
                                    />
                                    {form.errors.bi && <ErrorMessage>{form.errors.bi}</ErrorMessage>}
                                </Field>
                            </div>
                        </Fieldset>

                        <div className="mt-6">
                            <Button type="submit" color="dark/zinc" disabled={form.processing || remaining < 0}>
                                {form.processing ? 'Saving...' : 'Save Configuration'}
                            </Button>
                        </div>
                    </form>
                </section>

                <section className="rounded-xl border border-zinc-200 bg-white p-6 dark:border-white/10 dark:bg-zinc-900">
                    <Subheading>Assigned Homeworld (Read-only)</Subheading>
                    <Divider className="my-4" soft />

                    <DescriptionList>
                        <DescriptionTerm>Coordinates</DescriptionTerm>
                        <DescriptionDetails className="font-mono">
                            ({species.x}, {species.y}, {species.z}) · Orbit {species.pn}
                        </DescriptionDetails>

                        <DescriptionTerm>Required gas</DescriptionTerm>
                        <DescriptionDetails>
                            {GAS_LABELS[species.required_gas] ?? `G${species.required_gas}`} ({species.required_gas_min}
                            %–{species.required_gas_max}%)
                        </DescriptionDetails>

                        <DescriptionTerm>Neutral gases</DescriptionTerm>
                        <DescriptionDetails>{formatGasList(species.neutral_gases)}</DescriptionDetails>

                        <DescriptionTerm>Poisonous gases</DescriptionTerm>
                        <DescriptionDetails>{formatGasList(species.poison_gases)}</DescriptionDetails>

                        <DescriptionTerm>Starting economy</DescriptionTerm>
                        <DescriptionDetails>
                            MI Base {species.mi_base} · MA Base {species.ma_base}
                        </DescriptionDetails>

                        <DescriptionTerm>Starting facilities</DescriptionTerm>
                        <DescriptionDetails>
                            Pop {species.pop_units} · {species.shipyards} Shipyard
                        </DescriptionDetails>
                    </DescriptionList>
                </section>
            </div>

            {homeSystem && (
                <section className="mt-6 rounded-xl border border-zinc-200 bg-white p-6 dark:border-white/10 dark:bg-zinc-900">
                    <Subheading>
                        Home System ({homeSystem.x}, {homeSystem.y}, {homeSystem.z})
                    </Subheading>
                    <div className="mt-4">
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
                                {homeSystem.planets.map((p) => (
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
        </AppLayout>
    );
}
