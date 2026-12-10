import { ArrowLeftIcon, ClipboardDocumentCheckIcon, ClipboardDocumentIcon } from '@heroicons/react/16/solid';
import { Head, router } from '@inertiajs/react';
import { useState } from 'react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { DescriptionDetails, DescriptionList, DescriptionTerm } from '@/components/catalyst/description-list';
import { Divider } from '@/components/catalyst/divider';
import { Heading, Subheading } from '@/components/catalyst/heading';
import { Select } from '@/components/catalyst/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Text } from '@/components/catalyst/text';
import { HelpPopover } from '@/components/HelpPopover';
import AppLayout from '@/layouts/AppLayout';
import type { Game, ReportSpeciesLink, TurnReport, TurnReportPlanetGas } from '@/types';

type TurnReportProps = {
    game: Game;
    report: TurnReport;
    canManage: boolean;
    speciesLinks: ReportSpeciesLink[];
    openOrderTurnNo?: number | null;
};

function formatAtmosphere(gases: TurnReportPlanetGas[]): string {
    if (gases.length === 0) {
        return 'No atmosphere';
    }
    return gases.map((g) => `${g.code}(${g.percent}%)`).join(', ');
}

function formatTenths(value: number): string {
    return (value / 10).toFixed(1);
}

function formatHundredths(value: number): string {
    return (value / 100).toFixed(2);
}

function formatTechDelta(delta: number): string {
    return delta >= 0 ? `+${delta}` : `${delta}`;
}

