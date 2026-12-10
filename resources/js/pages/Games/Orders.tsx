import {
    ArrowLeftIcon,
    CheckCircleIcon,
    ExclamationCircleIcon,
    ExclamationTriangleIcon,
    LockClosedIcon,
    PaperAirplaneIcon,
    PencilSquareIcon,
    TrashIcon,
} from '@heroicons/react/16/solid';
import { Head, router, usePage } from '@inertiajs/react';
import { useEffect, useMemo, useRef, useState } from 'react';
import { Badge } from '@/components/catalyst/badge';
import { Button } from '@/components/catalyst/button';
import { Dialog, DialogActions, DialogDescription, DialogTitle } from '@/components/catalyst/dialog';
import { Heading, Subheading } from '@/components/catalyst/heading';
import { Text } from '@/components/catalyst/text';
import { computeWorkbenchBudget, formatOrderLine } from '@/components/orders/calculations';
import { JumpsEditor } from '@/components/orders/JumpsEditor';
import { PhaseSequenceEditor } from '@/components/orders/PhaseSequenceEditor';
import { ProductionEditor } from '@/components/orders/ProductionEditor';
import { ReviewPreview } from '@/components/orders/ReviewPreview';
import { SpeciesContextSidebar } from '@/components/orders/SpeciesContextSidebar';
import AppLayout from '@/layouts/AppLayout';
import type { Game, OrderEntry, OrderPhase, OrderWorkbenchState, SharedProps } from '@/types';

type GamesOrdersProps = {
    game: Game;
    workbench: OrderWorkbenchState;
    canManage: boolean;
};

type ActiveTab = OrderPhase | 'review';

const PHASE_TABS: { key: OrderPhase; label: string; shortLabel: string }[] = [
    { key: 'combat', label: '1. Combat', shortLabel: 'Combat' },
    { key: 'pre_departure', label: '2. Pre-Departure', shortLabel: 'Pre-Dep' },
    { key: 'jumps', label: '3. Jumps', shortLabel: 'Jumps' },
    { key: 'production', label: '4. Production', shortLabel: 'Production' },
    { key: 'post_arrival', label: '5. Post-Arrival', shortLabel: 'Post-Arr' },
    { key: 'strikes', label: '6. Strikes', shortLabel: 'Strikes' },
];

function attachClientIds(entries: OrderEntry[], counter: { current: number }): OrderEntry[] {
    return entries.map((e) => ({
        ...e,
        client_id: e.client_id ?? `ord-${++counter.current}`,
    }));
}

function stripClientIds(entries: OrderEntry[]): OrderEntry[] {
    return entries.map((entry) => {
        const { client_id: _cid, formatted_line: _fl, ...rest } = entry;
        return rest;
    });
}

function formatDeadline(iso: string | null): string {
    if (!iso) {
        return 'No deadline set';
    }
    return new Date(iso).toLocaleString();
}

function revisionBadgeColor(
    status: 'none' | 'draft' | 'submitted' | 'withdrawn' | 'locked',
): 'zinc' | 'amber' | 'emerald' | 'sky' {
    switch (status) {
        case 'submitted':
            return 'emerald';
        case 'draft':
            return 'sky';
        case 'locked':
        case 'withdrawn':
            return 'amber';
        default:
            return 'zinc';
    }
}

