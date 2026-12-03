import { Head, router, usePage } from '@inertiajs/react';
import { Award, Check, CircleCheck, Clock, Users } from 'lucide-react';
import { type ReactNode, useState } from 'react';

import { ApprovalTimeline, type ApprovalStep } from '@/components/ApprovalTimeline';
import { Button } from '@/components/Button';
import { CodePill } from '@/components/Catalogue';
import { Modal, Presence } from '@/components/Drawer';
import { EmptyState } from '@/components/EmptyState';
import { useAmount } from '@/components/Fees';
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
import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';
import { MoneyLayout } from '@/layouts/StaffLayout';

interface Change {
    action: string;
    at: string;
    actor: string | null;
}

interface Props extends SchemeOptions {
    scheme: Scheme & { academic_year: NonNullable<Scheme['academic_year']> };
    canEdit: boolean;
    steps: ApprovalStep[];
    history: Change[] | null;
}

type Tab = 'recipients' | 'history';

const changeLabels: Record<string, TranslationKey> = {
    'scholarship_scheme.created': 'scholarships.changes.created',
    'scholarship_scheme.updated': 'scholarships.changes.updated',
};

const stepTitles: TranslationKey[] = ['scholarships.steps.proposed', 'scholarships.steps.vcApproves'];

export default function Scholarship({ scheme, canEdit, steps, history, ...options }: Props) {
    const { t, locale } = useTranslation();
    const amount = useAmount();
    const ruleText = useRuleText(options);
    const flash = usePage().flash;
    const [tab, setTab] = useState<Tab>('recipients');
    const [editing, setEditing] = useState(false);
    const [discarding, setDiscarding] = useState(false);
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
                        {scheme.status === 'approved' && (
                            <Button
                                size="lg"
                                variant="primary"
                                icon={<Users className="size-4" />}
                                disabled
                                title={t('common.comingSoon')}
                            >
                                {t('scholarships.awardStudents')}
                            </Button>
                        )}
                    </div>
                </header>

                {flash.status === 'schemeSaved' && <Notice>{t('scholarships.saved')}</Notice>}
                {flash.status === 'schemeSubmitted' && <Notice>{t('scholarships.submitted')}</Notice>}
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
                            title={`${amount(scheme.budget_cap)} XAF`}
                        >
                            {scheme.kind === 'fixed' && scheme.value > 0
                                ? t('scholarships.awardsFit', { count: Math.floor(scheme.budget_cap / scheme.value) })
                                : t('scholarships.capLead')}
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
                    {(['recipients', 'history'] as Tab[]).map((key) => (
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
                        </button>
                    ))}
                </div>

                {tab === 'recipients' && (
                    <section className="rounded-xl border border-border bg-bg">
                        <EmptyState icon={<Users className="size-6" />} title={t('scholarships.noRecipients')}>
                            {scheme.status === 'approved'
                                ? t('scholarships.noRecipientsApproved')
                                : t('scholarships.noRecipientsLead')}
                        </EmptyState>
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

function Setting({ label, title, children }: { label: string; title?: string; children?: ReactNode }) {
    return (
        <div className="flex flex-col gap-1.5 rounded-lg border border-border p-4">
            <span className="text-sm text-text-muted">{label}</span>
            {title && <span className="text-md font-semibold">{title}</span>}
            {children && <span className="text-sm text-text-muted">{children}</span>}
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
