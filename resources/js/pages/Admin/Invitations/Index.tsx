import { Form, Link } from '@inertiajs/react';
import AppLayout from '../../../layouts/AppLayout';
import { formatRole, type Invitation } from '../../../types';

type InvitationsIndexProps = {
    invitations: Invitation[];
};

export default function Index({ invitations }: InvitationsIndexProps) {
    return (
        <AppLayout title="Invitations">
            <div className="mb-8 rounded-lg border border-slate-200 bg-white p-5">
                <h2 className="text-base font-semibold text-slate-900">Invite a new user</h2>
                <p className="mt-1 text-sm text-slate-600">
                    Send an email invitation link to create a new account with the selected role.
                </p>

                <Form
                    action="/admin/invitations"
                    method="post"
                    resetOnSuccess
                    className="mt-4 flex flex-wrap items-end gap-4"
                >
                    {({ errors, processing }) => (
                        <>
                            <div className="min-w-64 flex-1">
                                <label htmlFor="email" className="block text-sm font-medium text-slate-700">
                                    Email
                                </label>
                                <input
                                    id="email"
                                    name="email"
                                    type="email"
                                    required
                                    placeholder="player@example.com"
                                    className="mt-1 block w-full rounded-md border border-slate-300 px-3 py-2 text-sm shadow-xs focus:border-slate-900 focus:outline-none"
                                />
                                {errors.email && <p className="mt-1 text-xs text-red-600">{errors.email}</p>}
                            </div>

                            <div className="w-48">
                                <label htmlFor="role" className="block text-sm font-medium text-slate-700">
                                    Role
                                </label>
                                <select
                                    id="role"
                                    name="role"
                                    defaultValue="player"
                                    className="mt-1 block w-full rounded-md border border-slate-300 px-3 py-2 text-sm shadow-xs focus:border-slate-900 focus:outline-none"
                                >
                                    <option value="player">Player</option>
                                    <option value="game_master">Game Master</option>
                                    <option value="admin">Administrator</option>
                                </select>
                                {errors.role && <p className="mt-1 text-xs text-red-600">{errors.role}</p>}
                            </div>

                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-slate-900 px-4 py-2 text-sm font-medium text-white hover:bg-slate-800 disabled:opacity-50"
                            >
                                {processing ? 'Sending...' : 'Send Invitation'}
                            </button>
                        </>
                    )}
                </Form>
            </div>

            <div className="overflow-hidden rounded-lg border border-slate-200 bg-white">
                <table className="min-w-full divide-y divide-slate-200 text-sm">
                    <thead className="bg-slate-50 text-left text-xs font-semibold uppercase tracking-wider text-slate-600">
                        <tr>
                            <th className="px-4 py-3">Email</th>
                            <th className="px-4 py-3">Role</th>
                            <th className="px-4 py-3">Invited By</th>
                            <th className="px-4 py-3 text-right">Actions</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-200">
                        {invitations.length === 0 ? (
                            <tr>
                                <td colSpan={4} className="px-4 py-6 text-center text-slate-500">
                                    No pending invitations.
                                </td>
                            </tr>
                        ) : (
                            invitations.map((invitation) => (
                                <tr key={invitation.id}>
                                    <td className="px-4 py-3 font-medium text-slate-900">{invitation.email}</td>
                                    <td className="px-4 py-3 text-slate-600">{formatRole(invitation.role)}</td>
                                    <td className="px-4 py-3 text-slate-600">{invitation.inviter?.name ?? '—'}</td>
                                    <td className="px-4 py-3 text-right">
                                        <Link
                                            href={`/admin/invitations/${invitation.id}`}
                                            method="delete"
                                            as="button"
                                            className="rounded-md border border-red-200 bg-red-50 px-2.5 py-1 text-xs font-medium text-red-700 hover:bg-red-100"
                                        >
                                            Revoke
                                        </Link>
                                    </td>
                                </tr>
                            ))
                        )}
                    </tbody>
                </table>
            </div>
        </AppLayout>
    );
}