export default function Orders({ game, workbench, canManage }: GamesOrdersProps) {
    const page = usePage<SharedProps & { errors?: Record<string, string> }>();
    const pageErrors = page.props.errors ?? {};

    const idCounter = useRef(0);
    const [orders, setOrders] = useState<OrderEntry[]>(() => attachClientIds(workbench.orders, idCounter));
    const [hasUnsavedChanges, setHasUnsavedChanges] = useState(false);
    const [saving, setSaving] = useState(false);
    const [submitting, setSubmitting] = useState(false);
    const [startingDraft, setStartingDraft] = useState(false);
    const [withdrawing, setWithdrawing] = useState(false);
    const [discarding, setDiscarding] = useState(false);

    const [withdrawOpen, setWithdrawOpen] = useState(false);
    const [discardOpen, setDiscardOpen] = useState(false);
    const [warnSubmitOpen, setWarnSubmitOpen] = useState(false);

    const [activeTab, setActiveTab] = useState<ActiveTab>(() => {
        if (!workbench.is_open_turn || workbench.is_locked) {
            return 'review';
        }
        return 'production';
    });

    const syncKey = `${workbench.turn.turn_no}:${workbench.revisions.working?.id ?? 'none'}:${workbench.revisions.working?.updated_at ?? ''}:${workbench.orders.length}`;
    useEffect(() => {
        setOrders(attachClientIds(workbench.orders, idCounter));
        setHasUnsavedChanges(false);
    }, [syncKey]);

    const workingRev = workbench.revisions.working;
    const activeSubmitted = workbench.revisions.active_submitted;
    const workingStatus = workingRev?.status ?? 'none';

    const isEditable =
        workbench.can_edit && (workingStatus === 'none' || workingStatus === 'draft' || workingStatus === 'withdrawn');
    const canStartCopyOnEdit = workbench.can_edit && workingStatus === 'submitted';

    const budget = useMemo(() => computeWorkbenchBudget(workbench, orders), [workbench, orders]);

    const errorsByPhase = useMemo(() => {
        const map = new Map<string, number>();
        for (const err of workbench.validation.errors) {
            map.set(err.phase, (map.get(err.phase) ?? 0) + 1);
        }
        return map;
    }, [workbench.validation.errors]);

    const warningsByPhase = useMemo(() => {
        const map = new Map<string, number>();
        for (const w of workbench.validation.warnings) {
            map.set(w.phase, (map.get(w.phase) ?? 0) + 1);
        }
        return map;
    }, [workbench.validation.warnings]);

    const localWarnings = useMemo(() => {
        const list: string[] = [];
        for (const col of workbench.colonies) {
            const cb = budget.byColony[col.idx];
            if (cb?.overCap && cb.maxSpend !== null) {
                list.push(`PL ${col.name} estimated spend (${cb.totalSpend}) exceeds its turn cap (${cb.maxSpend}).`);
            }
            if (cb?.overShipyards) {
                list.push(
                    `PL ${col.name} queues ${cb.shipyardsUsed} ship builds with only ${cb.shipyardsAvailable} shipyard(s).`,
                );
            }
        }
        if (budget.projectedTreasury < 0) {
            list.push(
                `Estimated treasury draw (${budget.totalTreasuryDraw} EUs) exceeds starting balance (${workbench.species.econ_units} EUs).`,
            );
        }
        if (budget.unorderedFtlShipIdxs.length > 0 && orders.length > 0) {
            list.push(`${budget.unorderedFtlShipIdxs.length} active FTL ship(s) currently have no jump order.`);
        }
        return list;
    }, [workbench.colonies, workbench.species.econ_units, budget, orders.length]);

    function handleAddOrder(draft: Omit<OrderEntry, 'seq'>) {
        const nextOrder: OrderEntry = {
            ...draft,
            seq: orders.filter((o) => o.phase === draft.phase).length + 1,
            client_id: `ord-${++idCounter.current}`,
        };
        setOrders((prev) => [...prev, nextOrder]);
        setHasUnsavedChanges(true);
    }

    function handleRemoveOrder(clientId: string) {
        setOrders((prev) => prev.filter((o) => o.client_id !== clientId));
        setHasUnsavedChanges(true);
    }

    function handleMoveProductionOrder(clientId: string, direction: 'up' | 'down', scopeColonyIdx: number | null) {
        setOrders((prev) => {
            const matchingIndices: number[] = [];
            prev.forEach((o, i) => {
                if (o.phase !== 'production' || o.kind === 'production') {
                    return;
                }
                const isDip = ['ally', 'enemy', 'neutral'].includes(o.kind.toLowerCase());
                if (scopeColonyIdx === null) {
                    if (isDip) {
                        matchingIndices.push(i);
                    }
                } else if (!isDip && (o.producing_nampla_idx ?? o.nampla_idx) === scopeColonyIdx) {
                    matchingIndices.push(i);
                }
            });
            const posInGroup = matchingIndices.findIndex((idx) => prev[idx].client_id === clientId);
            if (posInGroup === -1) {
                return prev;
            }
            const targetPos = direction === 'up' ? posInGroup - 1 : posInGroup + 1;
            if (targetPos < 0 || targetPos >= matchingIndices.length) {
                return prev;
            }
            const next = [...prev];
            const idxA = matchingIndices[posInGroup];
            const idxB = matchingIndices[targetPos];
            [next[idxA], next[idxB]] = [next[idxB], next[idxA]];
            return next;
        });
        setHasUnsavedChanges(true);
    }

    function handleMovePhaseOrder(
        phase: OrderPhase,
        clientId: string,
        direction: 'up' | 'down',
        excludeKinds: string[] = [],
    ) {
        setOrders((prev) => {
            const matchingIndices: number[] = [];
            prev.forEach((o, i) => {
                if (o.phase === phase && !excludeKinds.includes(o.kind.toLowerCase())) {
                    matchingIndices.push(i);
                }
            });
            const posInGroup = matchingIndices.findIndex((idx) => prev[idx].client_id === clientId);
            if (posInGroup === -1) {
                return prev;
            }
            const targetPos = direction === 'up' ? posInGroup - 1 : posInGroup + 1;
            if (targetPos < 0 || targetPos >= matchingIndices.length) {
                return prev;
            }
            const next = [...prev];
            const idxA = matchingIndices[posInGroup];
            const idxB = matchingIndices[targetPos];
            [next[idxA], next[idxB]] = [next[idxB], next[idxA]];
            return next;
        });
        setHasUnsavedChanges(true);
    }

    function handleToggleAuto(enabled: boolean) {
        setOrders((prev) => {
            const withoutAuto = prev.filter((o) => !(o.phase === 'post_arrival' && o.kind.toLowerCase() === 'auto'));
            if (!enabled) {
                return withoutAuto;
            }
            return [
                ...withoutAuto,
                {
                    phase: 'post_arrival',
                    kind: 'auto',
                    seq: withoutAuto.filter((o) => o.phase === 'post_arrival').length + 1,
                    client_id: `ord-${++idCounter.current}`,
                },
            ];
        });
        setHasUnsavedChanges(true);
    }

    function handleSaveDraft() {
        setSaving(true);
        router.put(
            `/games/${game.id}/orders/draft`,
            { orders: stripClientIds(orders) },
            {
                preserveScroll: true,
                onFinish: () => setSaving(false),
            },
        );
    }

    function handleStartCopyOnEdit() {
        setStartingDraft(true);
        router.post(
            `/games/${game.id}/orders/draft`,
            {},
            {
                preserveScroll: true,
                onFinish: () => setStartingDraft(false),
            },
        );
    }

    function executeSubmit() {
        setSubmitting(true);
        setWarnSubmitOpen(false);
        router.post(
            `/games/${game.id}/orders/submission`,
            { orders: stripClientIds(orders) },
            {
                preserveScroll: true,
                onError: () => {
                    setActiveTab('review');
                },
                onFinish: () => setSubmitting(false),
            },
        );
    }

    function handleClickSubmit() {
        const combinedWarnings = hasUnsavedChanges
            ? localWarnings
            : workbench.validation.warnings.map((w) => w.message);
        if (combinedWarnings.length > 0) {
            setWarnSubmitOpen(true);
            return;
        }
        executeSubmit();
    }

    function handleWithdraw() {
        setWithdrawing(true);
        router.delete(`/games/${game.id}/orders/submission`, {
            preserveScroll: true,
            onFinish: () => {
                setWithdrawing(false);
                setWithdrawOpen(false);
            },
        });
    }

    function handleDiscardDraft() {
        setDiscarding(true);
        router.delete(`/games/${game.id}/orders/draft`, {
            preserveScroll: true,
            onFinish: () => {
                setDiscarding(false);
                setDiscardOpen(false);
            },
        });
    }

    const headerBadgeStatus: 'none' | 'draft' | 'submitted' | 'withdrawn' | 'locked' = workbench.is_locked
        ? 'locked'
        : workingStatus;

    const headerBadgeLabel = workbench.is_locked
        ? `Locked${workbench.revisions.locked_revision_id && workingRev ? ` · Rev #${workingRev.revision_no}` : ' · Default Orders'}`
        : workingStatus === 'submitted' && workingRev
          ? `Submitted · Rev #${workingRev.revision_no}`
          : workingStatus === 'draft' && workingRev
            ? `Draft · Rev #${workingRev.revision_no}`
            : workingStatus === 'withdrawn' && workingRev
              ? `Withdrawn · Rev #${workingRev.revision_no}`
              : 'Not Started';

    const dimCombatPhases = workbench.ships.length === 0 && workbench.known_species.length === 0;
    const totalServerErrors = workbench.validation.errors.length;
    const totalServerWarnings = workbench.validation.warnings.length;

    return (
        <AppLayout>
            <Head title={`Turn ${workbench.turn.turn_no} Orders · SP ${workbench.species.name} · ${game.name}`} />

            <div className="flex flex-wrap items-start justify-between gap-4">
                <div>
                    <p className="text-xs/6 font-medium text-zinc-500 dark:text-zinc-400">
                        Games / {game.name} / Turn {workbench.turn.turn_no} Orders
                    </p>
                    <div className="mt-1 flex flex-wrap items-center gap-2.5">
                        <Heading>Turn {workbench.turn.turn_no} Orders</Heading>
                        <Badge color={revisionBadgeColor(headerBadgeStatus)}>{headerBadgeLabel}</Badge>
                        {totalServerErrors > 0 ? (
                            <Badge color="red">
                                <ExclamationCircleIcon className="size-3.5" />
                                {totalServerErrors} {totalServerErrors === 1 ? 'error' : 'errors'}
                            </Badge>
                        ) : (
                            <Badge color="emerald">
                                <CheckCircleIcon className="size-3.5" />0 errors
                            </Badge>
                        )}
                        {totalServerWarnings > 0 && (
                            <Badge color="amber">
                                <ExclamationTriangleIcon className="size-3.5" />
                                {totalServerWarnings} {totalServerWarnings === 1 ? 'warning' : 'warnings'}
                            </Badge>
                        )}
                    </div>
                    <Text className="mt-1">
                        SP {workbench.species.name} (#{workbench.species.species_no}) · Deadline:{' '}
                        {formatDeadline(workbench.turn.order_deadline_at)}
                    </Text>
                </div>

                <div className="flex flex-wrap items-center gap-2">
                    {isEditable && (
                        <>
                            {workingStatus === 'draft' && activeSubmitted && (
                                <Button outline type="button" onClick={() => setDiscardOpen(true)}>
                                    <TrashIcon />
                                    Discard Draft
                                </Button>
                            )}
                            <Button outline type="button" onClick={handleSaveDraft} disabled={saving || submitting}>
                                {saving ? 'Saving…' : hasUnsavedChanges ? 'Save Draft*' : 'Save Draft'}
                            </Button>
                            <Button
                                color="emerald"
                                type="button"
                                onClick={handleClickSubmit}
                                disabled={saving || submitting}
                            >
                                <PaperAirplaneIcon />
                                {submitting ? 'Submitting…' : 'Submit Orders'}
                            </Button>
                        </>
                    )}

                    {canStartCopyOnEdit && (
                        <>
                            <Button
                                color="dark/zinc"
                                type="button"
                                onClick={handleStartCopyOnEdit}
                                disabled={startingDraft}
                            >
                                <PencilSquareIcon />
                                {startingDraft ? 'Opening Draft…' : 'Edit Orders'}
                            </Button>
                            <Button outline type="button" onClick={() => setWithdrawOpen(true)}>
                                Withdraw
                            </Button>
                        </>
                    )}

                    <Button
                        outline
                        href={canManage && !workbench.can_edit ? `/games/${game.id}/turns` : `/games/${game.id}`}
                    >
                        <ArrowLeftIcon />
                        {canManage && !workbench.can_edit ? 'Back to Turns' : 'Back to Game'}
                    </Button>
                </div>
            </div>

            {pageErrors.orders && (
                <div className="mt-4 flex items-center gap-2 rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-900 dark:border-red-500/30 dark:bg-red-950/30 dark:text-red-200">
                    <ExclamationCircleIcon className="size-4 shrink-0 text-red-600" />
                    <span>{pageErrors.orders}</span>
                </div>
            )}

            {workbench.is_locked && (
                <div className="mt-4 flex items-start gap-3 rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-950 dark:border-amber-500/30 dark:bg-amber-950/30 dark:text-amber-200">
                    <LockClosedIcon className="mt-0.5 size-4 shrink-0 text-amber-600" />
                    <div>
                        <strong>Turn {workbench.turn.turn_no} is locked for processing.</strong>{' '}
                        {workbench.revisions.locked_revision_id && workingRev
                            ? `Revision #${workingRev.revision_no} is pinned for this turn run.`
                            : 'No submitted revision was active at lock time; engine default orders will run.'}
                    </div>
                </div>
            )}

            {!workbench.is_open_turn && (
                <div className="mt-4 rounded-xl border border-zinc-200 bg-zinc-50 px-4 py-3 text-sm text-zinc-700 dark:border-zinc-800 dark:bg-zinc-900 dark:text-zinc-300">
                    Viewing released Turn {workbench.turn.turn_no} orders (read-only).
                </div>
            )}

            {workbench.can_edit && workingStatus === 'draft' && activeSubmitted && (
                <div className="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-sky-200 bg-sky-50 px-4 py-3 text-sm text-sky-950 dark:border-sky-500/30 dark:bg-sky-950/30 dark:text-sky-200">
                    <span>
                        Editing <strong>Draft Revision #{workingRev?.revision_no}</strong>. Submitted{' '}
                        <strong>Revision #{activeSubmitted.revision_no}</strong> remains active for turn lock until you
                        submit this draft.
                    </span>
                </div>
            )}

            {workbench.can_edit && workingStatus === 'submitted' && workingRev && (
                <div className="mt-4 rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-950 dark:border-emerald-500/30 dark:bg-emerald-950/30 dark:text-emerald-200">
                    <strong>Revision #{workingRev.revision_no} is submitted</strong> and ready for turn processing.
                    Click <strong>Edit Orders</strong> to start a new draft without revoking this submission.
                </div>
            )}

            <div className="mt-6 flex flex-wrap items-center justify-between gap-2 border-b border-zinc-200 pb-3 dark:border-zinc-800">
                <div className="flex flex-wrap items-center gap-1.5" role="tablist" aria-label="Order phases">
                    {PHASE_TABS.map((tab) => {
                        const count = orders.filter((o) => o.phase === tab.key).length;
                        const errCount = errorsByPhase.get(tab.key) ?? 0;
                        const warnCount = warningsByPhase.get(tab.key) ?? 0;
                        const isActive = activeTab === tab.key;
                        const isDimmed =
                            dimCombatPhases && (tab.key === 'combat' || tab.key === 'strikes') && count === 0;

                        return (
                            <button
                                key={tab.key}
                                type="button"
                                role="tab"
                                aria-selected={isActive}
                                onClick={() => setActiveTab(tab.key)}
                                className={`inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-sm font-medium transition ${
                                    isActive
                                        ? 'bg-zinc-900 text-white dark:bg-white dark:text-zinc-900'
                                        : isDimmed
                                          ? 'text-zinc-400 hover:bg-zinc-100 hover:text-zinc-600 dark:text-zinc-600 dark:hover:bg-zinc-800 dark:hover:text-zinc-400'
                                          : 'text-zinc-700 hover:bg-zinc-100 dark:text-zinc-300 dark:hover:bg-zinc-800'
                                }`}
                            >
                                <span>{tab.label}</span>
                                <span
                                    className={`rounded-full px-1.5 py-0.5 text-xs tabular-nums ${
                                        isActive
                                            ? 'bg-white/20 text-white dark:bg-zinc-900/20 dark:text-zinc-900'
                                            : 'bg-zinc-100 text-zinc-600 dark:bg-zinc-800 dark:text-zinc-400'
                                    }`}
                                >
                                    {count}
                                </span>
                                {errCount > 0 && (
                                    <span className="size-2 rounded-full bg-red-500" title={`${errCount} error(s)`} />
                                )}
                                {errCount === 0 && warnCount > 0 && (
                                    <span
                                        className="size-2 rounded-full bg-amber-500"
                                        title={`${warnCount} warning(s)`}
                                    />
                                )}
                            </button>
                        );
                    })}
                </div>

                <button
                    type="button"
                    role="tab"
                    aria-selected={activeTab === 'review'}
                    onClick={() => setActiveTab('review')}
                    className={`inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-sm font-medium transition ${
                        activeTab === 'review'
                            ? 'bg-zinc-900 text-white dark:bg-white dark:text-zinc-900'
                            : 'border border-zinc-300 bg-white text-zinc-700 hover:bg-zinc-50 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-300 dark:hover:bg-zinc-800'
                    }`}
                >
                    <span>Review &amp; Preview</span>
                </button>
            </div>

            <div className="mt-6 grid gap-6 lg:grid-cols-12">
                <div className="lg:col-span-8">
                    {activeTab === 'pre_departure' && (
                        <PhaseSequenceEditor
                            key="pre_departure"
                            phase="pre_departure"
                            workbench={workbench}
                            orders={orders}
                            budget={budget}
                            editable={isEditable}
                            onAddOrder={handleAddOrder}
                            onRemoveOrder={handleRemoveOrder}
                            onMoveOrder={(clientId, dir) => handleMovePhaseOrder('pre_departure', clientId, dir)}
                        />
                    )}

                    {activeTab === 'production' && (
                        <ProductionEditor
                            workbench={workbench}
                            orders={orders}
                            budget={budget}
                            editable={isEditable}
                            onAddOrder={handleAddOrder}
                            onRemoveOrder={handleRemoveOrder}
                            onMoveOrder={handleMoveProductionOrder}
                        />
                    )}

                    {activeTab === 'jumps' && (
                        <JumpsEditor
                            workbench={workbench}
                            orders={orders}
                            budget={budget}
                            editable={isEditable}
                            onAddOrder={handleAddOrder}
                            onRemoveOrder={handleRemoveOrder}
                            onMoveOrder={(clientId, dir) => handleMovePhaseOrder('jumps', clientId, dir)}
                        />
                    )}

                    {activeTab === 'post_arrival' && (
                        <PhaseSequenceEditor
                            key="post_arrival"
                            phase="post_arrival"
                            workbench={workbench}
                            orders={orders}
                            budget={budget}
                            editable={isEditable}
                            onAddOrder={handleAddOrder}
                            onRemoveOrder={handleRemoveOrder}
                            onMoveOrder={(clientId, dir) =>
                                handleMovePhaseOrder('post_arrival', clientId, dir, ['auto'])
                            }
                            onToggleAuto={handleToggleAuto}
                        />
                    )}

                    {activeTab === 'review' && (
                        <ReviewPreview
                            workbench={workbench}
                            orders={orders}
                            budget={budget}
                            hasUnsavedChanges={hasUnsavedChanges}
                            onJumpToPhase={(phase) => setActiveTab(phase)}
                        />
                    )}

                    {(activeTab === 'combat' || activeTab === 'strikes') && (
                        <section className="rounded-xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-zinc-900">
                            <Subheading className="capitalize">{activeTab.replace('_', '-')} Phase</Subheading>
                            <Text className="mt-1">
                                Dedicated builders for {activeTab.replace('_', '-')} orders arrive in the next rollout
                                phases. Any existing orders in this phase are preserved when saving your draft.
                            </Text>
                            {orders.filter((o) => o.phase === activeTab).length > 0 && (
                                <ol className="mt-4 divide-y divide-zinc-200 rounded-lg border border-zinc-200 dark:divide-zinc-800 dark:border-zinc-800">
                                    {orders
                                        .filter((o) => o.phase === activeTab)
                                        .map((ord, idx) => (
                                            <li
                                                key={ord.client_id ?? ord.id ?? idx}
                                                className="px-3.5 py-2.5 font-mono text-xs text-zinc-800 dark:text-zinc-200"
                                            >
                                                {idx + 1}. {formatOrderLine(ord, workbench)}
                                            </li>
                                        ))}
                                </ol>
                            )}
                        </section>
                    )}
                </div>

                <div className="lg:col-span-4">
                    <SpeciesContextSidebar
                        game={game}
                        workbench={workbench}
                        budget={budget}
                        onJumpToPhase={(phase) => setActiveTab(phase)}
                    />
                </div>
            </div>

            <Dialog
                open={withdrawOpen}
                onClose={() => {
                    if (!withdrawing) {
                        setWithdrawOpen(false);
                    }
                }}
            >
                <DialogTitle>Withdraw Turn {workbench.turn.turn_no} submission?</DialogTitle>
                <DialogDescription>
                    Withdrawing marks Revision #{activeSubmitted?.revision_no} inactive. If the GM locks the turn before
                    you submit a new revision, the engine will generate default orders for SP {workbench.species.name}.
                </DialogDescription>
                <DialogActions>
                    <Button plain onClick={() => setWithdrawOpen(false)} disabled={withdrawing}>
                        Cancel
                    </Button>
                    <Button color="red" onClick={handleWithdraw} disabled={withdrawing}>
                        {withdrawing ? 'Withdrawing…' : 'Withdraw Submission'}
                    </Button>
                </DialogActions>
            </Dialog>

            <Dialog
                open={discardOpen}
                onClose={() => {
                    if (!discarding) {
                        setDiscardOpen(false);
                    }
                }}
            >
                <DialogTitle>Discard Draft Revision #{workingRev?.revision_no}?</DialogTitle>
                <DialogDescription>
                    This deletes your unsubmitted draft edits. Your previously submitted Revision #
                    {activeSubmitted?.revision_no} remains active for Turn {workbench.turn.turn_no}.
                </DialogDescription>
                <DialogActions>
                    <Button plain onClick={() => setDiscardOpen(false)} disabled={discarding}>
                        Cancel
                    </Button>
                    <Button color="red" onClick={handleDiscardDraft} disabled={discarding}>
                        {discarding ? 'Discarding…' : 'Discard Draft'}
                    </Button>
                </DialogActions>
            </Dialog>

            <Dialog
                open={warnSubmitOpen}
                onClose={() => {
                    if (!submitting) {
                        setWarnSubmitOpen(false);
                    }
                }}
            >
                <DialogTitle>Submit Turn {workbench.turn.turn_no} orders with warnings?</DialogTitle>
                <DialogDescription>
                    Preflight checks flagged the following warnings. You can submit anyway or review your orders first.
                </DialogDescription>
                <ul className="mt-3 space-y-1.5 text-sm text-amber-800 dark:text-amber-300">
                    {(hasUnsavedChanges ? localWarnings : workbench.validation.warnings.map((w) => w.message)).map(
                        (msg, i) => (
                            <li key={i} className="flex items-start gap-2">
                                <ExclamationTriangleIcon className="mt-0.5 size-4 shrink-0 text-amber-600" />
                                <span>{msg}</span>
                            </li>
                        ),
                    )}
                </ul>
                <DialogActions>
                    <Button
                        plain
                        onClick={() => {
                            setWarnSubmitOpen(false);
                            setActiveTab('review');
                        }}
                        disabled={submitting}
                    >
                        Review Orders
                    </Button>
                    <Button color="emerald" onClick={executeSubmit} disabled={submitting}>
                        {submitting ? 'Submitting…' : 'Submit Anyway'}
                    </Button>
                </DialogActions>
            </Dialog>
        </AppLayout>
    );
}
