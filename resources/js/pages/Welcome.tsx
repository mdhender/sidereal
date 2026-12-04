import { GlobeAltIcon, RocketLaunchIcon, ShieldCheckIcon } from '@heroicons/react/20/solid';
import { Head, usePage } from '@inertiajs/react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Divider } from '@/components/catalyst/divider';
import { Subheading } from '@/components/catalyst/heading';
import { Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';
import type { SharedProps } from '@/types';

type WelcomeProps = {
    laravelVersion: string;
};

export default function Welcome({ laravelVersion }: WelcomeProps) {
    const { auth } = usePage<SharedProps>().props;

    return (
        <AppLayout>
            <Head title="A galaxy awaits · Sidereal Dominion" />

            <section className="py-6 sm:py-10">
                <Badge color="cyan">Play by email · Turn-based strategy</Badge>

                <h1 className="mt-4 max-w-2xl text-4xl font-semibold tracking-tight text-zinc-950 sm:text-5xl dark:text-white">
                    Explore. Expand.
                    <br />
                    Shape the galaxy.
                </h1>

                <p className="mt-4 max-w-2xl text-base/7 text-zinc-600 dark:text-zinc-400">
                    Sidereal Dominion is a multiplayer game of interstellar civilization — exploration, economics,
                    diplomacy, and conflict. Join an invited game, command your species, and discover what lies beyond
                    your home system.
                </p>

                <div className="mt-8 flex flex-wrap items-center gap-3">
                    {auth.user ? (
                        <>
                            <Button href="/dashboard">Go to Dashboard</Button>
                            <Button outline href="/games">
                                Browse Games
                            </Button>
                        </>
                    ) : (
                        <Button href="/login">Sign in</Button>
                    )}
                </div>
            </section>

            <Divider className="my-8" />

            <section aria-label="Workspaces">
                <Subheading>A galaxy awaits</Subheading>
                <Text className="mt-1">
                    Whether you host the service, run a campaign, or lead a starfaring species, Sidereal Dominion gives
                    each role its own workspace.
                </Text>

                <div className="mt-6 grid gap-6 sm:grid-cols-3">
                    <div className="flex flex-col justify-between rounded-xl border border-zinc-950/10 bg-zinc-50/50 p-6 dark:border-white/10 dark:bg-white/[0.02]">
                        <div>
                            <div className="flex items-center gap-2.5 text-zinc-950 dark:text-white">
                                <ShieldCheckIcon className="size-5 text-zinc-500 dark:text-zinc-400" />
                                <Subheading level={3}>Administration</Subheading>
                            </div>
                            <Text className="mt-2">Manage the hosting service, user accounts, and invitations.</Text>
                        </div>
                        <div className="mt-6">
                            {auth.can.manageApp ? (
                                <Button outline href="/admin/users">
                                    Open
                                </Button>
                            ) : !auth.user ? (
                                <Button outline href="/login">
                                    Sign in
                                </Button>
                            ) : (
                                <Badge color="zinc">Admin access required</Badge>
                            )}
                        </div>
                    </div>

                    <div className="flex flex-col justify-between rounded-xl border border-zinc-950/10 bg-zinc-50/50 p-6 dark:border-white/10 dark:bg-white/[0.02]">
                        <div>
                            <div className="flex items-center gap-2.5 text-zinc-950 dark:text-white">
                                <GlobeAltIcon className="size-5 text-zinc-500 dark:text-zinc-400" />
                                <Subheading level={3}>Gamemaster</Subheading>
                            </div>
                            <Text className="mt-2">Create and run a game, invite players, and oversee campaigns.</Text>
                        </div>
                        <div className="mt-6">
                            {auth.can.createGames ? (
                                <Button outline href="/games">
                                    Open
                                </Button>
                            ) : !auth.user ? (
                                <Button outline href="/login">
                                    Sign in
                                </Button>
                            ) : (
                                <Badge color="zinc">Game Master access required</Badge>
                            )}
                        </div>
                    </div>

                    <div className="flex flex-col justify-between rounded-xl border border-zinc-950/10 bg-zinc-50/50 p-6 dark:border-white/10 dark:bg-white/[0.02]">
                        <div>
                            <div className="flex items-center gap-2.5 text-zinc-950 dark:text-white">
                                <RocketLaunchIcon className="size-5 text-zinc-500 dark:text-zinc-400" />
                                <Subheading level={3}>Player</Subheading>
                            </div>
                            <Text className="mt-2">Explore your species, colonies, fleets, and known space.</Text>
                        </div>
                        <div className="mt-6">
                            {auth.user ? (
                                <Button outline href="/dashboard">
                                    Open
                                </Button>
                            ) : (
                                <Button outline href="/login">
                                    Sign in
                                </Button>
                            )}
                        </div>
                    </div>
                </div>
            </section>

            <footer className="mt-12 border-t border-zinc-950/5 pt-6 text-xs text-zinc-500 dark:border-white/5 dark:text-zinc-400">
                Sidereal Dominion · Powered by Laravel for Go v{laravelVersion}
            </footer>
        </AppLayout>
    );
}
