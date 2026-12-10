import {
    ArrowLeftIcon,
    CheckCircleIcon,
    ClockIcon,
    ExclamationTriangleIcon,
    EyeIcon,
    ForwardIcon,
    LockClosedIcon,
    LockOpenIcon,
    PlayIcon,
    RocketLaunchIcon,
} from '@heroicons/react/16/solid';
import { Form, Head } from '@inertiajs/react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Divider } from '@/components/catalyst/divider';
import { Heading, Subheading } from '@/components/catalyst/heading';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/catalyst/table';
import { Text } from '@/components/catalyst/text';
import AppLayout from '@/layouts/AppLayout';
import type { Game, OrderSubmissionStatus, TurnStageView, TurnWorkflowState } from '@/types';

type GamesTurnsProps = {
    game: Game;
    workflow: TurnWorkflowState;
};

function formatTimestamp(iso: string | null): string {
    if (!iso) {
        return '—';
    }
    return new Date(iso).toLocaleString();
}

function stageBadgeColor(status: TurnStageView['status']): 'emerald' | 'amber' | 'zinc' {
    switch (status) {
        case 'completed':
            return 'emerald';
        case 'next':
            return 'amber';
        case 'pending':
            return 'zinc';
    }
}

function stageBadgeLabel(status: TurnStageView['status']): string {
    switch (status) {
        case 'completed':
            return 'Completed';
        case 'next':
            return 'Next';
        case 'pending':
            return 'Pending';
    }
}

function submissionBadge(sub: OrderSubmissionStatus): { color: 'emerald' | 'sky' | 'amber' | 'zinc'; label: string } {
    switch (sub.status) {
        case 'submitted':
            return { color: 'emerald', label: `Submitted (Rev #${sub.revision_no})` };
        case 'draft':
            return { color: 'sky', label: 'Draft only (will use defaults)' };
        case 'withdrawn':
            return { color: 'amber', label: 'Withdrawn (will use defaults)' };
        default:
            return { color: 'zinc', label: 'Not started (will use defaults)' };
    }
}

