import { Link, router } from '@inertiajs/react';
import { useState } from 'react';
import { Button } from '@/components/catalyst/button';
import { Dialog, DialogActions, DialogDescription, DialogTitle } from '@/components/catalyst/dialog';
import AppLayout from '../../layouts/AppLayout';
import type {
    GalaxySummary,
    Game,
    PlayerOrderSummary,
    PlayerTurnReportSummary,
    Species,
    TurnSummary,
} from '../../types';

type GamesShowProps = {
    game: Game;
    memberCount: number;
    canManage: boolean;
    galaxySummary: GalaxySummary;
    turnSummary: TurnSummary;
    playerSpecies: Species | null;
    playerTurnReports: PlayerTurnReportSummary[];
    playerOrderSummary: PlayerOrderSummary | null;
};

function turnStatusLabel(summary: TurnSummary): string {
    if (!summary.has_open_turn) {
        return 'Waiting for galaxy';
    }
    if (summary.can_approve_release) {
        return `Turn ${summary.current_turn_no} · Ready for review`;
    }
    if (summary.is_locked) {
        return `Turn ${summary.current_turn_no} · Processing (${summary.completed_stages}/${summary.total_stages})`;
    }
    if (summary.current_turn_no === 0) {
        return 'Turn 0 · Setup';
    }
    return `Turn ${summary.current_turn_no} · Open`;
}

function turnStatusDescription(game: Game, summary: TurnSummary): string {
    if (!game.galaxy_committed_at) {
        return 'Commit the galaxy before locking Turn 0 and starting turn processing.';
    }
    if (!summary.has_open_turn) {
        return 'No open turn is currently available.';
    }
    if (summary.can_approve_release) {
        return `All ${summary.total_stages} stages completed. Review results and approve & release Turn ${summary.current_turn_no + 1}.`;
    }
    if (summary.is_locked) {
        return `Turn ${summary.current_turn_no} is locked. Next stage: ${summary.next_stage_label}.`;
    }
    if (summary.current_turn_no === 0) {
        return `Lock Turn 0 to freeze species setup and run the ${summary.total_stages}-stage turn processing sequence.`;
    }
    return `Turn ${summary.current_turn_no} is open for players. Lock the turn when ready to process.`;
}

function galaxyStatusLabel(state: GalaxySummary['state']): string {
    switch (state) {
        case 'unconfigured':
            return 'Not generated';
        case 'configured':
            return 'Parameters saved';
        case 'preview':
            return 'Preview ready';
        case 'committed':
            return 'Committed';
        case 'launched':
            return 'Launched';
    }
}

