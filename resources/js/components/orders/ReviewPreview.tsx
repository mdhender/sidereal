import {
    CheckCircleIcon,
    ClipboardDocumentCheckIcon,
    ClipboardDocumentIcon,
    ExclamationCircleIcon,
    ExclamationTriangleIcon,
} from '@heroicons/react/16/solid';
import { useState } from 'react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Subheading } from '@/components/catalyst/heading';
import { Text } from '@/components/catalyst/text';
import type { OrderEntry, OrderPhase, OrderValidationIssue, OrderWorkbenchState } from '@/types';
import {
    buildCanonicalPreviewText,
    collectDraftBuiltShips,
    formatOrderLine,
    type WorkbenchBudgetSummary,
} from './calculations';

type ReviewPreviewProps = {
    workbench: OrderWorkbenchState;
    orders: OrderEntry[];
    budget: WorkbenchBudgetSummary;
    hasUnsavedChanges: boolean;
    onJumpToPhase: (phase: OrderPhase) => void;
};

const PHASE_LABELS: { key: OrderPhase; label: string }[] = [
    { key: 'combat', label: '1. Combat' },
    { key: 'pre_departure', label: '2. Pre-Departure' },
    { key: 'jumps', label: '3. Jumps' },
    { key: 'production', label: '4. Production' },
    { key: 'post_arrival', label: '5. Post-Arrival' },
    { key: 'strikes', label: '6. Strikes' },
];

