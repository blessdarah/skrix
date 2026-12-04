import { Link, router, usePage } from '@inertiajs/react';
import {
    ArrowRight,
    Check,
    ChevronLeft,
    CircleAlert,
    CircleSlash,
    FileText,
    Info,
    Lock,
    Mail,
    MessageSquare,
    Receipt,
    RotateCcw,
    X,
} from 'lucide-react';
import { type ReactNode, useEffect, useRef, useState } from 'react';

import type { Application, Lists } from '@/components/Application';
import { Button } from '@/components/Button';
import { CodePill } from '@/components/Catalogue';
import { useAmount, useDay } from '@/components/Fees';
import { Field, TextInput } from '@/components/Field';
import { channelNames, formatPhone, useWhen } from '@/components/Payments';
import { Select } from '@/components/Select';
import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

const decided = ['admitted', 'waitlisted', 'not_admitted'];
const reviewing = ['in_vetting', 'shortlisted'];
const outcomeTones: Record<string, string> = {
    admitted: 'bg-leaf-50 text-leaf-700',
    waitlisted: 'bg-amber-50 text-amber-700',
    not_admitted: 'bg-sand-100 text-text-muted',
};

export function StatusPill({ status }: { status: string }) {
    const { t } = useTranslation();
    const tone =
        status === 'withdrawn'
            ? 'bg-sand-100 text-text-muted'
            : status === 'needs_info'
              ? 'bg-amber-50 text-amber-700'
              : decided.includes(status)
                ? outcomeTones[status]
                : reviewing.includes(status)
                  ? 'bg-violet-50 text-violet-700'
                  : 'bg-cobalt-50 text-cobalt-700';

    return (
        <span className={cn('flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-sm font-semibold', tone)}>
            <span className="size-1.5 rounded-full bg-current" aria-hidden />
            {t(`apply.status.states.${status}` as TranslationKey)}
        </span>
    );
}

export function Card({
    title,
    aside,
    children,
    className,
}: {
    title?: ReactNode;
    aside?: ReactNode;
    children: ReactNode;
    className?: string;
}) {
    return (
        <section className={cn('flex flex-col gap-4 rounded-xl border border-border bg-bg p-4 md:p-6', className)}>
            {(title || aside) && (
                <header className="flex flex-wrap items-center justify-between gap-2">
                    {title && <h2 className="grow text-lg font-semibold">{title}</h2>}
                    {aside && <span className="text-sm text-text-muted">{aside}</span>}
                </header>
            )}
            {children}
        </section>
    );
}

type Node = {
    key: string;
    title: string;
    note: string | null;
    state: 'done' | 'current' | 'attention' | 'todo';
};