export default function Turns({ game, workflow }: GamesTurnsProps) {
    const currentTurnNo = workflow.current_turn?.turn_no ?? 0;
    const isLocked = workflow.active_run !== null;
    const submittedCount = workflow.order_submissions.filter((s) => s.status === 'submitted').length;

    return (
        <AppLayout>
            <Head title={`Turn Processing · ${game.name}`} />

            <div className="flex flex-wrap items-start justify-between gap-4">
                <div>
                    <p className="text-xs/6 font-medium text-zinc-500 dark:text-zinc-400">
                        Games / {game.name} / Turns
                    </p>
                    <div className="mt-1 flex flex-wrap items-center gap-3">
                        <Heading>Turn Processing</Heading>
                        {workflow.current_turn && (
                            <Badge color={workflow.can_approve_release ? 'emerald' : isLocked ? 'amber' : 'zinc'}>
                                {workflow.can_approve_release
                                    ? `Turn ${currentTurnNo} · Ready for Review`
                                    : isLocked
                                      ? `Turn ${currentTurnNo} · Locked (${workflow.completed_stages}/${workflow.total_stages})`
                                      : currentTurnNo === 0
                                        ? 'Turn 0 · Setup'
                                        : `Turn ${currentTurnNo} · Open`}
                            </Badge>
                        )}
                    </div>
                    <Text className="mt-1">
                        Lock the current turn, step through the {workflow.total_stages} processing stages, review the
                        turn reports, and approve &amp; release the next turn to players.
                    </Text>
                </div>

                <div className="flex flex-wrap items-center gap-2">
                    <Button outline href={`/games/${game.id}/species`}>
                        Manage Species
                    </Button>
                    <Button outline href={`/games/${game.id}`}>
                        <ArrowLeftIcon />
                        Back to Game
                    </Button>
                </div>
            </div>

            {!game.galaxy_committed_at && (
                <div className="mt-6 rounded-xl border border-amber-200 bg-amber-50 p-4 text-sm text-amber-900 dark:border-amber-500/30 dark:bg-amber-950/30 dark:text-amber-200">
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <p>Commit the galaxy before locking Turn 0 and starting the turn processing sequence.</p>
                        <Button outline href={`/games/${game.id}/galaxy`}>
                            Manage Galaxy
                        </Button>
                    </div>
                </div>
            )}

            {workflow.current_turn && (
                <div className="mt-6 rounded-xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-zinc-900">
                    <div className="flex flex-wrap items-start justify-between gap-4">
                        <div>
                            <Subheading>
                                {isLocked
                                    ? `Turn ${currentTurnNo} — Run #${workflow.active_run?.run_no}`
                                    : `Step 1: Lock Turn ${currentTurnNo}`}
                            </Subheading>
                            <Text className="mt-1">
                                {!isLocked && currentTurnNo === 0 && (
                                    <>
                                        Locking Turn 0 freezes species attributes and starting tech levels so you can
                                        run the turn sequence and generate initial reports for review.
                                    </>
                                )}
                                {!isLocked && currentTurnNo > 0 && (
                                    <>
                                        Locking Turn {currentTurnNo} freezes player orders and begins the{' '}
                                        {workflow.total_stages}-stage turn processing sequence.
                                    </>
                                )}
                                {isLocked && workflow.can_advance && workflow.next_stage && (
                                    <>
                                        Turn {currentTurnNo} is locked. Run all stages at once, or step through them one
                                        at a time—next up is{' '}
                                        <span className="font-medium text-zinc-900 dark:text-white">
                                            {workflow.next_stage.label}
                                        </span>
                                        .
                                    </>
                                )}
                                {isLocked && workflow.can_approve_release && (
                                    <>
                                        All {workflow.total_stages} stages have completed. Review the turn reports
                                        below, then approve &amp; release Turn {currentTurnNo + 1}.
                                    </>
                                )}
                            </Text>
                        </div>

                        <div className="flex flex-wrap items-center gap-2">
                            {workflow.can_lock && (
                                <Form action={`/games/${game.id}/turns/lock`} method="post">
                                    {({ processing, errors }) => (
                                        <div className="flex flex-col items-end gap-1">
                                            <Button type="submit" color="dark/zinc" disabled={processing}>
                                                <LockClosedIcon />
                                                {processing
                                                    ? `Locking Turn ${currentTurnNo}...`
                                                    : `Lock Turn ${currentTurnNo}`}
                                            </Button>
                                            {errors.turn && <p className="text-xs text-red-600">{errors.turn}</p>}
                                        </div>
                                    )}
                                </Form>
                            )}

                            {workflow.can_advance && (
                                <Form action={`/games/${game.id}/turns/stages/all`} method="post">
                                    {({ processing, errors }) => (
                                        <div className="flex flex-col items-end gap-1">
                                            <Button type="submit" color="dark/zinc" disabled={processing}>
                                                <ForwardIcon />
                                                {processing ? 'Running all stages...' : 'Run all stages'}
                                            </Button>
                                            {errors.turn && <p className="text-xs text-red-600">{errors.turn}</p>}
                                        </div>
                                    )}
                                </Form>
                            )}

                            {workflow.can_advance && workflow.next_stage && (
                                <Form action={`/games/${game.id}/turns/stages`} method="post">
                                    {({ processing, errors }) => (
                                        <div className="flex flex-col items-end gap-1">
                                            <Button type="submit" outline disabled={processing}>
                                                <PlayIcon />
                                                {processing
                                                    ? `Running ${workflow.next_stage?.label}...`
                                                    : `Run ${workflow.next_stage?.label}`}
                                            </Button>
                                            {errors.turn && <p className="text-xs text-red-600">{errors.turn}</p>}
                                        </div>
                                    )}
                                </Form>
                            )}

                            {workflow.can_unlock && (
                                <Form action={`/games/${game.id}/turns/lock`} method="delete">
                                    {({ processing }) => (
                                        <Button type="submit" outline disabled={processing}>
                                            <LockOpenIcon />
                                            {processing ? 'Unlocking...' : `Unlock Turn ${currentTurnNo}`}
                                        </Button>
                                    )}
                                </Form>
                            )}
                        </div>
                    </div>

                    <Divider className="my-6" />

                    <div>
                        <div className="mb-3 flex items-center justify-between">
                            <Subheading>
                                Turn Stages ({workflow.completed_stages}/{workflow.total_stages})
                            </Subheading>
                            {workflow.active_run && (
                                <span className="text-xs text-zinc-500 dark:text-zinc-400">
                                    Engine {workflow.active_run.engine_version} · Started{' '}
                                    {formatTimestamp(workflow.active_run.started_at)}
                                </span>
                            )}
                        </div>

                        <ol className="divide-y divide-zinc-200 rounded-lg border border-zinc-200 dark:divide-zinc-800 dark:border-zinc-800">
                            {workflow.stages.map((stage) => (
                                <li
                                    key={stage.key}
                                    className="flex flex-wrap items-start justify-between gap-4 px-4 py-3.5 sm:flex-nowrap"
                                >
                                    <div className="flex min-w-0 flex-1 items-start gap-3">
                                        <span className="mt-0.5 flex size-6 shrink-0 items-center justify-center rounded-full border border-zinc-300 text-xs font-semibold text-zinc-700 dark:border-zinc-700 dark:text-zinc-300">
                                            {stage.status === 'completed' ? (
                                                <CheckCircleIcon className="size-4 text-emerald-600" />
                                            ) : stage.status === 'next' ? (
                                                <ClockIcon className="size-4 text-amber-600" />
                                            ) : (
                                                stage.seq
                                            )}
                                        </span>
                                        <div className="min-w-0 flex-1">
                                            <div className="flex items-center gap-2">
                                                <span className="text-sm font-medium text-zinc-900 dark:text-white">
                                                    {stage.seq}. {stage.label}
                                                </span>
                                                <Badge color={stageBadgeColor(stage.status)}>
                                                    {stageBadgeLabel(stage.status)}
                                                </Badge>
                                            </div>
                                            <p className="mt-0.5 text-xs text-zinc-500 dark:text-zinc-400">
                                                {stage.description}
                                            </p>
                                            {stage.step?.output && (
                                                <p className="mt-1.5 whitespace-pre-wrap rounded bg-zinc-50 px-2.5 py-1.5 font-mono text-xs text-zinc-700 dark:bg-zinc-800/60 dark:text-zinc-300">
                                                    {stage.step.output}
                                                </p>
                                            )}
                                        </div>
                                    </div>

                                    {stage.step?.ended_at && (
                                        <span className="shrink-0 text-xs text-zinc-500 dark:text-zinc-400">
                                            {formatTimestamp(stage.step.ended_at)}
                                        </span>
                                    )}
                                </li>
                            ))}
                        </ol>
                    </div>
                </div>
            )}

            {workflow.current_turn && currentTurnNo > 0 && workflow.order_submissions.length > 0 && (
                <div className="mt-6 rounded-xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-zinc-900">
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <div>
                            <Subheading>Turn {currentTurnNo} Order Submissions</Subheading>
                            <Text className="mt-1">
                                {isLocked
                                    ? 'Orders bound to this run. Species without an active submission run engine default orders.'
                                    : 'Locking binds each species’ latest submitted revision. Everyone else runs engine default orders.'}
                            </Text>
                        </div>
                        <Badge color={submittedCount === workflow.order_submissions.length ? 'emerald' : 'amber'}>
                            {submittedCount}/{workflow.order_submissions.length} submitted
                        </Badge>
                    </div>
                    <Table className="mt-4" dense>
                        <TableHead>
                            <TableRow>
                                <TableHeader>Species</TableHeader>
                                <TableHeader>Status</TableHeader>
                                <TableHeader>Last Submitted</TableHeader>
                                <TableHeader className="text-right">Orders</TableHeader>
                                <TableHeader className="text-right">Warnings</TableHeader>
                                <TableHeader />
                            </TableRow>
                        </TableHead>
                        <TableBody>
                            {workflow.order_submissions.map((sub) => (
                                <TableRow key={sub.species_id}>
                                    <TableCell>
                                        <div className="font-medium">
                                            #{sub.species_no} {sub.name}
                                        </div>
                                        {sub.user_name && (
                                            <div className="text-xs text-zinc-500 dark:text-zinc-400">
                                                {sub.user_name}
                                            </div>
                                        )}
                                    </TableCell>
                                    <TableCell>
                                        <Badge color={submissionBadge(sub).color}>{submissionBadge(sub).label}</Badge>
                                    </TableCell>
                                    <TableCell>{formatTimestamp(sub.submitted_at)}</TableCell>
                                    <TableCell className="text-right tabular-nums">
                                        {sub.status === 'submitted' ? sub.order_count : '—'}
                                    </TableCell>
                                    <TableCell className="text-right tabular-nums">
                                        {sub.status !== 'submitted' ? (
                                            '—'
                                        ) : sub.warning_count > 0 ? (
                                            <span className="inline-flex items-center gap-1 text-amber-700 dark:text-amber-300">
                                                <ExclamationTriangleIcon className="size-3.5" />
                                                {sub.warning_count}
                                            </span>
                                        ) : (
                                            '0'
                                        )}
                                    </TableCell>
                                    <TableCell className="text-right">
                                        <Button
                                            plain
                                            href={`/games/${game.id}/turns/${currentTurnNo}/orders/${sub.species_id}`}
                                        >
                                            <EyeIcon />
                                            Inspect
                                        </Button>
                                    </TableCell>
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                </div>
            )}

            {workflow.can_approve_release && (
                <div className="mt-6 rounded-xl border border-emerald-200 bg-emerald-50 p-6 dark:border-emerald-500/30 dark:bg-emerald-950/30">
                    <div className="flex flex-wrap items-center justify-between gap-4">
                        <div>
                            <Subheading className="text-emerald-950 dark:text-emerald-100">
                                Review Complete — Approve &amp; Release Turn {currentTurnNo + 1}
                            </Subheading>
                            <Text className="mt-1 text-emerald-800 dark:text-emerald-200">
                                Turn reports have been generated. Review the species reports below, then approve to
                                advance the turn from {currentTurnNo} to {currentTurnNo + 1} and unlock players.
                            </Text>
                        </div>

                        <Form action={`/games/${game.id}/turns/release`} method="post">
                            {({ processing, errors }) => (
                                <div className="flex flex-col items-end gap-1">
                                    <Button type="submit" color="emerald" disabled={processing}>
                                        <RocketLaunchIcon />
                                        {processing
                                            ? `Releasing Turn ${currentTurnNo + 1}...`
                                            : `Approve & Release Turn ${currentTurnNo + 1}`}
                                    </Button>
                                    {errors.turn && <p className="text-xs text-red-600">{errors.turn}</p>}
                                </div>
                            )}
                        </Form>
                    </div>

                    {workflow.report_species.length > 0 && (
                        <div className="mt-4 border-t border-emerald-200 pt-4 dark:border-emerald-500/30">
                            <p className="text-xs font-semibold uppercase tracking-wider text-emerald-900 dark:text-emerald-200">
                                Turn {currentTurnNo} Reports for Review
                            </p>
                            <div className="mt-2.5 flex flex-wrap gap-2">
                                {workflow.report_species.map((sp) => (
                                    <Button
                                        key={sp.species_id}
                                        outline
                                        href={`/games/${game.id}/turns/${currentTurnNo}/reports/${sp.species_id}`}
                                    >
                                        #{sp.species_no} {sp.name}
                                    </Button>
                                ))}
                            </div>
                        </div>
                    )}
                </div>
            )}

            {workflow.past_turns.length > 0 && (
                <div className="mt-8">
                    <Subheading>Released Turns</Subheading>
                    <Table className="mt-3">
                        <TableHead>
                            <TableRow>
                                <TableHeader>Turn</TableHeader>
                                <TableHeader>Released At</TableHeader>
                                {workflow.released_report_species.length > 0 && <TableHeader>Reports</TableHeader>}
                            </TableRow>
                        </TableHead>
                        <TableBody>
                            {workflow.past_turns.map((turn) => (
                                <TableRow key={turn.id}>
                                    <TableCell className="font-medium">Turn {turn.turn_no}</TableCell>
                                    <TableCell>{formatTimestamp(turn.released_at)}</TableCell>
                                    {workflow.released_report_species.length > 0 && (
                                        <TableCell>
                                            <Button
                                                outline
                                                href={`/games/${game.id}/turns/${turn.turn_no}/reports/${workflow.released_report_species[0].species_id}`}
                                            >
                                                View Reports
                                            </Button>
                                        </TableCell>
                                    )}
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                </div>
            )}
        </AppLayout>
    );
}
