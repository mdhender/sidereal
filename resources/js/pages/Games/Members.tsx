import { ArrowLeftIcon } from '@heroicons/react/16/solid';
import { Form, Head, Link } from '@inertiajs/react';
import { Button } from '@/components/catalyst/button';
import { Heading } from '@/components/catalyst/heading';
import { Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';
import { formatRole, type Game, type GameMember, type User } from '@/types';

type GamesMembersProps = {
    game: Game;
    members: GameMember[];
    canManage: boolean;
    availableUsers: User[];
};

export default function Members({ game, members, canManage, availableUsers }: GamesMembersProps) {
    return (
        <AppLayout>
            <Head title={`Members · ${game.name}`} />

            <div className="mb-6 flex flex-wrap items-start justify-between gap-4">
                <div>
                    <p className="text-xs/6 font-medium text-zinc-500 dark:text-zinc-400">
                        Games / {game.name} / Members
                    </p>
                    <Heading className="mt-1">Members</Heading>
                    <Text className="mt-1">
                        {members.length} {members.length === 1 ? 'member' : 'members'} in {game.name}.
                    </Text>
                </div>

                <Button outline href={`/games/${game.id}`}>
                    <ArrowLeftIcon />
                    Back to Game
                </Button>
            </div>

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
