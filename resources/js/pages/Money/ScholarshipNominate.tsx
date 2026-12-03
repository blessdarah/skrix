import { Head, router, usePage } from '@inertiajs/react';
import { TriangleAlert, User } from 'lucide-react';
import { useMemo, useState } from 'react';

import { Button } from '@/components/Button';
import { CodePill } from '@/components/Catalogue';
import { useAmount } from '@/components/Fees';
import { RecordsTable } from '@/components/RecordsTable';
import { type Budget, BudgetCard, Callout, type Candidate, StudentCell } from '@/components/ScholarshipAwards';
import { type Scheme, schemesPath } from '@/components/Scholarships';
import { MoneyLayout } from '@/layouts/StaffLayout';
import { useTranslation } from '@/lib/i18n';

interface Props {
    scheme: Scheme;
    candidates: Candidate[];
    budget: Budget;
    role: string;
}

type Tab = 'eligible' | 'awarded';

export default function ScholarshipNominate({ scheme, candidates, budget, role }: Props) {
    const { t } = useTranslation();
    const amount = useAmount();
    const errors = usePage().props.errors as Record<string, string>;
    const [tab, setTab] = useState<Tab>('eligible');
    const [search, setSearch] = useState('');
    const [sending, setSending] = useState(false);
    const path = `${schemesPath}/${scheme.id}`;

    const eligible = candidates.filter((c) => !c.award);
    const awarded = candidates.filter((c) => c.award);
    const unchecked = [...new Set(scheme.rules.map((r) => r.field).filter((f) => f === 'cgpa' || f === 'gender'))];
    const shown = useMemo(
        () =>
            (tab === 'eligible' ? eligible : awarded).filter((c) =>
                `${c.name} ${c.invoice}`.toLowerCase().includes(search.toLowerCase()),
            ),
        [tab, eligible, awarded, search],
    );
    const cost = (ids: Array<string | number>) =>
        candidates.filter((c) => ids.includes(c.user_id)).reduce((sum, c) => sum + c.amount, 0);

    return (
        <>
            <Head title={t('awards.nominate')} />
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
                    <span className="font-medium text-text">{t('awards.nominate')}</span>
                </nav>

                <header className="flex flex-wrap items-start justify-between gap-4">
                    <div className="flex flex-col gap-1.5">
                        <h1 className="font-display text-xl font-semibold tracking-tight">{t('awards.nominate')}</h1>
                        <span className="flex flex-wrap items-center gap-2">
                            <CodePill>SCH-{scheme.code}</CodePill>
                            <span className="inline-flex items-center gap-1 rounded-md bg-cat-lilac-bg px-2 py-0.5 text-sm font-medium text-cat-lilac-text">
                                <User className="size-3.5" aria-hidden />
                                {t('awards.you', { role })}
                            </span>
                        </span>
                    </div>
                    <BudgetCard budget={budget} />
                </header>

                <Callout title={t('awards.youNominate')}>{t('awards.youNominateLead')}</Callout>
                {unchecked.length > 0 && (
                    <Callout tone="warning" title={t('awards.uncheckedTitle')}>
                        {t('awards.uncheckedLead', {
                            rules: unchecked.map((field) => t(`scholarships.fields.${field}` as never)).join(', '),
                        })}
                    </Callout>
                )}
                {errors.students && (
                    <p role="alert" className="rounded-md bg-red-50 px-4 py-3 text-base text-red-700">
                        {errors.students}
                    </p>
                )}

                <RecordsTable
                    key={tab}
                    rows={shown}
                    rowKey={(row) => row.user_id}
                    tabs={{
                        active: tab,
                        onChange: (key) => setTab(key as Tab),
                        segments: [
                            { key: 'eligible', label: t('awards.eligible'), count: eligible.length, tone: 'primary' },
                            { key: 'awarded', label: t('awards.alreadyAwarded'), count: awarded.length },
                        ],
                    }}
                    search={{ value: search, onChange: setSearch, placeholder: t('awards.searchStudents') }}
                    onClearFilters={() => setSearch('')}
                    summary={t('awards.eligibleSummary', { count: eligible.length })}
                    empty={
                        <p className="px-6 py-12 text-center text-base text-text-muted">
                            {tab === 'eligible' ? t('awards.noneEligible') : t('awards.noneAwarded')}
                        </p>
                    }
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
                                <span className="flex flex-col items-end">
                                    <span className="font-semibold whitespace-nowrap tabular-nums">
                                        {amount(row.amount)} XAF
                                    </span>
                                    {row.partial && (
                                        <span className="text-xs text-text-muted">{t('awards.restCovered')}</span>
                                    )}
                                </span>
                            ),
                        },
                        {
                            key: 'other',
                            header: t('awards.otherAwards'),
                            width: '200px',
                            cell: (row) =>
                                row.other_awards.length === 0 ? (
                                    <span className="text-text-subtle">{t('awards.none')}</span>
                                ) : (
                                    <span className="flex flex-wrap gap-1">
                                        {row.other_awards.map((name) => (
                                            <span
                                                key={name}
                                                className="rounded-md bg-amber-50 px-2 py-0.5 text-sm font-medium text-amber-700"
                                            >
                                                {name}
                                            </span>
                                        ))}
                                    </span>
                                ),
                        },
                    ]}
                    bulkActions={
                        tab === 'eligible'
                            ? (selected) => {
                                  const total = cost(selected);
                                  const over = budget.cap > 0 ? total - budget.left : 0;

                                  return (
                                      <>
                                          {over > 0 && (
                                              <span className="flex items-center gap-1.5 text-amber-300">
                                                  <TriangleAlert className="size-4" aria-hidden />
                                                  {t('awards.overBudget', { amount: amount(over) })}
                                              </span>
                                          )}
                                          <Button
                                              size="sm"
                                              variant="primary"
                                              disabled={sending}
                                              onClick={() =>
                                                  router.post(
                                                      `${path}/nominations`,
                                                      { students: selected },
                                                      {
                                                          onStart: () => setSending(true),
                                                          onFinish: () => setSending(false),
                                                      },
                                                  )
                                              }
                                          >
                                              {t('awards.nominateCount', {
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
            </div>
        </>
    );
}

ScholarshipNominate.layout = MoneyLayout;
