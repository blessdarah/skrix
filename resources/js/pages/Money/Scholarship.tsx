import { Head, router, usePage } from '@inertiajs/react';
import { Award, Check, ChevronRight, CircleCheck, Clock, Users } from 'lucide-react';
import { type ReactNode, useState } from 'react';

import { ApprovalTimeline, type ApprovalStep } from '@/components/ApprovalTimeline';
import { Button } from '@/components/Button';
import { CodePill } from '@/components/Catalogue';
import { Modal, Presence } from '@/components/Drawer';
import { EmptyState } from '@/components/EmptyState';
import { useAmount } from '@/components/Fees';
import { Field, TextArea } from '@/components/Field';
import { RecordsTable } from '@/components/RecordsTable';
import { type AwardRow, AwardStatusBadge, type Budget, StudentCell } from '@/components/ScholarshipAwards';
import {
    KindBadge,
    renewalText,
    type Scheme,
    SchemeDrawer,
    type SchemeOptions,
    SchemeStatusBadge,
    schemesPath,
    useRuleText,
} from '@/components/Scholarships';
import { Select } from '@/components/Select';
import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';
import { MoneyLayout } from '@/layouts/StaffLayout';

interface Change {
    action: string;
    at: string;
    actor: string | null;
}

interface Nomination {
    id: number;
    status: 'pending' | 'decided';
    created_at: string;
    nominated_by?: { name: string };
    awards?: { id: number; amount: number; status: AwardRow['status'] }[];
}

interface Props extends SchemeOptions {
    scheme: Scheme & { academic_year: NonNullable<Scheme['academic_year']> };
    canEdit: boolean;
    canNominate: boolean;
    canRevoke: boolean;
    awards: AwardRow[];
    nominations: Nomination[];
    budget: Budget;
    steps: ApprovalStep[];
    history: Change[] | null;
}

type Tab = 'recipients' | 'nominations' | 'history';

const changeLabels: Record<string, TranslationKey> = {
    'scholarship_scheme.created': 'scholarships.changes.created',
    'scholarship_scheme.updated': 'scholarships.changes.updated',
    'scholarship.nominated': 'scholarships.changes.nominated',
    'scholarship.decided': 'scholarships.changes.decided',
    'scholarship.revoked': 'scholarships.changes.revoked',
};

const stepTitles: TranslationKey[] = ['scholarships.steps.proposed', 'scholarships.steps.vcApproves'];

