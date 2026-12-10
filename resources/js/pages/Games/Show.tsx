import { Form, Link } from '@inertiajs/react';
import AppLayout from '../../layouts/AppLayout';
import {
    formatRole,
    type GalaxySummary,
    type Game,
    type GameMember,
    type Species,
    type TurnSummary,
    type User,
} from '../../types';

type GamesShowProps = {
    game: Game;
    members: GameMember[];
    canManage: boolean;
    availableUsers: User[];
    galaxySummary: GalaxySummary;
    turnSummary: TurnSummary;
    playerSpecies: Species | null;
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
        return 'Lock Turn 0 to freeze species setup and run the 7-stage turn processing sequence.';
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
    members,
    canManage,
    availableUsers,
    galaxySummary,
    turnSummary,
    playerSpecies,
}: GamesShowProps) {
    return (
        <AppLayout title={game.name}>
            <div className="mb-6 flex flex-wrap items-start justify-between gap-4">
                <div>
                    <span className="inline-block rounded bg-slate-200 px-2.5 py-0.5 text-xs font-medium capitalize text-slate-700">
                        {game.status}
                    </span>
                    {game.description && <p className="mt-3 max-w-2xl text-sm text-slate-700">{game.description}</p>}
                </div>

                {canManage && (
                    <div className="flex items-center gap-2">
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
                        <Link
                            href={`/games/${game.id}`}
                            method="delete"
                            as="button"
                            className="rounded-md border border-red-200 bg-red-50 px-3.5 py-2 text-sm font-medium text-red-700 hover:bg-red-100"
                        >
                            Delete
                        </Link>
                    </div>
                )}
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
                        <h2 className="text-base font-semibold text-emerald-950">
                            Turn {turnSummary.current_turn_no} Active
                        </h2>
                        <p className="mt-1 text-sm text-emerald-800">
                            Turn {turnSummary.current_turn_no} is open for Species #{playerSpecies.species_no}. Review
                            your latest turn report and prepare your orders.
                        </p>
                    </div>
                    {turnSummary.latest_released_turn_no !== null && (
                        <Link
                            href={`/games/${game.id}/turns/${turnSummary.latest_released_turn_no}/reports/${playerSpecies.id}`}
                            className="rounded-md bg-emerald-700 px-3.5 py-2 text-sm font-medium text-white hover:bg-emerald-800"
                        >
                            View Turn {turnSummary.latest_released_turn_no} Report
                        </Link>
                    )}
                </div>
            )}

            {canManage && availableUsers.length > 0 && (
                <div className="mb-6 rounded-lg border border-slate-200 bg-white p-5">
                    <h2 className="text-base font-semibold text-slate-900">Add user to game</h2>
                    <Form
                        action={`/games/${game.id}/users`}
                        method="post"
                        resetOnSuccess
                        className="mt-4 flex flex-wrap items-end gap-4"
                    >
                        {({ errors, processing }) => (
                            <>
                                <div className="min-w-64 flex-1">
                                    <label htmlFor="user_id" className="block text-sm font-medium text-slate-700">
                                        User
                                    </label>
                                    <select
                                        id="user_id"
                                        name="user_id"
                                        required
                                        className="mt-1 block w-full rounded-md border border-slate-300 px-3 py-2 text-sm"
                                    >
                                        <option value="">Select a user...</option>
                                        {availableUsers.map((user) => (
                                            <option key={user.id} value={user.id}>
                                                {user.name} ({user.email})
                                            </option>
                                        ))}
                                    </select>
                                    {errors.user_id && <p className="mt-1 text-xs text-red-600">{errors.user_id}</p>}
                                </div>

                                <div className="w-44">
                                    <label htmlFor="role" className="block text-sm font-medium text-slate-700">
                                        Game Role
                                    </label>
                                    <select
                                        id="role"
                                        name="role"
                                        defaultValue="player"
                                        className="mt-1 block w-full rounded-md border border-slate-300 px-3 py-2 text-sm"
                                    >
                                        <option value="player">Player</option>
                                        <option value="game_master">Game Master</option>
                                    </select>
                                    {errors.role && <p className="mt-1 text-xs text-red-600">{errors.role}</p>}
                                </div>

                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-md bg-slate-900 px-4 py-2 text-sm font-medium text-white hover:bg-slate-800 disabled:opacity-50"
                                >
                                    {processing ? 'Adding...' : 'Add User'}
                                </button>
                            </>
                        )}
                    </Form>
                </div>
            )}

            <div className="overflow-hidden rounded-lg border border-slate-200 bg-white">
                <div className="border-b border-slate-200 px-4 py-3">
                    <h2 className="text-base font-semibold text-slate-900">Members</h2>
                </div>
                <table className="min-w-full divide-y divide-slate-200 text-sm">
                    <thead className="bg-slate-50 text-left text-xs font-semibold uppercase tracking-wider text-slate-600">
                        <tr>
                            <th className="px-4 py-3">User</th>
                            <th className="px-4 py-3">Email</th>
                            <th className="px-4 py-3">Game Role</th>
                            {canManage && <th className="px-4 py-3 text-right">Actions</th>}
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-200">
                        {members.map((member) => (
                            <tr key={member.id}>
                                <td className="px-4 py-3 font-medium text-slate-900">{member.name}</td>
                                <td className="px-4 py-3 text-slate-600">{member.email}</td>
                                <td className="px-4 py-3">
                                    {canManage ? (
                                        <Form
                                            action={`/games/${game.id}/users/${member.user_id}`}
                                            method="patch"
                                            className="flex items-center gap-2"
                                        >
                                            {({ processing }) => (
                                                <>
                                                    <select
                                                        name="role"
                                                        defaultValue={member.role}
                                                        className="rounded-md border border-slate-300 px-2 py-1 text-xs"
                                                    >
                                                        <option value="player">Player</option>
                                                        <option value="game_master">Game Master</option>
                                                    </select>
                                                    <button
                                                        type="submit"
                                                        disabled={processing}
                                                        className="rounded-md border border-slate-300 px-2.5 py-1 text-xs font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-50"
                                                    >
                                                        Save
                                                    </button>
                                                </>
                                            )}
                                        </Form>
                                    ) : (
                                        <span className="text-slate-700">{formatRole(member.role)}</span>
                                    )}
                                </td>
                                {canManage && (
                                    <td className="px-4 py-3 text-right">
                                        <Link
                                            href={`/games/${game.id}/users/${member.user_id}`}
                                            method="delete"
                                            as="button"
                                            className="rounded-md border border-red-200 bg-red-50 px-2.5 py-1 text-xs font-medium text-red-700 hover:bg-red-100"
                                        >
                                            Remove
                                        </Link>
                                    </td>
                                )}
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </AppLayout>
    );
}
