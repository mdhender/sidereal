import { Link, usePage } from '@inertiajs/react';
import AppLayout from '../layouts/AppLayout';
import type { Game, SharedProps } from '../types';

type DashboardProps = {
    games: Game[];
};

export default function Dashboard({ games }: DashboardProps) {
    const { auth } = usePage<SharedProps>().props;

    return (
        <AppLayout title="Dashboard">
            <div className="mb-6 flex items-center justify-between gap-4">
                <p className="text-sm text-slate-600">
                    {auth.can.manageApp
                        ? 'Showing all games across the application.'
                        : 'Games you belong to as a game master or player.'}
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
                    No games yet.
                </div>
            ) : (
                <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                    {games.map((game) => (
                        <Link
                            key={game.id}
                            href={`/games/${game.id}`}
                            className="flex flex-col justify-between rounded-lg border border-slate-200 bg-white p-5 hover:border-slate-300"
                        >
                            <div>
                                <div className="flex items-center justify-between gap-2">
                                    <h2 className="font-semibold text-slate-900">{game.name}</h2>
                                    <span className="rounded bg-slate-100 px-2 py-0.5 text-xs font-medium capitalize text-slate-700">
                                        {game.status}
                                    </span>
                                </div>
                                {game.description && (
                                    <p className="mt-2 line-clamp-2 text-sm text-slate-600">{game.description}</p>
                                )}
                            </div>
                            {game.creator && (
                                <p className="mt-4 text-xs text-slate-500">Created by {game.creator.name}</p>
                            )}
                        </Link>
                    ))}
                </div>
            )}
        </AppLayout>
    );
}