export default function Scholarship({
    scheme,
    canEdit,
    canNominate,
    canRevoke,
    awards,
    nominations,
    budget,
    steps,
    history,
    ...options
}: Props) {
    const { t, locale } = useTranslation();
    const amount = useAmount();
    const ruleText = useRuleText(options);
    const flash = usePage().flash;
    const [tab, setTab] = useState<Tab>('recipients');
    const [editing, setEditing] = useState(false);
    const [discarding, setDiscarding] = useState(false);
    const [revoking, setRevoking] = useState<AwardRow | null>(null);
    const [recipients, setRecipients] = useState('current');
    const pendingBatches = nominations.filter((n) => n.status === 'pending').length;
    const year = scheme.academic_year;
    const path = `${schemesPath}/${scheme.id}`;
    const when = (at: string) =>
        new Date(at).toLocaleString(locale === 'fr' ? 'fr-FR' : 'en-GB', {
            day: 'numeric',
            month: 'short',
            hour: '2-digit',
            minute: '2-digit',
        });

    const value =
        scheme.kind === 'fixed'
            ? t('scholarships.fixedValue', { amount: amount(scheme.value) })
            : scheme.kind === 'full'
              ? t('scholarships.fullValue', { items: scheme.covers.join(', ') || t('scholarships.latePenalty') })
              : t('scholarships.percentValue', {
                    value: scheme.value,
                    items: scheme.covers.join(', ') || t('scholarships.latePenalty'),
                });

    return (
        <>
            <Head title={scheme.name} />
            <div className="mx-auto flex w-full max-w-page flex-col gap-5">
                <nav aria-label="Breadcrumb" className="flex items-center gap-2 text-sm text-text-muted">
                    <a href="/staff/money/fee-structures" className="hover:text-text">
                        {t('staff.moneyPanel.title')}
                    </a>
                    <span aria-hidden>›</span>
                    <a href={`${schemesPath}?year=${year.id}`} className="hover:text-text">
                        {t('scholarships.crumb')}
                    </a>
                    <span aria-hidden>›</span>
                    <span className="font-medium text-text">{scheme.name}</span>
                </nav>

                <header className="flex flex-wrap items-start justify-between gap-4">
                    <div className="flex items-start gap-4">
                        <span className="flex size-14 shrink-0 items-center justify-center rounded-xl bg-cobalt-50 text-cobalt-600">
                            <Award className="size-6" aria-hidden />
                        </span>
                        <div className="flex flex-col gap-1.5">
                            <h1 className="font-display text-xl font-semibold tracking-tight">{scheme.name}</h1>
                            <span className="flex flex-wrap items-center gap-2">
                                <CodePill>SCH-{scheme.code}</CodePill>
                                <SchemeStatusBadge status={scheme.status} />
                                <KindBadge kind={scheme.kind} />
                                {!canEdit && <span className="text-sm text-text-subtle">{t('money.viewOnly')}</span>}
                            </span>
                        </div>
                    </div>
                    <div className="flex flex-wrap gap-2">
                        {canEdit && !scheme.approval_request_id && (
                            <Button variant="ghost" size="lg" onClick={() => setDiscarding(true)}>
                                {t('scholarships.discard')}
                            </Button>
                        )}
                        {canEdit && (
                            <Button size="lg" onClick={() => setEditing(true)}>
                                {t('scholarships.edit')}
                            </Button>
                        )}
                        {canNominate && (
                            <Button
                                size="lg"
                                variant="primary"
                                icon={<Users className="size-4" />}
                                onClick={() => router.get(`${path}/nominations/create`)}
                            >
                                {t('scholarships.awardStudents')}
                            </Button>
                        )}
                    </div>
                </header>

                {flash.status === 'schemeSaved' && <Notice>{t('scholarships.saved')}</Notice>}
                {flash.status === 'schemeSubmitted' && <Notice>{t('scholarships.submitted')}</Notice>}
                {flash.status === 'awardRevoked' && <Notice>{t('awards.revoked')}</Notice>}
                {scheme.status === 'submitted' && (
                    <Banner title={t('scholarships.waitingForVC')}>{t('scholarships.waitingLead')}</Banner>
                )}
                {scheme.status === 'returned' && (
                    <Banner title={t('scholarships.returnedTitle')}>{t('scholarships.returnedLead')}</Banner>
                )}

                <section className="flex flex-col gap-4 rounded-xl border border-border bg-bg p-5 shadow-raised">
                    <header className="flex flex-wrap items-baseline justify-between gap-2">
                        <h2 className="text-md font-semibold">
                            {t('scholarships.settings')}
                            <span className="ml-3 text-sm font-normal text-text-muted">
                                {steps[1]?.state === 'done'
                                    ? t('scholarships.approvedByVC')
                                    : t(`scholarships.statusLead.${scheme.status}`)}
                            </span>
                        </h2>
                        <span className="text-sm text-text-muted">{t('scholarships.from', { year: year.name })}</span>
                    </header>
                    <div className="grid gap-3 md:grid-cols-3">
                        <Setting label={t('scholarships.typeAndValue')} title={value}>
                            {t(`scholarships.kindLead.${scheme.kind}`)}
                        </Setting>
                        <Setting label={t('scholarships.feesCovered')}>
                            <span className="flex flex-wrap gap-1.5">
                                {scheme.covers.map((name) => (
                                    <span
                                        key={name}
                                        className="inline-flex items-center gap-1 rounded-md bg-leaf-50 px-2 py-0.5 text-sm font-medium text-leaf-700"
                                    >
                                        <Check className="size-3" aria-hidden />
                                        {name}
                                    </span>
                                ))}
                                {scheme.covers_penalties && (
                                    <span className="inline-flex items-center gap-1 rounded-md bg-leaf-50 px-2 py-0.5 text-sm font-medium text-leaf-700">
                                        <Check className="size-3" aria-hidden />
                                        {t('scholarships.latePenalty')}
                                    </span>
                                )}
                            </span>
                        </Setting>
                        <Setting
                            label={t('scholarships.budgetFor', { year: year.name })}
                            title={
                                budget.cap > 0
                                    ? `${amount(budget.used)} / ${amount(budget.cap)} XAF`
                                    : t('awards.noCap')
                            }
                        >
                            {budget.cap > 0 && scheme.status === 'approved' ? (
                                <span className="flex items-center gap-3">
                                    <span
                                        className="flex h-1.5 flex-1 overflow-hidden rounded-full bg-sand-100"
                                        aria-hidden
                                    >
                                        <span
                                            className="bg-cobalt-600"
                                            style={{ width: `${Math.min(100, (budget.used / budget.cap) * 100)}%` }}
                                        />
                                    </span>
                                    <span className="whitespace-nowrap">
                                        {t('awards.left', { amount: amount(budget.left) })}
                                    </span>
                                </span>
                            ) : scheme.kind === 'fixed' && scheme.value > 0 ? (
                                t('scholarships.awardsFit', { count: Math.floor(scheme.budget_cap / scheme.value) })
                            ) : (
                                t('scholarships.capLead')
                            )}
                        </Setting>
                        <Setting label={t('scholarships.whoIsEligible')}>
                            {scheme.rules.length === 0 ? (
                                <span className="text-base">{t('scholarships.anyone')}</span>
                            ) : (
                                <span className="flex flex-wrap items-center gap-1.5">
                                    {scheme.rules.map((rule, index) => (
                                        <span key={index} className="flex items-center gap-1.5">
                                            {index > 0 && (
                                                <span className="text-xs font-semibold text-text-muted">
                                                    {t('scholarships.and')}
                                                </span>
                                            )}
                                            <span className="rounded-md bg-cobalt-50 px-2 py-0.5 text-sm font-medium text-cobalt-700">
                                                {ruleText(rule)}
                                            </span>
                                        </span>
                                    ))}
                                </span>
                            )}
                        </Setting>
                        <Setting label={t('scholarships.renewal')} title={renewalText(t, scheme)}>
                            {scheme.renewal === 'while_eligible' ? t('scholarships.renewalChecked') : undefined}
                        </Setting>
                        <Setting
                            label={t('scholarships.fundedAndApprovals')}
                            title={scheme.sponsor ?? t('scholarships.universityBudget')}
                        >
                            {t('scholarships.approvalChain')}
                        </Setting>
                    </div>
                </section>

                <div role="tablist" className="flex gap-6 border-b border-border">
                    {(['recipients', 'nominations', 'history'] as Tab[]).map((key) => (
                        <button
                            key={key}
                            type="button"
                            role="tab"
                            aria-selected={key === tab}
                            onClick={() => setTab(key)}
                            className={cn(
                                '-mb-px border-b-2 pb-2.5 text-md whitespace-nowrap',
                                key === tab
                                    ? 'border-cobalt-600 font-semibold text-text'
                                    : 'border-transparent text-text-muted hover:text-text',
                            )}
                        >
                            {t(`scholarships.tabs.${key}`)}
                            {key !== 'history' && (
                                <span
                                    className={cn(
                                        'ml-2 rounded-full px-1.5 py-0.5 text-xs font-semibold tabular-nums',
                                        key === 'nominations' && pendingBatches > 0
                                            ? 'bg-cobalt-600 text-white'
                                            : 'bg-cobalt-50 text-cobalt-700',
                                    )}
                                >
                                    {key === 'recipients'
                                        ? awards.filter((a) => a.status === 'approved').length
                                        : pendingBatches || nominations.length}
                                </span>
                            )}
                        </button>
                    ))}
                </div>

                {tab === 'recipients' &&
                    (awards.some((a) => a.status === 'approved' || a.status === 'revoked') ? (
                        <RecordsTable
                            rows={awards.filter(
                                (a) => a.status === (recipients === 'current' ? 'approved' : 'revoked'),
                            )}
                            rowKey={(row) => row.id}
                            tabs={{
                                active: recipients,
                                onChange: setRecipients,
                                segments: [
                                    {
                                        key: 'current',
                                        label: t('awards.current'),
                                        count: awards.filter((a) => a.status === 'approved').length,
                                        tone: 'primary',
                                    },
                                    {
                                        key: 'revoked',
                                        label: t('awards.status.revoked'),
                                        count: awards.filter((a) => a.status === 'revoked').length,
                                    },
                                ],
                            }}
                            summary={t('awards.recipientsSummary', {
                                count: awards.filter((a) => a.status === 'approved').length,
                                amount: amount(budget.used),
                            })}
                            columns={[
                                {
                                    key: 'student',
                                    header: t('awards.student'),
                                    cell: (row) => (
                                        <StudentCell
                                            name={row.name}
                                            programme={row.programme}
                                            category={row.category}
                                        />
                                    ),
                                },
                                {
                                    key: 'invoice',
                                    header: t('awards.invoice'),
                                    width: '150px',
                                    cell: (row) => (
                                        <span className="font-mono text-sm text-text-muted">{row.invoice}</span>
                                    ),
                                },
                                {
                                    key: 'level',
                                    header: t('awards.level'),
                                    width: '80px',
                                    cell: (row) => <span className="tabular-nums">{row.level ?? '—'}</span>,
                                },
                                {
                                    key: 'discount',
                                    header: t('awards.discount'),
                                    align: 'end',
                                    width: '140px',
                                    cell: (row) => (
                                        <span className="font-semibold whitespace-nowrap tabular-nums">
                                            {amount(row.amount)} XAF
                                        </span>
                                    ),
                                },
                                {
                                    key: 'status',
                                    header: t('money.status'),
                                    width: '220px',
                                    cell: (row) =>
                                        row.status === 'revoked' && row.revoke_reason ? (
                                            <span className="flex flex-col gap-0.5">
                                                <AwardStatusBadge status={row.status} />
                                                <span className="truncate text-sm text-text-muted">
                                                    {row.revoke_reason}
                                                </span>
                                            </span>
                                        ) : (
                                            <AwardStatusBadge status={row.status} />
                                        ),
                                },
                                {
                                    key: 'actions',
                                    header: '',
                                    align: 'end',
                                    width: '100px',
                                    cell: (row) =>
                                        canRevoke &&
                                        row.status === 'approved' && (
                                            <Button size="sm" variant="ghost" onClick={() => setRevoking(row)}>
                                                {t('awards.revoke')}
                                            </Button>
                                        ),
                                },
                            ]}
                        />
                    ) : (
                        <section className="rounded-xl border border-border bg-bg">
                            <EmptyState icon={<Users className="size-6" />} title={t('scholarships.noRecipients')}>
                                {scheme.status === 'approved'
                                    ? t('scholarships.noRecipientsApproved')
                                    : t('scholarships.noRecipientsLead')}
                            </EmptyState>
                        </section>
                    ))}
                {tab === 'nominations' && (
                    <section className="overflow-hidden rounded-xl border border-border bg-bg">
                        {nominations.length === 0 ? (
                            <EmptyState title={t('awards.noBatches')}>{t('awards.noBatchesLead')}</EmptyState>
                        ) : (
                            <ol>
                                {nominations.map((batch) => {
                                    const rows = batch.awards ?? [];
                                    const total = rows.reduce((sum, a) => sum + a.amount, 0);

                                    return (
                                        <li key={batch.id} className="border-t border-sand-100 first:border-t-0">
                                            <a
                                                href={`${path}/nominations/${batch.id}`}
                                                className="flex items-center gap-4 px-5 py-3.5 hover:bg-sand-25"
                                            >
                                                <CodePill>NOM-{String(batch.id).padStart(4, '0')}</CodePill>
                                                <span className="flex flex-1 flex-col">
                                                    <span className="font-semibold">
                                                        {t('awards.batchTitle', {
                                                            count: rows.length,
                                                            name: batch.nominated_by?.name ?? '',
                                                        })}
                                                    </span>
                                                    <span className="text-sm text-text-muted">
                                                        {when(batch.created_at)} · {amount(total)} XAF
                                                    </span>
                                                </span>
                                                {batch.status === 'pending' ? (
                                                    <AwardStatusBadge status="nominated" />
                                                ) : (
                                                    <span className="text-sm text-text-muted">
                                                        {t('awards.batchOutcome', {
                                                            approved: rows.filter((a) => a.status !== 'returned')
                                                                .length,
                                                            returned: rows.filter((a) => a.status === 'returned')
                                                                .length,
                                                        })}
                                                    </span>
                                                )}
                                                <ChevronRight className="size-4 text-text-subtle" aria-hidden />
                                            </a>
                                        </li>
                                    );
                                })}
                            </ol>
                        )}
                    </section>
                )}
                {tab === 'history' && (
                    <div className="grid gap-5 lg:grid-cols-[minmax(0,1fr)_320px]">
                        {(history ?? []).length === 0 ? (
                            <EmptyState title={t('money.noHistory')} />
                        ) : (
                            <section className="overflow-hidden rounded-xl border border-border bg-bg">
                                <ol>
                                    {(history ?? []).map((change, index) => (
                                        <li
                                            key={index}
                                            className="flex items-center justify-between gap-4 border-t border-sand-100 px-5 py-3 first:border-t-0"
                                        >
                                            <span className="text-base">
                                                {changeLabels[change.action]
                                                    ? t(changeLabels[change.action])
                                                    : change.action}
                                                {change.actor && (
                                                    <span className="text-text-muted"> · {change.actor}</span>
                                                )}
                                            </span>
                                            <time className="text-sm text-text-subtle">{when(change.at)}</time>
                                        </li>
                                    ))}
                                </ol>
                            </section>
                        )}
                        <section className="rounded-xl border border-border bg-bg p-5 shadow-raised">
                            <ApprovalTimeline
                                title={t('money.approval')}
                                steps={steps.map((step, index) => ({ ...step, title: t(stepTitles[index]) }))}
                            />
                        </section>
                    </div>
                )}
            </div>

            <Presence when={editing}>
                {() => <SchemeDrawer year={year} scheme={scheme} options={options} onClose={() => setEditing(false)} />}
            </Presence>
            <Presence when={revoking}>
                {(award) => <RevokeModal award={award} scheme={scheme} onClose={() => setRevoking(null)} />}
            </Presence>
            <Presence when={discarding}>
                {() => (
                    <Modal
                        open
                        onClose={() => setDiscarding(false)}
                        title={t('scholarships.discardTitle')}
                        actions={
                            <>
                                <Button onClick={() => setDiscarding(false)}>{t('common.cancel')}</Button>
                                <Button variant="danger" onClick={() => router.delete(path)}>
                                    {t('scholarships.discard')}
                                </Button>
                            </>
                        }
                    >
                        {t('scholarships.discardLead', { name: scheme.name })}
                    </Modal>
                )}
            </Presence>
        </>
    );
}

