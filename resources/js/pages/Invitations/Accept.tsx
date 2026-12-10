import { Form, usePage } from '@inertiajs/react';
import { formatRole, type Role, type SharedProps } from '../../types';

type AcceptProps = {
    token: string;
    email: string;
    role: Role;
};

export default function Accept({ token, email, role }: AcceptProps) {
    const { name } = usePage<SharedProps>().props;

    return (
        <div className="flex min-h-screen items-center justify-center bg-slate-50 px-4">
            <div className="w-full max-w-sm rounded-lg border border-slate-200 bg-white p-6 shadow-xs">
                <div className="flex items-start gap-3">
                    <img src="/favicon.svg" alt="" className="mt-0.5 size-10 shrink-0" />
                    <div className="min-w-0">
                        <h1 className="text-xl/tight font-semibold text-slate-900">Join {name}</h1>
                        <p className="mt-0.5 text-sm text-slate-600">
                            You were invited as a <strong>{formatRole(role)}</strong> ({email}).
                        </p>
                    </div>
                </div>

                <Form action={`/invitations/${token}`} method="post" className="mt-6 flex flex-col gap-4">
                    {({ errors, processing }) => (
                        <>
                            <div>
                                <label htmlFor="name" className="block text-sm font-medium text-slate-700">
                                    Name
                                </label>
                                <input
                                    id="name"
                                    name="name"
                                    type="text"
                                    required
                                    autoComplete="name"
                                    className="mt-1 block w-full rounded-md border border-slate-300 px-3 py-2 text-sm shadow-xs focus:border-slate-900 focus:outline-none"
                                />
                                {errors.name && <p className="mt-1 text-xs text-red-600">{errors.name}</p>}
                            </div>

                            <div>
                                <label htmlFor="password" className="block text-sm font-medium text-slate-700">
                                    Password
                                </label>
                                <input
                                    id="password"
                                    name="password"
                                    type="password"
                                    required
                                    minLength={8}
                                    autoComplete="new-password"
                                    className="mt-1 block w-full rounded-md border border-slate-300 px-3 py-2 text-sm shadow-xs focus:border-slate-900 focus:outline-none"
                                />
                                {errors.password && <p className="mt-1 text-xs text-red-600">{errors.password}</p>}
                            </div>

                            <div>
                                <label
                                    htmlFor="password_confirmation"
                                    className="block text-sm font-medium text-slate-700"
                                >
                                    Confirm Password
                                </label>
                                <input
                                    id="password_confirmation"
                                    name="password_confirmation"
                                    type="password"
                                    required
                                    minLength={8}
                                    autoComplete="new-password"
                                    className="mt-1 block w-full rounded-md border border-slate-300 px-3 py-2 text-sm shadow-xs focus:border-slate-900 focus:outline-none"
                                />
                            </div>

                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-slate-900 px-4 py-2 text-sm font-medium text-white hover:bg-slate-800 disabled:opacity-50"
                            >
                                {processing ? 'Creating account...' : 'Accept invitation'}
                            </button>
                        </>
                    )}
                </Form>
            </div>
        </div>
    );
}
