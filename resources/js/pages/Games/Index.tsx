import { Link, usePage } from '@inertiajs/react';
import AppLayout from '../../layouts/AppLayout';
import type { Game, SharedProps } from '../../types';

type GamesIndexProps = {
    games: Game[];
};

export default function Index({ games }: GamesIndexProps) {
    const { auth } = usePage<SharedProps>().props;

    return (
        <AppLayout title="Games">
            <div className="mb-6 flex items-center justify-between gap-4">
                <p className="text-sm text-slate-600">
                    {auth.can.manageApp ? 'All games in the application.' : 'Games you participate in.'}
                </p>
                {auth.can.createGames && (
                    <Link
                        href="/games/create"
                        className="rounded-md bg-slate-900 px-3.5 py-2 text-sm font-medium text-white hover:bg-slate-800"
                    >
                        New Game
                    </Link>
                )}
            </div>

            {games.length === 0 ? (
                <div className="rounded-lg border border-dashed border-slate-300 bg-white p-8 text-center text-sm text-slate-600">
                    No games found.
                </div>
            ) : (
                <div className="overflow-hidden rounded-lg border border-slate-200 bg-white">
                    <table className="min-w-full divide-y divide-slate-200 text-sm">
                        <thead className="bg-slate-50 text-left text-xs font-semibold uppercase tracking-wider text-slate-600">
                            <tr>
                                <th className="px-4 py-3">Name</th>
                                <th className="px-4 py-3">Status</th>
                                <th className="px-4 py-3">Created By</th>
                                <th className="px-4 py-3 text-right">Actions</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-slate-200">
                            {games.map((game) => (
                                <tr key={game.id}>
                                    <td className="px-4 py-3 font-medium text-slate-900">
                                        <Link href={`/games/${game.id}`} className="hover:underline">
                                            {game.name}
                                        </Link>
                                    </td>
                                    <td className="px-4 py-3 capitalize text-slate-600">{game.status}</td>
                                    <td className="px-4 py-3 text-slate-600">{game.creator?.name ?? '—'}</td>
                                    <td className="px-4 py-3 text-right">
                                        <Link
                                            href={`/games/${game.id}`}
                                            className="text-xs font-medium text-slate-700 hover:text-slate-900"
                                        >
                                            View
                                        </Link>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
        </AppLayout>
    );
}