export function ReviewPreview({ workbench, orders, budget, hasUnsavedChanges, onJumpToPhase }: ReviewPreviewProps) {
    const [mode, setMode] = useState<'summary' | 'canonical'>('summary');
    const [copied, setCopied] = useState(false);

    const previewText =
        !hasUnsavedChanges && workbench.preview_text.trim().length > 0
            ? workbench.preview_text
            : buildCanonicalPreviewText(orders, workbench);

    async function handleCopy() {
        try {
            await navigator.clipboard.writeText(previewText);
            setCopied(true);
            setTimeout(() => setCopied(false), 2000);
        } catch {
            setCopied(false);
        }
    }

    const serverErrors = workbench.validation.errors;
    const serverWarnings = workbench.validation.warnings;

    const builtShipRefs = new Map<string, string>();
    for (const s of collectDraftBuiltShips(workbench, orders, 'post_arrival')) {
        builtShipRefs.set(s.name.toUpperCase(), s.shipRef);
    }

    function renderIssueRow(issue: OrderValidationIssue, idx: number) {
        const isErr = issue.severity === 'error';
        return (
            <li
                key={`${issue.severity}-${issue.phase}-${issue.seq}-${idx}`}
                className={`flex flex-wrap items-center justify-between gap-2 rounded-lg border px-3.5 py-2.5 text-sm ${
                    isErr
                        ? 'border-red-200 bg-red-50 text-red-900 dark:border-red-500/30 dark:bg-red-950/30 dark:text-red-200'
                        : 'border-amber-200 bg-amber-50 text-amber-900 dark:border-amber-500/30 dark:bg-amber-950/30 dark:text-amber-200'
                }`}
            >
                <div className="flex items-start gap-2">
                    {isErr ? (
                        <ExclamationCircleIcon className="mt-0.5 size-4 shrink-0 text-red-600" />
                    ) : (
                        <ExclamationTriangleIcon className="mt-0.5 size-4 shrink-0 text-amber-600" />
                    )}
                    <div>
                        <span className="font-medium capitalize">{issue.phase.replace('_', '-')}</span>
                        {issue.kind && <span className="mx-1.5 font-mono text-xs opacity-75">({issue.kind})</span>}
                        <span>{issue.message}</span>
                    </div>
                </div>
                {PHASE_LABELS.some((p) => p.key === issue.phase) && (
                    <button
                        type="button"
                        onClick={() => onJumpToPhase(issue.phase as OrderPhase)}
                        className="text-xs font-medium underline underline-offset-2 hover:opacity-80"
                    >
                        Go to phase
                    </button>
                )}
            </li>
        );
    }

    return (
        <div className="space-y-6">
            {workbench.rejected_orders.length > 0 && (
                <section className="rounded-xl border border-red-200 bg-red-50 p-5 dark:border-red-500/30 dark:bg-red-950/30">
                    <Subheading className="text-red-950 dark:text-red-100">
                        Engine-Rejected Orders ({workbench.rejected_orders.length})
                    </Subheading>
                    <Text className="mt-1 text-red-800 dark:text-red-200">
                        The game engine ignored these orders when Turn {workbench.turn.turn_no} ran.
                    </Text>
                    <ul className="mt-3 space-y-2">
                        {workbench.rejected_orders.map((rej, idx) => (
                            <li
                                key={`${rej.order_id}-${idx}`}
                                className="rounded-lg border border-red-200 bg-white px-3.5 py-2.5 text-sm dark:border-red-500/20 dark:bg-zinc-900"
                            >
                                <div className="font-mono text-xs text-zinc-700 dark:text-zinc-300">{rej.line}</div>
                                <div className="mt-1 text-xs font-medium text-red-700 dark:text-red-300">
                                    {rej.reason}
                                </div>
                            </li>
                        ))}
                    </ul>
                </section>
            )}

            <section className="rounded-xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-zinc-900">
                <div className="flex flex-wrap items-center justify-between gap-3">
                    <div>
                        <Subheading>Preflight Validation</Subheading>
                        <Text className="mt-0.5">
                            {hasUnsavedChanges
                                ? 'Save your draft to run server preflight checks on your latest edits.'
                                : 'Checked against your species state as of the start of this turn.'}
                        </Text>
                    </div>
                    <div className="flex items-center gap-2">
                        {serverErrors.length === 0 ? (
                            <Badge color="emerald">
                                <CheckCircleIcon className="size-3.5" />0 errors
                            </Badge>
                        ) : (
                            <Badge color="red">{serverErrors.length} errors</Badge>
                        )}
                        {serverWarnings.length > 0 && <Badge color="amber">{serverWarnings.length} warnings</Badge>}
                    </div>
                </div>

                {(serverErrors.length > 0 || serverWarnings.length > 0) && (
                    <ul className="mt-4 space-y-2">
                        {serverErrors.map(renderIssueRow)}
                        {serverWarnings.map(renderIssueRow)}
                    </ul>
                )}
            </section>

            <div className="flex flex-wrap items-center justify-between gap-3">
                <div className="inline-flex rounded-lg border border-zinc-200 bg-zinc-50 p-1 dark:border-zinc-800 dark:bg-zinc-900">
                    <button
                        type="button"
                        onClick={() => setMode('summary')}
                        className={`rounded-md px-3 py-1.5 text-sm font-medium transition ${
                            mode === 'summary'
                                ? 'bg-white text-zinc-900 shadow-xs dark:bg-zinc-800 dark:text-white'
                                : 'text-zinc-600 hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-white'
                        }`}
                    >
                        Structured Summary
                    </button>
                    <button
                        type="button"
                        onClick={() => setMode('canonical')}
                        className={`rounded-md px-3 py-1.5 text-sm font-medium transition ${
                            mode === 'canonical'
                                ? 'bg-white text-zinc-900 shadow-xs dark:bg-zinc-800 dark:text-white'
                                : 'text-zinc-600 hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-white'
                        }`}
                    >
                        Canonical Order Text
                    </button>
                </div>

                {mode === 'canonical' && (
                    <div className="flex items-center gap-2">
                        {hasUnsavedChanges && <Badge color="amber">Unsaved preview</Badge>}
                        <Button outline type="button" onClick={handleCopy}>
                            {copied ? <ClipboardDocumentCheckIcon /> : <ClipboardDocumentIcon />}
                            {copied ? 'Copied' : 'Copy Orders'}
                        </Button>
                    </div>
                )}
            </div>

            {mode === 'canonical' ? (
                <div className="overflow-x-auto rounded-xl border border-zinc-200 bg-zinc-950 p-5 text-zinc-100 dark:border-zinc-800">
                    <pre className="font-mono text-xs/5 whitespace-pre">{previewText}</pre>
                </div>
            ) : (
                <div className="space-y-4">
                    <div className="grid gap-3 sm:grid-cols-3">
                        <div className="rounded-xl border border-zinc-200 bg-white p-4 dark:border-zinc-800 dark:bg-zinc-900">
                            <div className="text-xs font-medium text-zinc-500 dark:text-zinc-400">Total Orders</div>
                            <div className="mt-1 text-2xl font-semibold tabular-nums text-zinc-900 dark:text-white">
                                {orders.length}
                            </div>
                        </div>
                        <div className="rounded-xl border border-zinc-200 bg-white p-4 dark:border-zinc-800 dark:bg-zinc-900">
                            <div className="text-xs font-medium text-zinc-500 dark:text-zinc-400">
                                Est. Treasury Draw
                            </div>
                            <div className="mt-1 text-2xl font-semibold tabular-nums text-zinc-900 dark:text-white">
                                {budget.totalTreasuryDraw.toLocaleString()} EUs
                            </div>
                        </div>
                        <div className="rounded-xl border border-zinc-200 bg-white p-4 dark:border-zinc-800 dark:bg-zinc-900">
                            <div className="text-xs font-medium text-zinc-500 dark:text-zinc-400">
                                Projected Treasury
                            </div>
                            <div
                                className={`mt-1 text-2xl font-semibold tabular-nums ${
                                    budget.projectedTreasury < 0
                                        ? 'text-red-600 dark:text-red-400'
                                        : 'text-zinc-900 dark:text-white'
                                }`}
                            >
                                {budget.projectedTreasury.toLocaleString()} EUs
                            </div>
                        </div>
                    </div>

                    {PHASE_LABELS.map((phase) => {
                        const phaseOrders = orders.filter((o) => o.phase === phase.key);
                        return (
                            <section
                                key={phase.key}
                                className="rounded-xl border border-zinc-200 bg-white p-5 dark:border-zinc-800 dark:bg-zinc-900"
                            >
                                <div className="flex items-center justify-between gap-2">
                                    <div className="flex items-center gap-2">
                                        <Subheading>{phase.label}</Subheading>
                                        <Badge color={phaseOrders.length > 0 ? 'zinc' : 'zinc'}>
                                            {phaseOrders.length}
                                        </Badge>
                                    </div>
                                    <button
                                        type="button"
                                        onClick={() => onJumpToPhase(phase.key)}
                                        className="text-xs font-medium text-zinc-600 hover:text-zinc-900 dark:text-zinc-400 dark:hover:text-white"
                                    >
                                        Edit phase
                                    </button>
                                </div>

                                {phaseOrders.length === 0 ? (
                                    <p className="mt-2 text-sm text-zinc-500 dark:text-zinc-400">
                                        No orders queued in this phase.
                                    </p>
                                ) : (
                                    <ol className="mt-3 divide-y divide-zinc-200 rounded-lg border border-zinc-200 dark:divide-zinc-800 dark:border-zinc-800">
                                        {phaseOrders.map((ord, idx) => {
                                            const colIdx =
                                                phase.key === 'production'
                                                    ? (ord.producing_nampla_idx ?? ord.nampla_idx)
                                                    : null;
                                            const col =
                                                colIdx !== null && colIdx !== undefined
                                                    ? workbench.colonies.find((c) => c.idx === colIdx)
                                                    : null;
                                            return (
                                                <li
                                                    key={ord.client_id ?? ord.id ?? idx}
                                                    className="px-3.5 py-2.5 text-sm"
                                                >
                                                    <div className="flex flex-wrap items-center gap-2.5">
                                                        <span className="font-mono text-xs text-zinc-400">
                                                            {idx + 1}.
                                                        </span>
                                                        {col && (
                                                            <Badge color="zinc" className="text-xs">
                                                                PL {col.name}
                                                            </Badge>
                                                        )}
                                                        <span className="font-mono text-xs text-zinc-900 dark:text-zinc-100">
                                                            {formatOrderLine(ord, workbench, builtShipRefs)}
                                                        </span>
                                                    </div>
                                                    {ord.kind.toLowerCase() === 'message' && ord.message_text && (
                                                        <div className="mt-1.5 ml-6 rounded-md border border-zinc-200 bg-zinc-50 px-2.5 py-1.5 font-mono text-xs whitespace-pre-wrap text-zinc-700 dark:border-zinc-800 dark:bg-zinc-950 dark:text-zinc-300">
                                                            {ord.message_text}
                                                        </div>
                                                    )}
                                                </li>
                                            );
                                        })}
                                    </ol>
                                )}
                            </section>
                        );
                    })}
                </div>
            )}
        </div>
    );
}
