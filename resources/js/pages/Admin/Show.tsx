import { ArchiveBoxIcon, GlobeAltIcon, QueueListIcon, UsersIcon } from '@heroicons/react/16/solid';
import { Head } from '@inertiajs/react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Divider } from '@/components/catalyst/divider';
import { Heading, Subheading } from '@/components/catalyst/heading';
import { Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';

type AdminStats = {
    accounts: number;
    pending_invitations: number;
    games: number;
    active_games: number;
    queued_jobs: number;
    failed_jobs: number;
};

type AdminShowProps = {
    stats: AdminStats;
};

function pluralize(count: number, singular: string, plural: string): string {
    return count === 1 ? `1 ${singular}` : `${count} ${plural}`;
}

export default function Show({ stats }: AdminShowProps) {
    const failedLabel =
        stats.failed_jobs === 0 ? 'No failed jobs' : pluralize(stats.failed_jobs, 'failed job', 'failed jobs');

    const statCards = [
        {
            name: 'Accounts',
            value: stats.accounts,
            detail: pluralize(stats.pending_invitations, 'pending invitation', 'pending invitations'),
            badgeColor: (stats.pending_invitations > 0 ? 'sky' : 'zinc') as 'sky' | 'zinc',
        },
        {
            name: 'Games',
            value: stats.games,
            detail: `${stats.active_games} active`,
            badgeColor: (stats.active_games > 0 ? 'emerald' : 'zinc') as 'emerald' | 'zinc',
        },
        {
            name: 'Jobs',
            value: stats.queued_jobs,
            detail: failedLabel,
            badgeColor: (stats.failed_jobs > 0 ? 'red' : 'zinc') as 'red' | 'zinc',
        },
    ];

    const actionCards = [
        {
            name: 'Accounts',
            description: 'Manage server access.',
            href: '/admin/users',
            icon: UsersIcon,
            disabled: false,
        },
        {
            name: 'Games',
            description: 'Inspect hosted games.',
            href: '/games',
            icon: GlobeAltIcon,
            disabled: false,
        },
        {
            name: 'Jobs',
            description: 'Review engine runs.',
            href: null,
            icon: QueueListIcon,
            disabled: true,
        },
        {
            name: 'Backups',
            description: 'Recovery checkpoints.',
            href: null,
            icon: ArchiveBoxIcon,
            disabled: true,
        },
    ];

    return (
        <AppLayout>
            <Head title="Administration" />

            <div>
                <p className="text-xs/6 font-medium text-zinc-500 dark:text-zinc-400">Administration / Overview</p>
                <Heading className="mt-1">Administration</Heading>
                <Text className="mt-1">Server operations and access management.</Text>
            </div>

            <div className="mt-8 grid gap-6 sm:grid-cols-3">
                {statCards.map((stat) => (
                    <div
                        key={stat.name}
                        className="rounded-xl border border-zinc-950/10 bg-white p-6 shadow-xs dark:border-white/10 dark:bg-zinc-900"
                    >
                        <Divider className="mb-4" soft />
                        <div className="text-sm/6 font-medium text-zinc-500 dark:text-zinc-400">{stat.name}</div>
                        <div className="mt-2 text-3xl/8 font-semibold tracking-tight text-zinc-950 dark:text-white">
                            {stat.value}
                        </div>
                        <div className="mt-3">
                            <Badge color={stat.badgeColor}>{stat.detail}</Badge>
                        </div>
                    </div>
                ))}
            </div>

            <div className="mt-10">
                <Subheading>Operations</Subheading>
                <div className="mt-4 grid gap-6 sm:grid-cols-2 lg:grid-cols-4">
                    {actionCards.map((card) => {
                        const Icon = card.icon;

                        return (
                            <section
                                key={card.name}
                                className={
                                    card.disabled
                                        ? 'flex flex-col justify-between rounded-xl border border-dashed border-zinc-950/15 bg-zinc-50/70 p-6 opacity-70 dark:border-white/15 dark:bg-zinc-900/50'
                                        : 'flex flex-col justify-between rounded-xl border border-zinc-950/10 bg-white p-6 shadow-xs dark:border-white/10 dark:bg-zinc-900'
                                }
                            >
                                <div>
                                    <div className="flex items-center justify-between gap-2">
                                        <div className="flex items-center gap-2.5">
                                            <Icon className="size-5 text-zinc-500 dark:text-zinc-400" />
                                            <Subheading>{card.name}</Subheading>
                                        </div>
                                        {card.disabled && <Badge color="zinc">Soon</Badge>}
                                    </div>
                                    <Text className="mt-2">{card.description}</Text>
                                </div>

                                <div className="mt-6">
                                    {card.href ? (
                                        <Button href={card.href} outline>
                                            Open
                                        </Button>
                                    ) : (
                                        <Button outline disabled>
                                            Open
                                        </Button>
                                    )}
                                </div>
                            </section>
                        );
                    })}
                </div>
            </div>
        </AppLayout>
    );
}
