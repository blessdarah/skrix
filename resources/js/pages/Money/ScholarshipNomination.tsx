import { Head, router, usePage } from '@inertiajs/react';
import { Check, CircleCheck, TriangleAlert } from 'lucide-react';
import { useState } from 'react';

import { Avatar } from '@/components/Avatar';
import { Button } from '@/components/Button';
import { CodePill } from '@/components/Catalogue';
import { useAmount } from '@/components/Fees';
import { RecordsTable } from '@/components/RecordsTable';
import { type AwardRow, AwardStatusBadge, type Budget, BudgetCard, StudentCell } from '@/components/ScholarshipAwards';
import { type Scheme, schemesPath } from '@/components/Scholarships';
import { MoneyLayout } from '@/layouts/StaffLayout';
import { cn } from '@/lib/cn';
import { useTranslation } from '@/lib/i18n';

interface Person {
    id: number;
    name: string;
}

interface Nomination {
    id: number;
    note: string | null;
    status: 'pending' | 'decided';
    decision_comment: string | null;
    created_at: string;
    decided_at: string | null;
    nominated_by?: Person;
    decided_by?: Person;
}

interface Props {
    scheme: Scheme;
    nomination: Nomination;
    awards: AwardRow[];
    budget: Budget;
    canDecide: boolean;
}