const revokeReasons = ['cgpa', 'left', 'error', 'other'] as const;

function RevokeModal({ award, scheme, onClose }: { award: AwardRow; scheme: Scheme; onClose: () => void }) {
    const { t } = useTranslation();
    const amount = useAmount();
    const errors = usePage().props.errors as Record<string, string>;
    const [reason, setReason] = useState<(typeof revokeReasons)[number] | null>(null);
    const [note, setNote] = useState('');
    const [sending, setSending] = useState(false);
    const text = [reason && t(`awards.reasons.${reason}`), note.trim()].filter(Boolean).join(': ');

    return (
        <Modal
            open
            width={560}
            onClose={onClose}
            title={t('awards.revokeTitle', { name: award.name })}
            subtitle={[scheme.name, award.invoice, award.programme].filter(Boolean).join(' · ')}
            actions={
                <>
                    <Button onClick={onClose}>{t('common.cancel')}</Button>
                    <Button
                        variant="danger"
                        disabled={!reason || (reason === 'other' && !note.trim()) || sending}
                        onClick={() =>
                            router.delete(`${schemesPath}/${scheme.id}/awards/${award.id}`, {
                                data: { reason: text },
                                preserveScroll: true,
                                onStart: () => setSending(true),
                                onFinish: () => setSending(false),
                                onSuccess: onClose,
                            })
                        }
                    >
                        {t('awards.revoke')}
                    </Button>
                </>
            }
        >
            <div className="flex flex-col gap-4">
                <Field label={t('awards.reason')} aside={t('awards.required')} error={errors.reason}>
                    {(field) => (
                        <Select
                            id={field.id}
                            value={reason}
                            onChange={setReason}
                            placeholder={t('scholarships.choose')}
                            options={revokeReasons.map((key) => ({ value: key, label: t(`awards.reasons.${key}`) }))}
                        />
                    )}
                </Field>
                <TextArea
                    aria-label={t('awards.revokeNote')}
                    placeholder={t('awards.revokeNote')}
                    value={note}
                    maxLength={200}
                    onChange={(event) => setNote(event.target.value)}
                />
                <div className="overflow-hidden rounded-lg border border-border text-base">
                    <p className="flex justify-between border-b border-border bg-sand-25 px-4 py-2.5 text-xs font-semibold tracking-caps text-text-muted uppercase">
                        <span>{t('awards.effectOn', { invoice: award.invoice })}</span>
                    </p>
                    <p className="flex justify-between px-4 py-2.5">
                        <span>{scheme.name}</span>
                        <span className="tabular-nums">
                            <span className="text-text-subtle line-through">−{amount(award.amount)} XAF</span>{' '}
                            <span className="font-semibold text-red-700">0 XAF</span>
                        </span>
                    </p>
                </div>
                <p className="rounded-lg bg-cobalt-50 px-4 py-3 text-sm text-cobalt-700">
                    {t('awards.revokeLead', { amount: amount(award.amount) })}
                </p>
            </div>
        </Modal>
    );
}