function Timeline({ application }: { application: Application }) {
    const { t } = useTranslation();
    const day = useDay();
    const status = application.status;
    const intake = application.intake;
    const paid = application.fee_payment?.status === 'succeeded';
    const accepted = (application.documents ?? []).filter((d) => d.status === 'verified').length;
    const total = (application.documents ?? []).length;
    const checked = reviewing.includes(status) || decided.includes(status);

    const nodes: Node[] = [
        {
            key: 'submitted',
            title: t('apply.status.timeline.submitted'),
            note: application.submitted_at
                ? [day(application.submitted_at.slice(0, 10)), paid && t('apply.status.timeline.feePaid')]
                      .filter(Boolean)
                      .join(' · ')
                : null,
            state: 'done',
        },
        {
            key: 'documents',
            title: t('apply.status.timeline.documents'),
            note: checked
                ? t('apply.status.timeline.allAccepted')
                : status === 'needs_info'
                  ? t('apply.status.timeline.waitingOnYou', { count: accepted, total })
                  : t('apply.status.timeline.checking'),
            state: checked ? 'done' : status === 'needs_info' ? 'attention' : 'current',
        },
        {
            key: 'review',
            title: t('apply.status.timeline.review'),
            note:
                reviewing.includes(status) || decided.includes(status)
                    ? t('apply.status.timeline.reviewing')
                    : t('apply.status.timeline.afterDocuments'),
            state: decided.includes(status) ? 'done' : reviewing.includes(status) ? 'current' : 'todo',
        },
        {
            key: 'decision',
            title: t('apply.status.timeline.decision'),
            note: decided.includes(status)
                ? t('apply.status.timeline.published')
                : intake.letters_by
                  ? day(intake.letters_by)
                  : null,
            state: decided.includes(status) ? 'done' : 'todo',
        },
    ];

    return (
        <ol className="grid gap-4 sm:grid-cols-4 sm:gap-0">
            {nodes.map((node, i) => (
                <li key={node.key} className="relative flex gap-3 sm:flex-col sm:gap-3 sm:pr-4">
                    {i < nodes.length - 1 && (
                        <span
                            aria-hidden
                            className={cn(
                                'absolute top-7 left-3 h-[calc(100%-4px)] w-0.5 sm:top-3 sm:left-7 sm:h-0.5 sm:w-[calc(100%-28px)]',
                                node.state === 'done' ? 'bg-leaf-500' : 'bg-sand-200',
                            )}
                        />
                    )}
                    <span
                        aria-hidden
                        className={cn(
                            'relative z-10 flex size-6 shrink-0 items-center justify-center rounded-full',
                            node.state === 'done' && 'bg-leaf-500 text-white',
                            node.state === 'current' && 'border-2 border-cobalt-600 bg-bg',
                            node.state === 'attention' && 'bg-amber-500 text-white',
                            node.state === 'todo' && 'border-2 border-sand-300 bg-bg',
                        )}
                    >
                        {node.state === 'done' && <Check className="size-3.5" />}
                        {node.state === 'current' && <span className="size-2 rounded-full bg-cobalt-600" />}
                        {node.state === 'attention' && <span className="text-xs font-bold">!</span>}
                    </span>
                    <span className="flex flex-col gap-0.5">
                        <span
                            className={cn(
                                'text-base font-semibold',
                                node.state === 'current' && 'text-cobalt-700',
                                node.state === 'attention' && 'text-amber-700',
                                node.state === 'todo' && 'font-medium text-text-muted',
                            )}
                        >
                            {node.title}
                        </span>
                        {node.note && <span className="text-sm text-text-muted">{node.note}</span>}
                    </span>
                </li>
            ))}
        </ol>
    );
}

function DocumentStatus({ status }: { status: string }) {
    const { t } = useTranslation();

    return (
        <span
            className={cn(
                'text-sm font-medium',
                status === 'verified' && 'text-leaf-700',
                status === 'rejected' && 'text-red-700',
                status === 'uploaded' && 'text-text-muted',
            )}
        >
            {t(`apply.status.documentStates.${status}` as TranslationKey)}
        </span>
    );
}