export default function TurnReportPage({ game, report, canManage, speciesLinks, openOrderTurnNo }: TurnReportProps) {
    const [viewMode, setViewMode] = useState<'structured' | 'legacy'>('structured');
    const [copied, setCopied] = useState(false);

    async function handleCopyLegacy() {
        try {
            await navigator.clipboard.writeText(report.legacy_text);
            setCopied(true);
            setTimeout(() => setCopied(false), 2000);
        } catch {
            setCopied(false);
        }
    }

    return (
        <AppLayout>
            <Head title={`Turn ${report.turn_no} Report · SP ${report.species.name} · ${game.name}`} />

            <div className="flex flex-wrap items-start justify-between gap-4">
                <div>
                    <p className="text-xs/6 font-medium text-zinc-500 dark:text-zinc-400">
                        Games / {game.name} / Turn {report.turn_no} Report
                    </p>
                    <div className="mt-1 flex flex-wrap items-center gap-3">
                        <Heading>SP {report.species.name}</Heading>
                        <Badge color={report.released_at ? 'emerald' : 'amber'}>
                            {report.released_at
                                ? `Turn ${report.turn_no} · Released`
                                : `Turn ${report.turn_no} · GM Review`}
                        </Badge>
                    </div>
                    <Text className="mt-1">
                        Species #{report.species.species_no} · {report.species.govt_name} ({report.species.govt_type})
                    </Text>
                </div>

                <div className="flex flex-wrap items-center gap-2">
                    {canManage && speciesLinks.length > 1 && (
                        <Select
                            aria-label="Switch species report"
                            value={String(report.species.species_id)}
                            onChange={(e) => {
                                router.visit(`/games/${game.id}/turns/${report.turn_no}/reports/${e.target.value}`);
                            }}
                            className="w-56"
                        >
                            {speciesLinks.map((sp) => (
                                <option key={sp.species_id} value={String(sp.species_id)}>
                                    #{sp.species_no} {sp.name}
                                    {sp.user_name ? ` (${sp.user_name})` : ''}
                                </option>
                            ))}
                        </Select>
                    )}

                    {openOrderTurnNo !== null && openOrderTurnNo !== undefined && (
                        <Button color="emerald" href={`/games/${game.id}/orders`}>
                            Enter Turn {openOrderTurnNo} Orders
                        </Button>
                    )}

                    <Button outline href={canManage ? `/games/${game.id}/turns` : `/games/${game.id}`}>
                        <ArrowLeftIcon />
                        {canManage ? 'Back to Turn Processing' : 'Back to Game'}
                    </Button>
                </div>
            </div>

            <div className="mt-6 flex flex-wrap items-center justify-between gap-3">
                <div className="inline-flex rounded-lg border border-zinc-200 bg-zinc-50 p-1 dark:border-zinc-800 dark:bg-zinc-900">
                    <button
                        type="button"
                        onClick={() => setViewMode('structured')}
                        className={`rounded-md px-3 py-1.5 text-sm font-medium transition ${
                            viewMode === 'structured'
                                ? 'bg-white text-zinc-900 shadow-xs dark:bg-zinc-800 dark:text-white'
                                : 'text-zinc-600 hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-white'
                        }`}
                    >
                        Turn Report
                    </button>
                    <button
                        type="button"
                        onClick={() => setViewMode('legacy')}
                        className={`rounded-md px-3 py-1.5 text-sm font-medium transition ${
                            viewMode === 'legacy'
                                ? 'bg-white text-zinc-900 shadow-xs dark:bg-zinc-800 dark:text-white'
                                : 'text-zinc-600 hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-white'
                        }`}
                    >
                        Legacy Text
                    </button>
                </div>

                {viewMode === 'legacy' && (
                    <Button outline type="button" onClick={handleCopyLegacy}>
                        {copied ? <ClipboardDocumentCheckIcon /> : <ClipboardDocumentIcon />}
                        {copied ? 'Copied' : 'Copy Legacy Report'}
                    </Button>
                )}
            </div>

            {viewMode === 'legacy' ? (
                <div className="mt-4 overflow-x-auto rounded-xl border border-zinc-200 bg-zinc-950 p-5 text-zinc-100 dark:border-zinc-800">
                    <pre className="font-mono text-xs/5 whitespace-pre">{report.legacy_text}</pre>
                </div>
            ) : (
                <div className="mt-6 space-y-6">
                    {report.event_log.trim().length > 0 && (
                        <section className="rounded-xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-zinc-900">
                            <Subheading>Turn Event Log</Subheading>
                            <div className="mt-3 overflow-x-auto rounded-lg border border-zinc-200 bg-zinc-50 p-4 dark:border-zinc-800 dark:bg-zinc-950">
                                <pre className="whitespace-pre-wrap font-mono text-xs/5 text-zinc-800 dark:text-zinc-200">
                                    {report.event_log.trim()}
                                </pre>
                            </div>
                        </section>
                    )}

                    <section className="rounded-xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-zinc-900">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                            <Subheading>Species Status · Start of Turn {report.turn_no}</Subheading>
                            <span className="text-xs font-medium text-zinc-500 dark:text-zinc-400">
                                Economic Units: {report.species.econ_units}
                            </span>
                        </div>

                        <div className="mt-4 grid gap-6 lg:grid-cols-2">
                            <DescriptionList>
                                <DescriptionTerm>Species Name</DescriptionTerm>
                                <DescriptionDetails>{report.species.name}</DescriptionDetails>

                                <DescriptionTerm>Government</DescriptionTerm>
                                <DescriptionDetails>
                                    {report.species.govt_name} · {report.species.govt_type}
                                </DescriptionDetails>

                                <DescriptionTerm>Atmospheric Requirement</DescriptionTerm>
                                <DescriptionDetails>
                                    {report.species.required_gas_min}%–{report.species.required_gas_max}%{' '}
                                    {report.species.required_gas_code}
                                </DescriptionDetails>

                                <DescriptionTerm>Neutral Gases</DescriptionTerm>
                                <DescriptionDetails>
                                    {report.species.neutral_gases.length > 0
                                        ? report.species.neutral_gases.join(', ')
                                        : 'None'}
                                </DescriptionDetails>

                                <DescriptionTerm>Poisonous Gases</DescriptionTerm>
                                <DescriptionDetails>
                                    {report.species.poison_gases.length > 0
                                        ? report.species.poison_gases.join(', ')
                                        : 'None'}
                                </DescriptionDetails>

                                <DescriptionTerm>Fleet Maintenance Cost</DescriptionTerm>
                                <DescriptionDetails>
                                    {report.species.fleet_cost} ({formatHundredths(report.species.fleet_percent_cost)}%
                                    of total production)
                                </DescriptionDetails>

                                <DescriptionTerm>Economic Units</DescriptionTerm>
                                <DescriptionDetails>{report.species.econ_units}</DescriptionDetails>
                            </DescriptionList>

                            <div>
                                <p className="text-xs font-semibold uppercase tracking-wider text-zinc-500 dark:text-zinc-400">
                                    Tech Levels
                                </p>
                                <div className="mt-3 grid grid-cols-2 gap-3 sm:grid-cols-3">
                                    {[
                                        {
                                            code: 'MI',
                                            label: 'Mining',
                                            value: report.species.techs.mi,
                                            delta: report.species.tech_deltas.mi,
                                        },
                                        {
                                            code: 'MA',
                                            label: 'Manufacturing',
                                            value: report.species.techs.ma,
                                            delta: report.species.tech_deltas.ma,
                                        },
                                        {
                                            code: 'ML',
                                            label: 'Military',
                                            value: report.species.techs.ml,
                                            delta: report.species.tech_deltas.ml,
                                        },
                                        {
                                            code: 'GV',
                                            label: 'Gravitics',
                                            value: report.species.techs.gv,
                                            delta: report.species.tech_deltas.gv,
                                        },
                                        {
                                            code: 'LS',
                                            label: 'Life Support',
                                            value: report.species.techs.ls,
                                            delta: report.species.tech_deltas.ls,
                                        },
                                        {
                                            code: 'BI',
                                            label: 'Biology',
                                            value: report.species.techs.bi,
                                            delta: report.species.tech_deltas.bi,
                                        },
                                    ].map((tech) => (
                                        <div
                                            key={tech.code}
                                            className="rounded-lg border border-zinc-200 bg-zinc-50 px-3.5 py-2.5 dark:border-zinc-800 dark:bg-zinc-800/50"
                                        >
                                            <div className="text-xs font-medium text-zinc-500 dark:text-zinc-400">
                                                {tech.label} ({tech.code})
                                            </div>
                                            <div className="mt-1 flex items-baseline justify-between gap-2">
                                                <span className="text-lg font-semibold text-zinc-900 dark:text-white">
                                                    {tech.value}
                                                </span>
                                                {tech.delta !== 0 && (
                                                    <span
                                                        className={`font-mono text-xs font-medium ${
                                                            tech.delta > 0
                                                                ? 'text-emerald-600 dark:text-emerald-400'
                                                                : 'text-red-600 dark:text-red-400'
                                                        }`}
                                                    >
                                                        {formatTechDelta(tech.delta)}
                                                    </span>
                                                )}
                                            </div>
                                        </div>
                                    ))}
                                </div>
                            </div>
                        </div>
                    </section>

                    {report.system_scans.map((scan) => (
                        <section
                            key={`${scan.x}-${scan.y}-${scan.z}`}
                            className="rounded-xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-zinc-900"
                        >
                            <div className="flex flex-wrap items-center justify-between gap-2">
                                <div>
                                    <Subheading>
                                        {scan.is_home_system
                                            ? `Scan of Home Star System`
                                            : `Scan of Star System (${scan.x}, ${scan.y}, ${scan.z})`}
                                    </Subheading>
                                    <Text className="mt-1">
                                        Coordinates ({scan.x}, {scan.y}, {scan.z}) · Stellar type{' '}
                                        <span className="font-mono font-medium text-zinc-900 dark:text-white">
                                            {scan.star_code}
                                        </span>{' '}
                                        · {scan.num_planets} {scan.num_planets === 1 ? 'planet' : 'planets'}
                                        {scan.worm_here ? ' · Wormhole present' : ''}
                                    </Text>
                                </div>
                                {scan.is_home_system && <Badge color="emerald">Home System</Badge>}
                            </div>

                            <Table className="mt-4">
                                <TableHead>
                                    <TableRow>
                                        <TableHeader>#</TableHeader>
                                        <TableHeader>Dia</TableHeader>
                                        <TableHeader>Grav</TableHeader>
                                        <TableHeader>Temp Class</TableHeader>
                                        <TableHeader>Press Class</TableHeader>
                                        <TableHeader>Mining Diff</TableHeader>
                                        <TableHeader>LSN</TableHeader>
                                        <TableHeader>Atmosphere</TableHeader>
                                    </TableRow>
                                </TableHead>
                                <TableBody>
                                    {scan.planets.map((planet) => (
                                        <TableRow key={planet.orbit}>
                                            <TableCell className="font-medium">{planet.orbit}</TableCell>
                                            <TableCell>{planet.diameter}</TableCell>
                                            <TableCell>{formatHundredths(planet.gravity)}</TableCell>
                                            <TableCell>{planet.temperature_class}</TableCell>
                                            <TableCell>{planet.pressure_class}</TableCell>
                                            <TableCell>{formatHundredths(planet.mining_difficulty)}</TableCell>
                                            <TableCell>
                                                <Badge color={planet.lsn === 0 ? 'emerald' : 'zinc'}>
                                                    {planet.lsn}
                                                </Badge>
                                            </TableCell>
                                            <TableCell className="font-mono text-xs">
                                                {formatAtmosphere(planet.gases)}
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </section>
                    ))}

                    {report.colonies.map((colony) => (
                        <section
                            key={colony.idx}
                            className="rounded-xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-zinc-900"
                        >
                            <div className="flex flex-wrap items-center justify-between gap-2">
                                <div>
                                    <div className="flex items-center gap-2">
                                        <Subheading>PL {colony.name}</Subheading>
                                        <Badge color={colony.is_homeworld ? 'emerald' : 'zinc'}>
                                            {colony.is_homeworld ? 'Home Planet' : 'Colony'}
                                        </Badge>
                                    </div>
                                    <Text className="mt-1">
                                        Coordinates ({colony.x}, {colony.y}, {colony.z}), planet #{colony.pn}
                                    </Text>
                                </div>
                                <div className="text-right">
                                    <div className="text-xs font-medium text-zinc-500 dark:text-zinc-400">
                                        Available to Spend
                                    </div>
                                    <div className="text-xl font-semibold text-zinc-900 dark:text-white">
                                        {colony.available_to_spend}
                                    </div>
                                </div>
                            </div>

                            <Divider className="my-4" />

                            <DescriptionList>
                                <DescriptionTerm>Available Population Units</DescriptionTerm>
                                <DescriptionDetails>{colony.pop_units}</DescriptionDetails>

                                <DescriptionTerm>Production Penalty</DescriptionTerm>
                                <DescriptionDetails>
                                    {colony.production_penalty}% (LSN = {colony.lsn})
                                </DescriptionDetails>

                                <DescriptionTerm>Economic Efficiency</DescriptionTerm>
                                <DescriptionDetails>{colony.econ_efficiency}%</DescriptionDetails>

                                <DescriptionTerm>Mining Base</DescriptionTerm>
                                <DescriptionDetails>
                                    {formatTenths(colony.mi_base)} (MI = {colony.mi_tech}, MD ={' '}
                                    {formatHundredths(colony.mining_difficulty)}) — {colony.raw_material_units} raw
                                    material units produced this turn
                                </DescriptionDetails>

                                <DescriptionTerm>Manufacturing Base</DescriptionTerm>
                                <DescriptionDetails>
                                    {formatTenths(colony.ma_base)} (MA = {colony.ma_tech}) — Production capacity{' '}
                                    {colony.production_capacity} this turn
                                </DescriptionDetails>

                                <DescriptionTerm>Total Available for Spending</DescriptionTerm>
                                <DescriptionDetails>
                                    {Math.min(colony.raw_material_units, colony.production_capacity)} −{' '}
                                    {colony.fleet_maintenance_cost} = {colony.available_to_spend}
                                </DescriptionDetails>

                                <DescriptionTerm>
                                    <span className="inline-flex items-center gap-1.5">
                                        <span>Shipyard Capacity</span>
                                        <HelpPopover label="Explain Shipyard Capacity" title="Shipyard Capacity">
                                            The number of shipyards currently operational on this planet. Each shipyard
                                            lets you construct one starship or starbase per turn, so higher capacity
                                            allows building multiple ships in parallel.
                                        </HelpPopover>
                                    </span>
                                </DescriptionTerm>
                                <DescriptionDetails>{colony.shipyards}</DescriptionDetails>
                            </DescriptionList>
                        </section>
                    ))}
                </div>
            )}
        </AppLayout>
    );
}