function Setting({ label, title, children }: { label: string; title?: string; children?: ReactNode }) {
    return (
        <div className="flex flex-col gap-1.5 rounded-lg border border-border p-4">
            <span className="text-sm text-text-muted">{label}</span>
            {title && <span className="text-md font-semibold">{title}</span>}
            {children && <div className="text-sm text-text-muted">{children}</div>}
        </div>
    );
}

function Banner({ title, children }: { title: string; children: ReactNode }) {
    return (
        <section
            role="status"
            className="flex items-start gap-3 rounded-xl border border-amber-500/30 bg-amber-50 px-4 py-3.5"
        >
            <span className="flex size-8 shrink-0 items-center justify-center rounded-full bg-amber-500 text-white">
                <Clock className="size-4" aria-hidden />
            </span>
            <div className="flex flex-col gap-0.5 text-base">
                <p className="text-md font-semibold text-amber-700">{title}</p>
                <p>{children}</p>
            </div>
        </section>
    );
}

function Notice({ children }: { children: ReactNode }) {
    return (
        <p role="status" className="flex items-center gap-2 rounded-md bg-leaf-50 px-4 py-3 text-base text-leaf-700">
            <CircleCheck className="size-4" aria-hidden />
            {children}
        </p>
    );
}

Scholarship.layout = MoneyLayout;
