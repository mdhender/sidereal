import { ArrowTopRightOnSquareIcon, ExclamationTriangleIcon } from '@heroicons/react/16/solid';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Divider } from '@/components/catalyst/divider';
import { Subheading } from '@/components/catalyst/heading';
import type { Game, OrderWorkbenchState } from '@/types';
import type { WorkbenchBudgetSummary } from './calculations';

type SpeciesContextSidebarProps = {
    game: Game;
    workbench: OrderWorkbenchState;
    budget: WorkbenchBudgetSummary;
    onJumpToPhase: (phase: 'production' | 'jumps') => void;
};

export function SpeciesContextSidebar({ game, workbench, budget, onJumpToPhase }: SpeciesContextSidebarProps) {
    const { species, colonies, ships } = workbench;
    const fleetMaintPct = (species.fleet_percent_cost / 100).toFixed(2);
    const overTreasury = budget.projectedTreasury < 0;

    const unorderedShips = ships.filter((sh) => budget.unorderedFtlShipIdxs.includes(sh.idx));

    return (
        <aside className="space-y-4 lg:sticky lg:top-6">
            <div className="rounded-xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-zinc-900">
                <div className="flex items-start justify-between gap-2">
                    <div>
                        <p className="text-xs font-semibold uppercase tracking-wider text-zinc-500 dark:text-zinc-400">
                            Species Context
                        </p>
                        <Subheading className="mt-0.5">SP {species.name}</Subheading>
                    </div>
                    <Badge color="zinc">#{species.species_no}</Badge>
                </div>

                <div className="mt-4 grid grid-cols-2 gap-3">
                    <div className="rounded-lg border border-zinc-200 bg-zinc-50 px-3 py-2.5 dark:border-zinc-800 dark:bg-zinc-800/50">
                        <div className="text-xs text-zinc-500 dark:text-zinc-400">Treasury EUs</div>
                        <div className="mt-1 flex items-baseline gap-1.5 tabular-nums">
                            <span className="text-base font-semibold text-zinc-900 dark:text-white">
                                {species.econ_units.toLocaleString()}
                            </span>
                            {budget.totalTreasuryDraw > 0 && (
                                <span
                                    className={`text-xs font-medium ${
                                        overTreasury
                                            ? 'text-red-600 dark:text-red-400'
                                            : 'text-zinc-600 dark:text-zinc-300'
                                    }`}
                                >
                                    → {budget.projectedTreasury.toLocaleString()}
                                </span>
                            )}
                        </div>
                    </div>

                    <div className="rounded-lg border border-zinc-200 bg-zinc-50 px-3 py-2.5 dark:border-zinc-800 dark:bg-zinc-800/50">
                        <div className="text-xs text-zinc-500 dark:text-zinc-400">Fleet Maint.</div>
                        <div className="mt-1 text-base font-semibold tabular-nums text-zinc-900 dark:text-white">
                            {fleetMaintPct}%
                        </div>
                    </div>
                </div>

                {overTreasury && (
                    <div className="mt-3 flex items-start gap-2 rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-xs text-amber-900 dark:border-amber-500/30 dark:bg-amber-950/30 dark:text-amber-200">
                        <ExclamationTriangleIcon className="mt-0.5 size-4 shrink-0 text-amber-600" />
                        <span>
                            Estimated treasury draw ({budget.totalTreasuryDraw.toLocaleString()} EUs) exceeds starting
                            balance ({species.econ_units.toLocaleString()} EUs).
                        </span>
                    </div>
                )}

                <Divider className="my-4" />

                <div>
                    <p className="text-xs font-semibold uppercase tracking-wider text-zinc-500 dark:text-zinc-400">
                        Tech Levels
                    </p>
                    <div className="mt-2 grid grid-cols-3 gap-2">
                        {[
                            { code: 'MI', val: species.techs.mi },
                            { code: 'MA', val: species.techs.ma },
                            { code: 'ML', val: species.techs.ml },
                            { code: 'GV', val: species.techs.gv },
                            { code: 'LS', val: species.techs.ls },
                            { code: 'BI', val: species.techs.bi },
                        ].map((t) => (
                            <div
                                key={t.code}
                                className="flex items-baseline justify-between rounded-md border border-zinc-200 bg-zinc-50 px-2.5 py-1.5 dark:border-zinc-800 dark:bg-zinc-800/40"
                            >
                                <span className="text-xs font-medium text-zinc-500 dark:text-zinc-400">{t.code}</span>
                                <span className="text-sm font-semibold tabular-nums text-zinc-900 dark:text-white">
                                    {t.val}
                                </span>
                            </div>
                        ))}
                    </div>
                </div>

                <Divider className="my-4" />

                <div>
                    <div className="flex items-center justify-between">
                        <p className="text-xs font-semibold uppercase tracking-wider text-zinc-500 dark:text-zinc-400">
                            Colonies ({colonies.length})
                        </p>
                        <button
                            type="button"
                            onClick={() => onJumpToPhase('production')}
                            className="text-xs font-medium text-zinc-600 hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-white"
                        >
                            Production
                        </button>
                    </div>
                    <ul className="mt-2 space-y-2">
                        {colonies.map((col) => {
                            const cb = budget.byColony[col.idx];
                            return (
                                <li
                                    key={col.idx}
                                    className="rounded-lg border border-zinc-200 px-3 py-2 text-xs dark:border-zinc-800"
                                >
                                    <div className="flex items-center justify-between gap-2">
                                        <span className="truncate font-medium text-zinc-900 dark:text-white">
                                            PL {col.name}
                                        </span>
                                        <span className="shrink-0 font-mono text-zinc-500 dark:text-zinc-400">
                                            ({col.x},{col.y},{col.z})
                                        </span>
                                    </div>
                                    <div className="mt-1 flex items-center justify-between text-zinc-600 tabular-nums dark:text-zinc-400">
                                        <span>
                                            Spend:{' '}
                                            <strong
                                                className={
                                                    cb?.overCap
                                                        ? 'text-red-600 dark:text-red-400'
                                                        : 'text-zinc-900 dark:text-white'
                                                }
                                            >
                                                {(cb?.totalSpend ?? 0).toLocaleString()}
                                            </strong>{' '}
                                            / {col.available_to_spend.toLocaleString()}
                                        </span>
                                        <span>
                                            SY {cb?.shipyardsUsed ?? 0}/{col.shipyards}
                                        </span>
                                    </div>
                                </li>
                            );
                        })}
                    </ul>
                </div>

                {ships.length > 0 && (
                    <>
                        <Divider className="my-4" />
                        <div>
                            <div className="flex items-center justify-between">
                                <p className="text-xs font-semibold uppercase tracking-wider text-zinc-500 dark:text-zinc-400">
                                    Unordered FTL Ships ({unorderedShips.length})
                                </p>
                                <button
                                    type="button"
                                    onClick={() => onJumpToPhase('jumps')}
                                    className="text-xs font-medium text-zinc-600 hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-white"
                                >
                                    Jumps
                                </button>
                            </div>
                            {unorderedShips.length === 0 ? (
                                <p className="mt-2 text-xs text-emerald-700 dark:text-emerald-400">
                                    All active FTL ships have jump orders.
                                </p>
                            ) : (
                                <ul className="mt-2 space-y-1.5">
                                    {unorderedShips.slice(0, 6).map((sh) => (
                                        <li
                                            key={sh.idx}
                                            className="flex items-center justify-between gap-2 text-xs text-zinc-700 dark:text-zinc-300"
                                        >
                                            <span className="truncate font-medium">{sh.ship_ref}</span>
                                            <span className="shrink-0 font-mono text-zinc-500">
                                                ({sh.x},{sh.y},{sh.z})
                                            </span>
                                        </li>
                                    ))}
                                    {unorderedShips.length > 6 && (
                                        <li className="text-xs text-zinc-500">+{unorderedShips.length - 6} more…</li>
                                    )}
                                </ul>
                            )}
                        </div>
                    </>
                )}

                {workbench.latest_released_turn_no !== null && (
                    <>
                        <Divider className="my-4" />
                        <Button
                            outline
                            href={`/games/${game.id}/turns/${workbench.latest_released_turn_no}/reports/${species.species_id}`}
                            className="w-full"
                        >
                            View Turn {workbench.latest_released_turn_no} Report
                            <ArrowTopRightOnSquareIcon />
                        </Button>
                    </>
                )}
            </div>
        </aside>
    );
}