/** What an applicant sees once their application is in. */
export function StatusDashboard({
    application,
    applicant,
    amendable,
    withdrawable,
    reapply,
    today,
    onAnswers,
}: {
    application: Application;
    applicant: { name: string; phone: string | null };
    amendable: boolean;
    withdrawable: boolean;
    reapply: boolean;
    today: string;
    onAnswers: (section?: string) => void;
}) {
    const { t, locale } = useTranslation();
    const day = useDay();
    const amount = useAmount();
    const when = useWhen();
    const { flash } = usePage();
    const [withdrawing, setWithdrawing] = useState(false);
    const intake = application.intake;
    const choices = [...(application.choices ?? [])].sort((a, b) => a.rank - b.rank);
    const payment = application.fee_payment?.status === 'succeeded' ? application.fee_payment : null;
    const withdrawn = application.status === 'withdrawn';
    const intakeName = locale === 'fr' && intake.name_fr ? intake.name_fr : intake.name;
    const uploaded = new Map((application.documents ?? []).map((d) => [d.key, d]));
    const requests = (application.documents ?? []).filter((d) => d.status === 'rejected');
    const label = (key: string) => {
        const asked = intake.documents.find((d) => d.key === key);

        return asked ? (locale === 'fr' && asked.label_fr ? asked.label_fr : asked.label) : key;
    };

    const note =
        application.status === 'needs_info'
            ? t('apply.status.notes.needsInfo')
            : decided.includes(application.status)
              ? t('apply.status.notes.decided')
              : application.status === 'submitted'
                ? t('apply.status.notes.submitted', {
                      phone: formatPhone(applicant.phone),
                  })
                : t('apply.status.notes.reviewing', {
                      phone: formatPhone(applicant.phone),
                  });

    return (
        <div className="mx-auto flex max-w-page flex-col gap-6">
            <header className="flex flex-wrap items-end justify-between gap-4">
                <div className="flex flex-col gap-1.5">
                    <span className="text-sm text-text-muted">{day(today.slice(0, 10))}</span>
                    <div className="flex flex-wrap items-center gap-3">
                        <h1 className="font-display text-2xl font-semibold tracking-tight">
                            {t('apply.status.title')}
                        </h1>
                        <StatusPill status={application.status} />
                    </div>
                    <span className="flex flex-wrap items-center gap-2 text-base text-text-muted">
                        {application.number && <CodePill>{application.number}</CodePill>}
                        {[applicant.name, choices[0]?.programme.name, intakeName].filter(Boolean).join(' · ')}
                        {withdrawn && ` · ${t('apply.status.readOnly')}`}
                    </span>
                </div>
                <div className="flex items-center gap-3">
                    {withdrawable && (
                        <Button
                            variant="ghost"
                            className="text-red-700 hover:bg-red-50"
                            onClick={() => setWithdrawing(true)}
                        >
                            {t('apply.status.withdraw')}
                        </Button>
                    )}
                    <Button onClick={() => onAnswers()}>
                        <FileText className="size-4" aria-hidden />
                        {t('apply.status.viewAnswers')}
                    </Button>
                </div>
            </header>

            <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_360px]">
                <div className="flex min-w-0 flex-col gap-6">
                    {withdrawn ? (
                        <>
                            <p className="flex items-start gap-3 rounded-xl border border-cobalt-200 bg-cobalt-50 px-4 py-3">
                                <Info className="mt-0.5 size-4 shrink-0 text-cobalt-700" aria-hidden />
                                <span className="flex flex-col gap-0.5">
                                    <span className="text-base font-semibold text-cobalt-800">
                                        {flash.status === 'applicationWithdrawn'
                                            ? t('apply.status.withdrawnJust')
                                            : t('apply.status.withdrawnTitle')}
                                    </span>
                                    <span className="text-sm">
                                        {payment
                                            ? t('apply.status.withdrawnLeadPaid', {
                                                  amount: amount(payment.amount),
                                              })
                                            : t('apply.status.withdrawnLead')}
                                    </span>
                                </span>
                            </p>
                            <Card title={t('apply.status.history')}>
                                <ol className="flex flex-col gap-4">
                                    {application.submitted_at && (
                                        <HistoryItem
                                            done
                                            title={t('apply.status.timeline.submitted')}
                                            note={when(application.submitted_at)}
                                        />
                                    )}
                                    {application.withdrawn_at && (
                                        <HistoryItem
                                            title={t('apply.status.withdrawnByYou')}
                                            note={[
                                                when(application.withdrawn_at),
                                                application.withdraw_reason && `“${application.withdraw_reason}”`,
                                            ]
                                                .filter(Boolean)
                                                .join(' · ')}
                                        />
                                    )}
                                </ol>
                            </Card>
                        </>
                    ) : (
                        <>
                            {requests.map((request) => (
                                <ActionNeeded
                                    key={request.id}
                                    document={label(request.key)}
                                    note={request.note ?? ''}
                                    dueOn={request.due_on ?? today}
                                    today={today}
                                    onUpload={amendable ? () => onAnswers('documents') : undefined}
                                />
                            ))}
                            {decided.includes(application.status) && (
                                <DecisionReady href={`/apply/applications/${application.id}/decision`} />
                            )}
                            <Card
                                title={t('apply.status.where')}
                                aside={
                                    application.updated_at &&
                                    t('apply.status.updated', {
                                        when: when(application.updated_at),
                                    })
                                }
                            >
                                <Timeline application={application} />
                                <p
                                    className={cn(
                                        'flex items-start gap-2.5 rounded-lg px-3 py-2.5 text-base',
                                        application.status === 'needs_info'
                                            ? 'bg-amber-50 text-amber-800'
                                            : 'bg-sand-50 text-text',
                                    )}
                                >
                                    {application.status === 'needs_info' ? (
                                        <CircleAlert className="mt-1 size-4 shrink-0" aria-hidden />
                                    ) : (
                                        <Info className="mt-1 size-4 shrink-0 text-text-muted" aria-hidden />
                                    )}
                                    {note}
                                </p>
                            </Card>
                        </>
                    )}

                    {!withdrawn && (
                        <div className="grid gap-6 md:grid-cols-2">
                            <Card
                                title={t('apply.status.choices')}
                                aside={
                                    <span className="flex items-center gap-1.5">
                                        <Lock className="size-3.5" aria-hidden />
                                        {t('apply.status.lockedAtSubmit')}
                                    </span>
                                }
                            >
                                <ol className="flex flex-col">
                                    {Array.from({ length: intake.max_choices }, (_, i) => choices[i]).map(
                                        (choice, i) => (
                                            <li
                                                key={choice?.id ?? `empty-${i}`}
                                                className="flex items-center gap-3 border-b border-sand-100 py-3 last:border-b-0"
                                            >
                                                <span
                                                    className={cn(
                                                        'flex size-7 shrink-0 items-center justify-center rounded-md text-sm font-semibold',
                                                        !choice
                                                            ? 'border border-dashed border-sand-300 text-text-muted'
                                                            : i === 0
                                                              ? 'bg-cobalt-50 text-cobalt-700'
                                                              : 'bg-sand-100',
                                                    )}
                                                >
                                                    {i + 1}
                                                </span>
                                                {choice ? (
                                                    <>
                                                        <span className="grow text-base font-medium">
                                                            {choice.programme.name}
                                                        </span>
                                                        <CodePill>{choice.programme.code}</CodePill>
                                                    </>
                                                ) : (
                                                    <span className="text-base text-text-muted">
                                                        {t('apply.status.noChoice', { rank: i + 1 })}
                                                    </span>
                                                )}
                                            </li>
                                        ),
                                    )}
                                </ol>
                            </Card>
                            <Card
                                title={
                                    <span className="flex w-full items-center justify-between gap-3">
                                        {t('apply.form.steps.documents')}
                                        {amendable && (
                                            <Button size="sm" onClick={() => onAnswers('documents')}>
                                                {t('apply.status.replaceFile')}
                                            </Button>
                                        )}
                                    </span>
                                }
                            >
                                <ul className="flex flex-col gap-3">
                                    {intake.documents
                                        .filter((d) => uploaded.has(d.key))
                                        .map((d) => {
                                            const file = uploaded.get(d.key);
                                            return (
                                                <li key={d.key} className="flex items-center gap-2.5 text-base">
                                                    <span
                                                        className={cn(
                                                            'flex size-5 shrink-0 items-center justify-center rounded-full',
                                                            file?.status === 'verified'
                                                                ? 'bg-leaf-50 text-leaf-700'
                                                                : file?.status === 'rejected'
                                                                  ? 'bg-red-50 text-red-700'
                                                                  : 'bg-sand-100 text-text-muted',
                                                        )}
                                                        aria-hidden
                                                    >
                                                        {file?.status === 'rejected' ? (
                                                            <X className="size-3" />
                                                        ) : (
                                                            <Check className="size-3" />
                                                        )}
                                                    </span>
                                                    <span className="grow">
                                                        {locale === 'fr' && d.label_fr ? d.label_fr : d.label}
                                                    </span>
                                                    <DocumentStatus status={file?.status ?? 'uploaded'} />
                                                </li>
                                            );
                                        })}
                                </ul>
                            </Card>
                        </div>
                    )}
                </div>

                <aside className="flex flex-col gap-6">
                    {payment && (
                        <section className="flex flex-col gap-4 rounded-xl border border-border bg-bg p-4">
                            <div className="flex items-start gap-3">
                                <span className="flex size-10 shrink-0 items-center justify-center rounded-md bg-leaf-50 text-leaf-700">
                                    <Receipt className="size-4" aria-hidden />
                                </span>
                                <span className="flex flex-col">
                                    <span className="text-base font-semibold">
                                        {t('apply.status.paid', { amount: amount(payment.amount) })}
                                    </span>
                                    <span className="text-sm text-text-muted">
                                        {t(channelNames[payment.channel])} {formatPhone(payment.phone)}
                                        {payment.paid_at && ` · ${when(payment.paid_at)}`}
                                    </span>
                                </span>
                            </div>
                            <div className="flex items-center justify-between border-t border-sand-100 pt-3">
                                <CodePill>{payment.number}</CodePill>
                                <span className="text-sm text-text-muted" title={t('common.comingSoon')}>
                                    {withdrawn ? t('apply.status.keptForRecords') : t('apply.status.receiptSoon')}
                                </span>
                            </div>
                        </section>
                    )}

                    {withdrawn ? (
                        reapply && (
                            <section className="flex flex-col gap-3 rounded-xl border border-border bg-bg p-4">
                                <h2 className="text-base font-semibold">{t('apply.status.changedMind')}</h2>
                                <p className="text-sm text-text-muted">
                                    {intake.closes_on &&
                                        t('apply.status.changedMindLead', {
                                            date: day(intake.closes_on),
                                            fee: amount(intake.form_fee),
                                        })}
                                </p>
                                <Button
                                    onClick={() =>
                                        router.post('/apply/applications', {
                                            admission_intake_id: intake.id,
                                        })
                                    }
                                >
                                    <RotateCcw className="size-4" aria-hidden />
                                    {t('apply.status.startAgain')}
                                </Button>
                            </section>
                        )
                    ) : (
                        <section className="flex flex-col gap-1 rounded-xl border border-border bg-bg p-4 text-sm">
                            <h2 className="mb-2 text-base font-semibold">{t('apply.status.keyDates')}</h2>
                            {(
                                [
                                    [
                                        t('apply.status.editUntil'),
                                        amendable && intake.closes_on
                                            ? day(intake.closes_on)
                                            : t('apply.status.locked'),
                                    ],
                                    [t('apply.status.decisions'), intake.letters_by && day(intake.letters_by)],
                                    [t('apply.status.acceptBy'), intake.accept_by && day(intake.accept_by)],
                                ] as Array<[string, string | null]>
                            )
                                .filter(([, value]) => value)
                                .map(([label, value]) => (
                                    <div
                                        key={label}
                                        className="flex items-center justify-between gap-4 border-b border-sand-100 py-2.5 last:border-b-0"
                                    >
                                        <span className="text-text-muted">{label}</span>
                                        <span className="font-semibold">{value}</span>
                                    </div>
                                ))}
                        </section>
                    )}

                    <section className="flex flex-col gap-3 rounded-xl border border-border bg-bg p-4 text-sm">
                        <h2 className="text-base font-semibold">{t('apply.status.help')}</h2>
                        <p className="text-text-muted">{t('apply.status.helpLead')}</p>
                        <Button disabled title={t('common.comingSoon')}>
                            <MessageSquare className="size-4" aria-hidden />
                            {t('apply.status.ask')}
                        </Button>
                    </section>
                </aside>
            </div>

            {withdrawing && (
                <WithdrawDialog
                    application={application}
                    paidAmount={payment?.amount ?? 0}
                    onClose={() => setWithdrawing(false)}
                />
            )}
        </div>
    );
}

