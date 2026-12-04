import { Form, Link, usePage } from '@inertiajs/react';
import AppLayout from '../../../layouts/AppLayout';
import { formatRole, type SharedProps, type User } from '../../../types';

type UsersIndexProps = {
    users: User[];
};

export default function Index({ users }: UsersIndexProps) {
    const { auth } = usePage<SharedProps>().props;

    return (
        <AppLayout title="Users">
            <div className="mb-6 flex items-center justify-between gap-4">
                <p className="text-sm text-slate-600">Manage user roles and impersonate non-administrator accounts.</p>
                <Link
                    href="/admin/invitations"
                    className="rounded-md bg-slate-900 px-3.5 py-2 text-sm font-medium text-white hover:bg-slate-800"
                >
                    Invite User
                </Link>
            </div>

            <div className="overflow-hidden rounded-lg border border-slate-200 bg-white">
                <table className="min-w-full divide-y divide-slate-200 text-sm">
                    <thead className="bg-slate-50 text-left text-xs font-semibold uppercase tracking-wider text-slate-600">
                        <tr>
                            <th className="px-4 py-3">Name</th>
                            <th className="px-4 py-3">Email</th>
                            <th className="px-4 py-3">Role</th>
                            <th className="px-4 py-3 text-right">Actions</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-200">
                        {users.map((user) => {
                            const isSelf = auth.user?.id === user.id;
                            const canImpersonate = !isSelf && user.role !== 'admin' && !auth.impersonating;

                            return (
                                <tr key={user.id}>
                                    <td className="px-4 py-3 font-medium text-slate-900">
                                        {user.name}
                                        {isSelf && <span className="ml-2 text-xs text-slate-500">(you)</span>}
                                    </td>
                                    <td className="px-4 py-3 text-slate-600">{user.email}</td>
                                    <td className="px-4 py-3">
                                        {isSelf ? (
                                            <span className="text-slate-700">{formatRole(user.role)}</span>
                                        ) : (
                                            <Form
                                                action={`/admin/users/${user.id}`}
                                                method="patch"
                                                className="flex items-center gap-2"
                                            >
                                                {({ processing }) => (
                                                    <>
                                                        <select
                                                            name="role"
                                                            defaultValue={user.role}
                                                            className="rounded-md border border-slate-300 px-2 py-1 text-xs"
                                                        >
                                                            <option value="player">Player</option>
                                                            <option value="game_master">Game Master</option>
                                                            <option value="admin">Administrator</option>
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
                                        )}
                                    </td>
                                    <td className="px-4 py-3 text-right">
                                        {canImpersonate && (
                                            <Link
                                                href={`/admin/users/${user.id}/impersonate`}
                                                method="post"
                                                as="button"
                                                className="rounded-md border border-amber-300 bg-amber-50 px-2.5 py-1 text-xs font-medium text-amber-900 hover:bg-amber-100"
                                            >
                                                Impersonate
                                            </Link>
                                        )}
                                    </td>
                                </tr>
                            );
                        })}
                    </tbody>
                </table>
            </div>
        </AppLayout>
    );
}
