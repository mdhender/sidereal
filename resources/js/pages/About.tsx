import { ArrowTopRightOnSquareIcon, BookOpenIcon, CodeBracketIcon } from '@heroicons/react/20/solid';
import { Head } from '@inertiajs/react';
import { Badge } from '@/components/catalyst/badge';
import { Divider } from '@/components/catalyst/divider';
import { Subheading } from '@/components/catalyst/heading';
import { Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';

type AboutProps = {
    repositoryUrl: string;
};

export default function About({ repositoryUrl }: AboutProps) {
    return (
        <AppLayout>
            <Head title="About · Sidereal Dominion" />

            <section className="py-6 sm:py-10">
                <Badge color="cyan">History &amp; Heritage</Badge>

                <h1 className="mt-4 max-w-2xl text-4xl font-semibold tracking-tight text-zinc-950 sm:text-5xl dark:text-white">
                    About Sidereal Dominion
                </h1>

                <p className="mt-4 max-w-2xl text-base/7 text-zinc-600 dark:text-zinc-400">
                    Sidereal Dominion is a multiplayer, turn-based game of interstellar exploration, economic
                    development, diplomacy, and conflict, inspired by the classic play-by-email game Far Horizons.
                </p>
            </section>

            <Divider className="my-8" />

            <div className="grid gap-6 sm:grid-cols-2">
                <section className="flex flex-col justify-between rounded-xl border border-zinc-950/10 bg-zinc-50/50 p-6 dark:border-white/10 dark:bg-white/[0.02]">
                    <div>
                        <div className="flex items-center gap-2.5 text-zinc-950 dark:text-white">
                            <BookOpenIcon className="size-5 text-zinc-500 dark:text-zinc-400" />
                            <Subheading level={2}>Origins &amp; Design</Subheading>
                        </div>
                        <Text className="mt-3">
                            While drawing upon the traditions of play-by-mail gaming, Sidereal Dominion is an
                            independent reimagining built for the modern web.
                        </Text>
                        <Text className="mt-3">
                            Players manage their civilizations, compose orders, review turn results, and explore their
                            historical records through an integrated browser-based interface.
                        </Text>
                    </div>
                </section>

                <section className="flex flex-col justify-between rounded-xl border border-zinc-950/10 bg-zinc-50/50 p-6 dark:border-white/10 dark:bg-white/[0.02]">
                    <div>
                        <div className="flex items-center gap-2.5 text-zinc-950 dark:text-white">
                            <CodeBracketIcon className="size-5 text-zinc-500 dark:text-zinc-400" />
                            <Subheading level={2}>Open Source</Subheading>
                        </div>
                        <Text className="mt-3">
                            Sidereal Dominion is developed in the open. Browse the source code, follow development, or
                            report issues on GitHub.
                        </Text>
                    </div>
                    <div className="mt-6">
                        <a
                            href={repositoryUrl}
                            target="_blank"
                            rel="noopener noreferrer"
                            className="inline-flex items-center gap-2 rounded-lg border border-zinc-950/10 bg-white px-3.5 py-2 text-sm/6 font-semibold text-zinc-950 shadow-xs hover:bg-zinc-950/[0.025] dark:border-white/15 dark:bg-transparent dark:text-white dark:hover:bg-white/[0.05]"
                        >
                            <span>View on GitHub</span>
                            <ArrowTopRightOnSquareIcon className="size-4 text-zinc-500 dark:text-zinc-400" />
                        </a>
                    </div>
                </section>
            </div>
        </AppLayout>
    );
}