function DecisionReady({ href }: { href: string }) {
    const { t } = useTranslation();

    return (
        <section className="flex flex-col items-start gap-4 rounded-xl border border-cobalt-200 bg-bg p-4 md:flex-row md:items-center md:p-6">
            <span className="flex size-11 shrink-0 items-center justify-center rounded-lg bg-cobalt-50 text-cobalt-700">
                <Mail className="size-5" aria-hidden />
            </span>
            <span className="flex grow flex-col gap-1">
                <span className="text-lg font-semibold">{t('apply.decision.ready')}</span>
                <span className="text-base text-text-muted">{t('apply.decision.readyLead')}</span>
            </span>
            <Link
                href={href}
                className="flex shrink-0 items-center gap-2 whitespace-nowrap rounded-md bg-primary px-4 py-2.5 text-base font-semibold text-white hover:bg-primary-hover"
            >
                {t('apply.decision.see')}
                <ArrowRight className="size-4" aria-hidden />
            </Link>
        </section>
    );
}

function HistoryItem({ title, note, done = false }: { title: string; note: string; done?: boolean }) {
    return (
        <li className="flex items-start gap-3">
            <span
                className={cn(
                    'mt-0.5 flex size-5 shrink-0 items-center justify-center rounded-full',
                    done ? 'bg-leaf-50 text-leaf-700' : 'bg-sand-100 text-text-muted',
                )}
                aria-hidden
            >
                {done ? <Check className="size-3" /> : <X className="size-3" />}
            </span>
            <span className="flex flex-col">
                <span className="text-base font-semibold">{title}</span>
                <span className="text-sm text-text-muted">{note}</span>
            </span>
        </li>
    );
}

