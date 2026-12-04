import { Form, Link } from '@inertiajs/react';
import AppLayout from '../../layouts/AppLayout';
import type { Game } from '../../types';

type GamesEditProps = {
    game: Game;
};

export default function Edit({ game }: GamesEditProps) {
    return (
        <AppLayout title={`Edit ${game.name}`}>
            <div className="max-w-xl rounded-lg border border-slate-200 bg-white p-6">
                <Form action={`/games/${game.id}`} method="patch" className="flex flex-col gap-4">
                    {({ errors, processing }) => (
                        <>
                            <div>
                                <label htmlFor="name" className="block text-sm font-medium text-slate-700">
                                    Game Name
                                </label>
                                <input
                                    id="name"
                                    name="name"
                                    type="text"
                                    required
                                    defaultValue={game.name}
                                    className="mt-1 block w-full rounded-md border border-slate-300 px-3 py-2 text-sm shadow-xs focus:border-slate-900 focus:outline-none"
                                />
                                {errors.name && <p className="mt-1 text-xs text-red-600">{errors.name}</p>}
                            </div>

                            <div>
                                <label htmlFor="description" className="block text-sm font-medium text-slate-700">
                                    Description
                                </label>
                                <textarea
                                    id="description"
                                    name="description"
                                    rows={4}
                                    defaultValue={game.description ?? ''}
                                    className="mt-1 block w-full rounded-md border border-slate-300 px-3 py-2 text-sm shadow-xs focus:border-slate-900 focus:outline-none"
                                />
                                {errors.description && (
                                    <p className="mt-1 text-xs text-red-600">{errors.description}</p>
                                )}
                            </div>

                            <div>
                                <label htmlFor="status" className="block text-sm font-medium text-slate-700">
                                    Status
                                </label>
                                <select
                                    id="status"
                                    name="status"
                                    defaultValue={game.status}
                                    className="mt-1 block w-full rounded-md border border-slate-300 px-3 py-2 text-sm"
                                >
                                    <option value="active">Active</option>
                                    <option value="archived">Archived</option>
                                </select>
                                {errors.status && <p className="mt-1 text-xs text-red-600">{errors.status}</p>}
                            </div>

                            <div className="flex items-center gap-3">
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-md bg-slate-900 px-4 py-2 text-sm font-medium text-white hover:bg-slate-800 disabled:opacity-50"
                                >
                                    {processing ? 'Saving...' : 'Save Changes'}
                                </button>
                                <Link
                                    href={`/games/${game.id}`}
                                    className="text-sm text-slate-600 hover:text-slate-900"
                                >
                                    Cancel
                                </Link>
                            </div>
                        </>
                    )}
                </Form>
            </div>
        </AppLayout>
    );
}