export default function ScholarshipNomination({ scheme, nomination, awards, budget, canDecide }: Props) {
    const { t, locale } = useTranslation();
    const amount = useAmount();
    const page = usePage();
    const errors = page.props.errors as Record<string, string>;
    const [tab, setTab] = useState('all');
    const [sending, setSending] = useState(false);
    const path = `${schemesPath}/${scheme.id}`;
    const when = (at: string) =>
        new Date(at).toLocaleString(locale === 'fr' ? 'fr-FR' : 'en-GB', {
            day: 'numeric',
            month: 'short',
            hour: '2-digit',
            minute: '2-digit',
        });

    const pending = awards.filter((a) => a.status === 'nominated');
    const asked = pending.reduce((sum, a) => sum + a.amount, 0);
    const counts = {
        approved: awards.filter((a) => a.status === 'approved').length,
        returned: awards.filter((a) => a.status === 'returned').length,
    };
    const shown = tab === 'all' ? awards : awards.filter((a) => a.status === tab);
    const cost = (ids: Array<string | number>) =>
        awards.filter((a) => ids.includes(a.id)).reduce((sum, a) => sum + a.amount, 0);
    const decide = (approve: Array<string | number>) =>
        router.post(
            `${path}/nominations/${nomination.id}/decision`,
            { approve },
            { onStart: () => setSending(true), onFinish: () => setSending(false), preserveScroll: true },
        );
    const nominator = nomination.nominated_by?.name ?? '';

    return (
        <>
            <Head title={t('awards.review')} />
            <div className="mx-auto flex w-full max-w-page flex-col gap-5 pb-24">
                <nav aria-label="Breadcrumb" className="flex items-center gap-2 text-sm text-text-muted">
                    <a href={schemesPath} className="hover:text-text">
                        {t('scholarships.crumb')}
                    </a>
                    <span aria-hidden>›</span>
                    <a href={path} className="hover:text-text">
                        {scheme.name}
                    </a>
                    <span aria-hidden>›</span>
                    <span className="font-medium text-text">{t('awards.batch')}</span>
                </nav>

                <header className="flex flex-wrap items-start justify-between gap-4">
                    <div className="flex flex-col gap-1.5">
                        <h1 className="font-display text-xl font-semibold tracking-tight">{t('awards.review')}</h1>
                        <span className="flex flex-wrap items-center gap-2">
                            <CodePill>NOM-{String(nomination.id).padStart(4, '0')}</CodePill>
                            {nomination.status === 'pending' ? (
                                <span className="rounded-md bg-amber-50 px-2 py-0.5 text-sm font-medium text-amber-700">
                                    {canDecide ? t('awards.waitingForYou') : t('awards.waitingForBursar')}
                                </span>
                            ) : (
                                <span className="rounded-md bg-leaf-50 px-2 py-0.5 text-sm font-medium text-leaf-700">
                                    {t('awards.decided')}
                                </span>
                            )}
                        </span>
                    </div>
                    <BudgetCard budget={budget} />
                </header>

                {page.flash.status === 'nominationSent' && <Notice>{t('awards.sent')}</Notice>}
                {page.flash.status === 'nominationDecided' && <Notice>{t('awards.decidedNotice')}</Notice>}
                {errors.approve && (
                    <p role="alert" className="rounded-md bg-red-50 px-4 py-3 text-base text-red-700">
                        {errors.approve}
                    </p>
                )}

                <section className="flex items-start gap-3 rounded-xl border border-amber-500/30 bg-amber-50 px-4 py-3.5">
                    <Avatar name={nominator || '?'} size={32} />
                    <div className="flex flex-col gap-0.5 text-base">
                        <p className="text-md font-semibold text-amber-700">
                            {t('awards.fromNominator', { count: awards.length, name: nominator })}
                        </p>
                        <p>
                            {nomination.status === 'pending'
                                ? t('awards.batchLead', {
                                      when: when(nomination.created_at),
                                      scheme: scheme.name,
                                      asked: amount(asked),
                                      left: budget.cap > 0 ? amount(budget.left) : '—',
                                  })
                                : t('awards.batchDecided', {
                                      when: when(nomination.created_at),
                                      name: nomination.decided_by?.name ?? '',
                                  })}
                        </p>
                        {nomination.note && <p className="text-text-muted">“{nomination.note}”</p>}
                        {nomination.decision_comment && (
                            <p className="text-text-muted">
                                {t('awards.bursarSaid')} “{nomination.decision_comment}”
                            </p>
                        )}
                    </div>
                </section>

                <ol className="flex flex-wrap items-center gap-3 rounded-xl border border-border bg-bg px-4 py-3 text-base">
                    <Step state="done">{t('awards.stepNominated', { when: when(nomination.created_at) })}</Step>
                    <span aria-hidden className="h-px w-10 bg-border" />
                    <Step state={nomination.status === 'pending' ? 'current' : 'done'}>
                        {t('awards.stepBursar')}
                        {canDecide && ` · ${t('awards.byYou')}`}
                    </Step>
                    <span aria-hidden className="h-px w-10 bg-border" />
                    <Step state={nomination.status === 'decided' ? 'done' : 'upcoming'}>
                        {t('awards.stepInvoices')}
                    </Step>
                </ol>

                <RecordsTable
                    key={`${tab}-${nomination.status}`}
                    rows={shown}
                    rowKey={(row) => row.id}
                    defaultSelected={canDecide ? pending.map((a) => a.id) : []}
                    tabs={{
                        active: tab,
                        onChange: setTab,
                        segments: [
                            { key: 'all', label: t('awards.nominated'), count: awards.length, tone: 'primary' },
                            ...(nomination.status === 'decided'
                                ? [
                                      { key: 'approved', label: t('awards.status.approved'), count: counts.approved },
                                      { key: 'returned', label: t('awards.status.returned'), count: counts.returned },
                                  ]
                                : []),
                        ],
                    }}
                    summary={t('awards.batchSummary', { count: awards.length, name: nominator })}
                    columns={[
                        {
                            key: 'student',
                            header: t('awards.student'),
                            cell: (row) => (
                                <StudentCell name={row.name} programme={row.programme} category={row.category} />
                            ),
                        },
                        {
                            key: 'invoice',
                            header: t('awards.invoice'),
                            width: '150px',
                            cell: (row) => <span className="font-mono text-sm text-text-muted">{row.invoice}</span>,
                        },
                        {
                            key: 'level',
                            header: t('awards.level'),
                            width: '80px',
                            cell: (row) => <span className="tabular-nums">{row.level ?? '—'}</span>,
                        },
                        {
                            key: 'waives',
                            header: t('awards.waives'),
                            align: 'end',
                            width: '150px',
                            cell: (row) => (
                                <span className="font-semibold whitespace-nowrap tabular-nums">
                                    {amount(row.amount)} XAF
                                </span>
                            ),
                        },
                        {
                            key: 'status',
                            header: t('money.status'),
                            width: '150px',
                            cell: (row) => <AwardStatusBadge status={row.status} />,
                        },
                    ]}
                    bulkActions={
                        canDecide
                            ? (selected) => {
                                  const total = cost(selected);
                                  const over = budget.cap > 0 && total > budget.left;

                                  return (
                                      <>
                                          <span
                                              className={cn(
                                                  'flex items-center gap-1.5 whitespace-nowrap',
                                                  over ? 'text-amber-300' : 'text-leaf-300',
                                              )}
                                          >
                                              {over ? (
                                                  <TriangleAlert className="size-4" aria-hidden />
                                              ) : (
                                                  <CircleCheck className="size-4" aria-hidden />
                                              )}
                                              {over
                                                  ? t('awards.overBudget', { amount: amount(total - budget.left) })
                                                  : t('awards.fits', { amount: amount(total) })}
                                          </span>
                                          <Button
                                              size="sm"
                                              variant="primary"
                                              disabled={sending || over}
                                              onClick={() => decide(selected)}
                                          >
                                              {selected.length < pending.length
                                                  ? t('awards.approveReturn', {
                                                        count: selected.length,
                                                        returned: pending.length - selected.length,
                                                    })
                                                  : t('awards.approveCount', {
                                                        count: selected.length,
                                                        amount: amount(total),
                                                    })}
                                          </Button>
                                      </>
                                  );
                              }
                            : undefined
                    }
                />
                {canDecide && (
                    <p className="text-sm text-text-muted">
                        {t('awards.returnAllLead')}{' '}
                        <button
                            type="button"
                            disabled={sending}
                            onClick={() => decide([])}
                            className="font-semibold text-cobalt-700 hover:underline"
                        >
                            {t('awards.returnAll')}
                        </button>
                    </p>
                )}
            </div>
        </>
    );
}

function Step({ state, children }: { state: 'done' | 'current' | 'upcoming'; children: React.ReactNode }) {
    return (
        <li
            className={cn(
                'flex items-center gap-2',
                state === 'current' ? 'font-semibold text-cobalt-700' : state === 'upcoming' && 'text-text-muted',
            )}
        >
            <span
                aria-hidden
                className={cn(
                    'flex size-5 items-center justify-center rounded-full border',
                    state === 'done' && 'border-leaf-600 text-leaf-700',
                    state === 'current' && 'border-cobalt-600 bg-cobalt-50',
                    state === 'upcoming' && 'border-sand-300',
                )}
            >
                {state === 'done' && <Check className="size-3" />}
                {state === 'current' && <span className="size-2 rounded-full bg-cobalt-600" />}
            </span>
            {children}
        </li>
    );
}

function Notice({ children }: { children: React.ReactNode }) {
    return (
        <p role="status" className="flex items-center gap-2 rounded-md bg-leaf-50 px-4 py-3 text-base text-leaf-700">
            <CircleCheck className="size-4" aria-hidden />
            {children}
        </p>
    );
}

ScholarshipNomination.layout = MoneyLayout;