export function WithdrawDialog({
    application,
    paidAmount,
    onClose,
}: {
    application: Application;
    paidAmount: number;
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const amount = useAmount();
    const day = useDay();
    const dialog = useRef<HTMLDialogElement>(null);
    const [reason, setReason] = useState('');
    const [sending, setSending] = useState(false);
    const errors = usePage().props.errors as Record<string, string>;
    const programme = [...(application.choices ?? [])].sort((a, b) => a.rank - b.rank)[0]?.programme;
    const closes = application.intake.closes_on;

    useEffect(() => {
        if (!dialog.current?.open) dialog.current?.showModal();
    }, []);

    const facts: Array<[ReactNode, string]> = [
        ...(paidAmount > 0
            ? ([
                  [
                      <CircleSlash key="f" className="size-4" />,
                      t('apply.status.withdrawFee', { amount: amount(paidAmount) }),
                  ],
              ] as Array<[ReactNode, string]>)
            : []),
        [
            <RotateCcw key="u" className="size-4" />,
            closes ? t('apply.status.withdrawUndo', { date: day(closes) }) : t('apply.status.withdrawUndoNoDate'),
        ],
        [<MessageSquare key="s" className="size-4" />, t('apply.status.withdrawStops')],
    ];

    return (
        <dialog
            ref={dialog}
            aria-labelledby="withdraw-title"
            onCancel={(event) => {
                event.preventDefault();
                onClose();
            }}
            className="frost m-auto w-[460px] max-w-[calc(100vw-32px)] rounded-2xl p-6 text-text shadow-modal"
        >
            <div className="flex flex-col gap-5">
                <div className="flex items-start gap-3">
                    <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-red-600 text-white">
                        <CircleAlert className="size-5" aria-hidden />
                    </span>
                    <div className="flex flex-col gap-1">
                        <h2 id="withdraw-title" className="font-display text-xl font-semibold">
                            {t('apply.status.withdrawTitle')}
                        </h2>
                        <span className="flex items-center gap-2 text-sm text-text-muted">
                            {application.number && <CodePill>{application.number}</CodePill>}
                            {programme?.name}
                        </span>
                    </div>
                </div>
                <ul className="flex flex-col rounded-xl border border-border bg-bg text-base">
                    {facts.map(([icon, text], i) => (
                        <li
                            key={text}
                            className={cn(
                                'flex items-start gap-3 border-b border-sand-100 px-4 py-3 last:border-b-0',
                                i === 0 && paidAmount > 0 && 'font-semibold',
                            )}
                        >
                            <span className="mt-0.5 shrink-0 text-text-muted" aria-hidden>
                                {icon}
                            </span>
                            {text}
                        </li>
                    ))}
                </ul>
                <Field
                    label={t('apply.status.withdrawWhy')}
                    hint={t('apply.status.withdrawWhyHint')}
                    error={errors.reason}
                    aside={t('apply.status.optional')}
                >
                    {({ id, describedBy, invalid }) => (
                        <textarea
                            id={id}
                            aria-describedby={describedBy}
                            aria-invalid={invalid || undefined}
                            rows={3}
                            maxLength={200}
                            value={reason}
                            onChange={(event) => setReason(event.target.value)}
                            placeholder={t('apply.status.withdrawWhyPlaceholder')}
                            className="w-full rounded-md border border-border bg-bg px-3 py-2 text-base outline-none focus:border-cobalt-600"
                        />
                    )}
                </Field>
                <div className="flex flex-col gap-2">
                    <Button
                        variant="danger"
                        size="lg"
                        loading={sending}
                        onClick={() =>
                            router.post(
                                `/apply/applications/${application.id}/withdrawal`,
                                { reason },
                                {
                                    onStart: () => setSending(true),
                                    onFinish: () => setSending(false),
                                    onSuccess: onClose,
                                },
                            )
                        }
                    >
                        {t('apply.status.withdrawConfirm')}
                    </Button>
                    <Button size="lg" onClick={onClose}>
                        {t('apply.status.keep')}
                    </Button>
                </div>
            </div>
        </dialog>
    );
}

/** The contact details a submitted application may still change. */
function ActionNeeded({
    document,
    note,
    dueOn,
    today,
    onUpload,
}: {
    document: string;
    note: string;
    dueOn: string;
    today: string;
    onUpload?: () => void;
}) {
    const { t } = useTranslation();
    const day = useDay();
    const left = Math.round(
        (new Date(`${dueOn.slice(0, 10)}T00:00:00Z`).getTime() -
            new Date(`${today.slice(0, 10)}T00:00:00Z`).getTime()) /
            86_400_000,
    );

    return (
        <section className="flex gap-3 rounded-xl border border-amber-200 bg-amber-50 p-4">
            <span className="flex size-7 shrink-0 items-center justify-center rounded-full bg-amber-500 text-white">
                <CircleAlert className="size-4" aria-hidden />
            </span>
            <div className="flex min-w-0 grow flex-col items-start gap-1.5">
                <h2 className="text-base font-semibold text-amber-800">
                    {t('apply.status.action.title', { date: day(dueOn, false) })}
                </h2>
                <p className="text-sm text-amber-900">{t('apply.status.action.lead', { document })}</p>
                {note && <p className="text-base text-text">“{note}”</p>}
                <p className="text-sm font-semibold text-amber-700">
                    {left > 1 ? t('apply.status.action.daysLeft', { count: left }) : t('apply.status.action.lastDay')}
                </p>
                {onUpload && (
                    <Button size="sm" variant="primary" className="mt-1" onClick={onUpload}>
                        {t('apply.status.action.upload')}
                    </Button>
                )}
            </div>
        </section>
    );
}

export function ContactCard({
    application,
    lists,
    amendable,
}: {
    application: Application;
    lists: Lists;
    amendable: boolean;
}) {
    const { t } = useTranslation();
    const page = usePage();
    const flash = page.flash;
    const errors = page.props.errors as Record<string, string>;
    const [editing, setEditing] = useState(false);
    const [saving, setSaving] = useState(false);
    const [form, setForm] = useState({
        address: application.address ?? '',
        emergency_name: application.emergency_name ?? '',
        emergency_relationship: application.emergency_relationship ?? '',
        emergency_phone: application.emergency_phone ?? '',
    });
    const set = (key: keyof typeof form) => (value: string) => setForm((f) => ({ ...f, [key]: value }));
    const relationship = (value: string | null) =>
        value ? t(`apply.form.relationships.${value}` as TranslationKey) : '';

    return (
        <section className="rounded-xl border border-border bg-bg">
            <header className="flex items-center justify-between px-4 pt-3.5 pb-1">
                <h2 className="text-base font-semibold">{t('apply.status.contact')}</h2>
                {amendable && !editing && (
                    <Button size="sm" onClick={() => setEditing(true)}>
                        {t('apply.form.review.edit')}
                    </Button>
                )}
            </header>
            {editing ? (
                <div className="flex flex-col gap-4 px-4 pt-2 pb-4">
                    <Field label={t('apply.form.personal.address')} error={errors.address}>
                        {(props) => (
                            <TextInput
                                {...props}
                                value={form.address}
                                onChange={(e) => set('address')(e.target.value)}
                            />
                        )}
                    </Field>
                    <div className="grid gap-4 sm:grid-cols-2">
                        <Field label={t('apply.form.personal.emergencyName')} error={errors.emergency_name}>
                            {(props) => (
                                <TextInput
                                    {...props}
                                    value={form.emergency_name}
                                    onChange={(e) => set('emergency_name')(e.target.value)}
                                />
                            )}
                        </Field>
                        <Field label={t('apply.form.personal.relationship')} error={errors.emergency_relationship}>
                            {(props) => (
                                <Select
                                    id={props.id}
                                    value={form.emergency_relationship}
                                    onChange={set('emergency_relationship')}
                                    options={lists.relationships.map((r) => ({
                                        value: r,
                                        label: relationship(r),
                                    }))}
                                />
                            )}
                        </Field>
                    </div>
                    <Field label={t('apply.form.personal.emergencyPhone')} error={errors.emergency_phone}>
                        {(props) => (
                            <TextInput
                                {...props}
                                inputMode="tel"
                                value={form.emergency_phone}
                                onChange={(e) => set('emergency_phone')(e.target.value)}
                            />
                        )}
                    </Field>
                    <div className="flex justify-end gap-2">
                        <Button onClick={() => setEditing(false)}>{t('apply.status.cancel')}</Button>
                        <Button
                            variant="primary"
                            loading={saving}
                            onClick={() =>
                                router.put(`/apply/applications/${application.id}/contact`, form, {
                                    preserveScroll: true,
                                    onStart: () => setSaving(true),
                                    onFinish: () => setSaving(false),
                                    onSuccess: () => setEditing(false),
                                })
                            }
                        >
                            {t('apply.status.save')}
                        </Button>
                    </div>
                </div>
            ) : (
                <dl className="flex flex-col px-4 pb-2 text-base">
                    {flash.status === 'contactSaved' && (
                        <p className="mb-1 flex items-center gap-1.5 text-sm text-leaf-700">
                            <Check className="size-3.5" aria-hidden />
                            {t('apply.status.contactSaved')}
                        </p>
                    )}
                    {(
                        [
                            [t('apply.form.review.address'), application.address],
                            [
                                t('apply.form.review.emergency'),
                                application.emergency_name &&
                                    `${application.emergency_name} (${relationship(application.emergency_relationship).toLowerCase()}) · ${formatPhone(application.emergency_phone)}`,
                            ],
                        ] as Array<[string, string | null]>
                    ).map(([label, value]) => (
                        <div
                            key={label}
                            className="grid gap-1 border-b border-sand-100 py-2.5 last:border-b-0 sm:grid-cols-[160px_minmax(0,1fr)] sm:gap-4"
                        >
                            <dt className="text-sm text-text-muted">{label}</dt>
                            <dd>{value ?? '—'}</dd>
                        </div>
                    ))}
                </dl>
            )}
        </section>
    );
}

export function AnswersHeader({ application, onBack }: { application: Application; onBack: () => void }) {
    const { t } = useTranslation();
    const day = useDay();

    return (
        <div className="flex flex-col gap-1.5">
            <button
                type="button"
                onClick={onBack}
                className="flex items-center gap-1 self-start text-sm font-semibold text-cobalt-700 hover:underline"
            >
                <ChevronLeft className="size-4" aria-hidden />
                {t('apply.status.title')}
            </button>
            <h1 className="font-display text-2xl font-semibold tracking-tight">{t('apply.status.answersTitle')}</h1>
            <span className="flex flex-wrap items-center gap-2 text-sm text-text-muted">
                {application.number && <CodePill>{application.number}</CodePill>}
                {application.submitted_at &&
                    t('apply.status.answersLead', {
                        date: day(application.submitted_at.slice(0, 10)),
                    })}
            </span>
        </div>
    );
}

export function AmendNote({ application, amendable }: { application: Application; amendable: boolean }) {
    const { t } = useTranslation();
    const day = useDay();
    const closes = application.intake.closes_on;

    return amendable && closes ? (
        <section className="flex items-start gap-3 rounded-xl border border-cobalt-200 bg-cobalt-50 p-4 text-sm">
            <Info className="mt-0.5 size-4 shrink-0 text-cobalt-700" aria-hidden />
            <span className="flex flex-col gap-1">
                <span className="text-base font-semibold text-cobalt-800">
                    {t('apply.status.editUntilTitle', { date: day(closes) })}
                </span>
                {t('apply.status.editUntilLead')}
            </span>
        </section>
    ) : (
        <section className="flex items-start gap-3 rounded-xl border border-border bg-bg p-4 text-sm">
            <Lock className="mt-0.5 size-4 shrink-0 text-text-muted" aria-hidden />
            <span className="text-text-muted">{t('apply.status.allLocked')}</span>
        </section>
    );
}