export default function Show({
    game,
    memberCount,
    canManage,
    galaxySummary,
    turnSummary,
    playerSpecies,
    playerTurnReports,
    playerOrderSummary,
}: GamesShowProps) {
    const [deleteOpen, setDeleteOpen] = useState(false);
    const [deleting, setDeleting] = useState(false);

    const handleDelete = () => {
        setDeleting(true);
        router.delete(`/games/${game.id}`, {
            onFinish: () => {
                setDeleting(false);
                setDeleteOpen(false);
            },
        });
    };

    return (
        <AppLayout title={game.name}>
            <div className="mb-6 flex flex-wrap items-start justify-between gap-4">
                <div>
                    <span className="inline-block rounded bg-slate-200 px-2.5 py-0.5 text-xs font-medium capitalize text-slate-700">
                        {game.status}
                    </span>
                    {game.description && <p className="mt-3 max-w-2xl text-sm text-slate-700">{game.description}</p>}
                </div>

                <div className="flex flex-wrap items-center gap-2">
                    <Link
                        href={`/games/${game.id}/members`}
                        className="rounded-md border border-slate-300 bg-white px-3.5 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50"
                    >
                        View Members ({memberCount})
                    </Link>

                    {canManage && (
                        <>
                            <Link
                                href={`/games/${game.id}/galaxy`}
                                className="rounded-md bg-slate-900 px-3.5 py-2 text-sm font-medium text-white hover:bg-slate-800"
                            >
                                {galaxySummary.state === 'unconfigured' ? 'Create Galaxy' : 'Manage Galaxy'}
                            </Link>
                            <Link
                                href={`/games/${game.id}/edit`}
                                className="rounded-md border border-slate-300 bg-white px-3.5 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50"
                            >
                                Edit Game
                            </Link>
                            <button
                                type="button"
                                onClick={() => setDeleteOpen(true)}
                                className="cursor-pointer rounded-md border border-red-200 bg-red-50 px-3.5 py-2 text-sm font-medium text-red-700 hover:bg-red-100"
                            >
                                Delete
                            </button>
                        </>
                    )}
                </div>
            </div>

            {canManage && (
                <div className="mb-6 flex flex-wrap items-center justify-between gap-4 rounded-lg border border-slate-200 bg-white p-5">
                    <div>
                        <div className="flex items-center gap-2.5">
                            <h2 className="text-base font-semibold text-slate-900">Galaxy</h2>
                            <span className="inline-block rounded bg-slate-100 px-2 py-0.5 text-xs font-medium text-slate-700">
                                {galaxyStatusLabel(galaxySummary.state)}
                            </span>
                        </div>
                        <p className="mt-1 text-sm text-slate-600">
                            {galaxySummary.system_count > 0
                                ? `${galaxySummary.system_count} star systems · ${galaxySummary.planet_count} planets · Radius ${game.galaxy_radius} · Capacity ${game.species_capacity} species`
                                : `Target ${game.star_count} stars · Radius ${game.galaxy_radius} · Capacity ${game.species_capacity} species`}
                        </p>
                    </div>
                    <Link
                        href={`/games/${game.id}/galaxy`}
                        className="rounded-md border border-slate-300 bg-white px-3.5 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50"
                    >
                        {galaxySummary.state === 'unconfigured' ? 'Open Galaxy Setup' : 'Manage Galaxy'}
                    </Link>
                </div>
            )}

            {canManage && (
                <div className="mb-6 flex flex-wrap items-center justify-between gap-4 rounded-lg border border-slate-200 bg-white p-5">
                    <div>
                        <h2 className="text-base font-semibold text-slate-900">Species &amp; Homeworlds</h2>
                        <p className="mt-1 text-sm text-slate-600">
                            {galaxySummary.species_count > 0
                                ? `${galaxySummary.species_count} species slots · Assign players and potential home systems.`
                                : 'Generate and commit a galaxy to create species slots.'}
                        </p>
                    </div>
                    <Link
                        href={`/games/${game.id}/species`}
                        className="rounded-md border border-slate-300 bg-white px-3.5 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50"
                    >
                        Manage Species
                    </Link>
                </div>
            )}

            {canManage && (
                <div className="mb-6 flex flex-wrap items-center justify-between gap-4 rounded-lg border border-slate-200 bg-white p-5">
                    <div>
                        <div className="flex items-center gap-2.5">
                            <h2 className="text-base font-semibold text-slate-900">Turn Processing</h2>
                            <span className="inline-block rounded bg-slate-100 px-2 py-0.5 text-xs font-medium text-slate-700">
                                {turnStatusLabel(turnSummary)}
                            </span>
                        </div>
                        <p className="mt-1 text-sm text-slate-600">{turnStatusDescription(game, turnSummary)}</p>
                    </div>
                    <Link
                        href={`/games/${game.id}/turns`}
                        className="rounded-md border border-slate-300 bg-white px-3.5 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50"
                    >
                        Manage Turns
                    </Link>
                </div>
            )}

            {playerSpecies && !game.launched_at && !turnSummary.is_locked && (
                <div className="mb-6 flex flex-wrap items-center justify-between gap-4 rounded-lg border border-emerald-200 bg-emerald-50 p-5">
                    <div>
                        <h2 className="text-base font-semibold text-emerald-950">Your Species</h2>
                        <p className="mt-1 text-sm text-emerald-800">
                            You have been assigned to Species #{playerSpecies.species_no}. Configure your species name,
                            government, homeworld name, and starting tech levels before launch.
                        </p>
                    </div>
                    <Link
                        href={`/games/${game.id}/species/${playerSpecies.id}/edit`}
                        className="rounded-md bg-emerald-700 px-3.5 py-2 text-sm font-medium text-white hover:bg-emerald-800"
                    >
                        Configure Species
                    </Link>
                </div>
            )}

            {playerSpecies && !game.launched_at && turnSummary.is_locked && (
                <div className="mb-6 rounded-lg border border-amber-200 bg-amber-50 p-5">
                    <h2 className="text-base font-semibold text-amber-950">Your Species (Locked)</h2>
                    <p className="mt-1 text-sm text-amber-800">
                        Turn 0 is currently locked while the GM generates initial reports. Species configuration cannot
                        be changed while Turn 0 is being processed.
                    </p>
                </div>
            )}

            {playerSpecies && game.launched_at && (
                <div className="mb-6 flex flex-wrap items-center justify-between gap-4 rounded-lg border border-emerald-200 bg-emerald-50 p-5">
                    <div>
                        <div className="flex flex-wrap items-center gap-2">
                            <h2 className="text-base font-semibold text-emerald-950">
                                Turn {turnSummary.current_turn_no} {turnSummary.is_locked ? 'Locked' : 'Active'}
                            </h2>
                            {playerOrderSummary && (
                                <span className="inline-block rounded bg-emerald-100 px-2 py-0.5 text-xs font-medium text-emerald-900">
                                    {playerOrderSummary.status === 'submitted'
                                        ? `Orders Submitted (Rev #${playerOrderSummary.revision_no})`
                                        : playerOrderSummary.status === 'draft'
                                          ? `Draft Saved (Rev #${playerOrderSummary.revision_no})`
                                          : playerOrderSummary.status === 'withdrawn'
                                            ? 'Orders Withdrawn'
                                            : 'No Orders Submitted'}
                                </span>
                            )}
                        </div>
                        <p className="mt-1 text-sm text-emerald-800">
                            {turnSummary.is_locked
                                ? `Turn ${turnSummary.current_turn_no} is locked while the GM processes results for Species #${playerSpecies.species_no}.`
                                : `Turn ${turnSummary.current_turn_no} is open for Species #${playerSpecies.species_no}. Review your turn reports and submit your orders.`}
                        </p>
                    </div>
                    <div className="flex flex-wrap items-center gap-2">
                        <Link
                            href={`/games/${game.id}/orders`}
                            className="rounded-md bg-emerald-700 px-3.5 py-2 text-sm font-medium text-white hover:bg-emerald-800"
                        >
                            {turnSummary.is_locked
                                ? `View Turn ${turnSummary.current_turn_no} Orders`
                                : `Enter Turn ${turnSummary.current_turn_no} Orders`}
                        </Link>
                        {turnSummary.latest_released_turn_no !== null && (
                            <Link
                                href={`/games/${game.id}/turns/${turnSummary.latest_released_turn_no}/reports/${playerSpecies.id}`}
                                className="rounded-md border border-emerald-300 bg-white px-3.5 py-2 text-sm font-medium text-emerald-900 hover:bg-emerald-50"
                            >
                                View Turn {turnSummary.latest_released_turn_no} Report
                            </Link>
                        )}
                    </div>
                </div>
            )}

            {playerSpecies && playerTurnReports.length > 0 && (
                <div className="overflow-hidden rounded-lg border border-slate-200 bg-white">
                    <div className="border-b border-slate-200 px-4 py-3">
                        <h2 className="text-base font-semibold text-slate-900">Turn Reports</h2>
                    </div>
                    <table className="min-w-full divide-y divide-slate-200 text-sm">
                        <thead className="bg-slate-50 text-left text-xs font-semibold uppercase tracking-wider text-slate-600">
                            <tr>
                                <th className="px-4 py-3">Turn</th>
                                <th className="px-4 py-3 text-right">Population</th>
                                <th className="px-4 py-3 text-right">Production Capacity</th>
                                <th className="px-4 py-3 text-right">Ships</th>
                                <th className="px-4 py-3 text-right">Fleet Maintenance</th>
                                <th className="px-4 py-3 text-right">Report</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-slate-200">
                            {playerTurnReports.map((row) => (
                                <tr key={row.turn_no}>
                                    <td className="px-4 py-3 font-medium text-slate-900">Turn {row.turn_no}</td>
                                    <td className="px-4 py-3 text-right tabular-nums text-slate-700">
                                        {row.population.toLocaleString()}
                                    </td>
                                    <td className="px-4 py-3 text-right tabular-nums text-slate-700">
                                        {row.production_capacity.toLocaleString()}
                                    </td>
                                    <td className="px-4 py-3 text-right tabular-nums text-slate-700">
                                        {row.num_ships.toLocaleString()}
                                    </td>
                                    <td className="px-4 py-3 text-right tabular-nums text-slate-700">
                                        {(row.fleet_percent_cost / 100).toFixed(2)}%
                                    </td>
                                    <td className="px-4 py-3 text-right">
                                        <Link
                                            href={`/games/${game.id}/turns/${row.turn_no}/reports/${playerSpecies.id}`}
                                            className="rounded-md border border-slate-300 bg-white px-2.5 py-1 text-xs font-medium text-slate-700 hover:bg-slate-50"
                                        >
                                            View Report
                                        </Link>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}

            {canManage && (
                <Dialog
                    open={deleteOpen}
                    onClose={() => {
                        if (!deleting) {
                            setDeleteOpen(false);
                        }
                    }}
                >
                    <DialogTitle>Delete game?</DialogTitle>
                    <DialogDescription>
                        Are you sure you want to delete{' '}
                        <span className="font-medium text-zinc-950 dark:text-white">{game.name}</span>? This permanently
                        deletes the game along with its galaxy, species, and turn data. This action cannot be undone.
                    </DialogDescription>
                    <DialogActions>
                        <Button plain onClick={() => setDeleteOpen(false)} disabled={deleting}>
                            Cancel
                        </Button>
                        <Button color="red" onClick={handleDelete} disabled={deleting}>
                            {deleting ? 'Deleting...' : 'Delete game'}
                        </Button>
                    </DialogActions>
                </Dialog>
            )}
        </AppLayout>
    );
}
