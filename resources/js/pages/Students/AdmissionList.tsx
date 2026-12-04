import { Head, router, usePage } from '@inertiajs/react';
import { Check, ClipboardCheck, Inbox } from 'lucide-react';
import { type ReactNode, useState } from 'react';

import { Avatar } from '@/components/Avatar';
import { Button } from '@/components/Button';
import { CodePill, DotPill } from '@/components/Catalogue';
import { Modal, Presence } from '@/components/Drawer';
import { EmptyState } from '@/components/EmptyState';
import { Field, TextArea } from '@/components/Field';
import { type Intake, intakeTitle } from '@/components/Intakes';
import { PageHeader } from '@/components/PageHeader';
import { RecordsTable } from '@/components/RecordsTable';
import { StudentsLayout } from '@/layouts/StaffLayout';
import { type TranslationKey, useTranslation } from '@/lib/i18n';
import { cn } from '@/lib/cn';

type Status = 'pending' | 'returned' | 'approved';
type Tab = 'programmes' | 'shortlisted' | 'waitlisted' | 'not_admitted';

interface List {
    id: number;
    code: string;
    version: number;
    status: Status;
    sent_at: string;
    approved_at: string | null;
    faculty_id: number;
    admission_intake_id: number;
    intake?: Intake;
    faculty?: { id: number; name: string; code: string };
    sent_by?: { id: number; name: string };
}

interface Programme {
    programme_id: number;
    name: string;
    code: string;
    places: number;
    shortlisted: number;
    waitlisted: number;
    not_admitted: number;
}

interface Row {
    id: number;
    number: string | null;
    applicant: string;
    status: string;
    programme: string;
    code: string;
    note: string | null;
    decided_by: string;
}

interface Page {
    data: Row[];
    current_page: number;
    per_page: number;
    total: number;
    from: number | null;
    to: number | null;
}

interface Step {
    action: 'submitted' | 'resubmitted' | 'approved' | 'returned';
    actor: string;
    comment: string | null;
    at: string;
}

interface Props {
    list: List;
    filter: { tab: Tab };
    programmes: Programme[];
    counts: Record<Tab, number>;
    applications: Page | null;
    trail: Step[];
    canDecide: boolean;
    canManage: boolean;
}

const tabs: Tab[] = ['programmes', 'shortlisted', 'waitlisted', 'not_admitted'];

export default function AdmissionList({
    list,
    filter,
    programmes,
    counts,
    applications,
    trail,
    canDecide,
    canManage,
}: Props) {
    const { t, locale } = useTranslation();
    const flash = usePage().flash as { status?: string };
    const { auth } = usePage().props;
    const [deciding, setDeciding] = useState<'approve' | 'return' | null>(null);
    const path = `/staff/students/admission-lists/${list.id}`;
    const visit = (params: { tab?: Tab; page?: number }) =>
        router.get(path, { tab: filter.tab, ...params }, { preserveState: true, preserveScroll: true });
    const faculty = list.faculty?.name ?? '';
    const places = programmes.reduce((sum, p) => sum + p.places, 0);
    const sent = trail.filter((s) => s.action === 'submitted' || s.action === 'resubmitted').at(-1);
    const returned = list.status === 'returned' ? trail.filter((s) => s.action === 'returned').at(-1) : undefined;
    const approved = trail.filter((s) => s.action === 'approved').at(-1);
    const when = (at: string) =>
        new Date(at).toLocaleString(locale, { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });
    const tabsProp = {
        active: filter.tab,
        onChange: (tab: string) => visit({ tab: tab as Tab, page: undefined }),
        segments: tabs.map((key) => ({
            key,
            label: t(`admissionList.tabs.${key}` as TranslationKey),
            count: counts[key] ?? 0,
            tone: key === 'programmes' ? ('primary' as const) : ('neutral' as const),
        })),
    };
    const crumbs = [
        { label: t('staff.studentsPanel.title') },
        ...(list.intake
            ? [
                  {
                      label: intakeTitle(list.intake, locale),
                      href: `/staff/students/reviews?intake=${list.admission_intake_id}`,
                  },
              ]
            : []),
        { label: t('admissionList.crumb') },
    ];

    return (
        <>
            <Head title={t('admissionList.title', { faculty })} />
            <div className="mx-auto flex w-full max-w-page flex-col gap-5">
                <PageHeader
                    crumbs={crumbs}
                    moduleIcon={<Inbox className="size-3.5" />}
                    title={t('admissionList.title', { faculty })}
                    meta={
                        <span className="order-last mt-1 flex items-center gap-2">
                            <CodePill>
                                {list.code} v{list.version}
                            </CodePill>
                            <ListStatus status={list.status} />
                        </span>
                    }
                    actions={
                        list.status === 'approved' && canManage ? (
                            <Button variant="primary" onClick={() => router.get(`${path}/letters`)}>
                                {t('letters.open')}
                            </Button>
                        ) : canDecide ? (
                            <>
                                <Button onClick={() => setDeciding('return')}>{t('admissionList.return')}</Button>
                                <Button variant="primary" onClick={() => setDeciding('approve')}>
                                    {t('admissionList.approve')}
                                </Button>
                            </>
                        ) : undefined
                    }
                />

                {flash.status?.startsWith('list.') && (
                    <p
                        role="status"
                        className="flex items-center gap-2 rounded-md bg-leaf-50 px-4 py-3 text-base text-leaf-700"
                    >
                        <Check className="size-4" aria-hidden />
                        {t(`admissionList.flash.${flash.status.replace('list.', '')}` as TranslationKey)}
                    </p>
                )}

                {list.status === 'pending' && sent && (
                    <Banner
                        tone="cobalt"
                        initials={sent.actor}
                        title={
                            canDecide
                                ? t('admissionList.waitingOnYou', { name: sent.actor })
                                : t('admissionList.withDean', { name: sent.actor })
                        }
                    >
                        {t('admissionList.sentAt', { when: when(sent.at) })}
                        {sent.comment && <q className="ml-1 italic">{sent.comment}</q>}
                    </Banner>
                )}
                {returned && (
                    <Banner
                        tone="amber"
                        initials={returned.actor}
                        title={t('admissionList.returnedBy', { name: returned.actor, when: when(returned.at) })}
                    >
                        <q className="italic">{returned.comment}</q>
                        {canManage && <span className="ml-1">{t('admissionList.returnedLead')}</span>}
                    </Banner>
                )}
                {list.status === 'approved' && approved && (
                    <Banner
                        tone="leaf"
                        initials={approved.actor}
                        title={t('admissionList.approvedBy', { name: approved.actor, when: when(approved.at) })}
                    >
                        {t('admissionList.approvedLead')}
                    </Banner>
                )}

                {filter.tab === 'programmes' ? (
                    <RecordsTable
                        rows={programmes}
                        rowKey={(p) => p.programme_id}
                        tabs={tabsProp}
                        summary={
                            programmes.length === 1
                                ? t('admissionList.programmeCountOne')
                                : t('admissionList.programmeCount', { count: programmes.length })
                        }
                        footerNote={t('admissionList.footer', {
                            admitted: counts.shortlisted ?? 0,
                            places,
                            waitlisted: counts.waitlisted ?? 0,
                        })}
                        empty={<EmptyState icon={<ClipboardCheck className="size-6" />} title={t('reviews.none')} />}
                        columns={[
                            {
                                key: 'programme',
                                header: t('reviews.programme'),
                                cell: (p) => <span className="font-semibold">{p.name}</span>,
                            },
                            {
                                key: 'code',
                                header: t('admissionList.code'),
                                width: '140px',
                                cell: (p) => <span className="font-mono text-sm">{p.code}</span>,
                            },
                            ...(['places', 'shortlisted', 'waitlisted', 'not_admitted'] as const).map((key) => ({
                                key,
                                header: t(`admissionList.columns.${key}` as TranslationKey),
                                width: '120px',
                                align: 'end' as const,
                                cell: (p: Programme) =>
                                    key === 'shortlisted' && p.shortlisted < p.places ? (
                                        <span className="flex flex-col items-end tabular-nums">
                                            {p.shortlisted}
                                            <span className="text-xs text-amber-700">
                                                {t('admissionList.unfilled', { count: p.places - p.shortlisted })}
                                            </span>
                                        </span>
                                    ) : (
                                        <span className="tabular-nums">{p[key]}</span>
                                    ),
                            })),
                        ]}
                    />
                ) : (
                    <RecordsTable
                        key={`${filter.tab}-${applications?.current_page}`}
                        rows={applications?.data ?? []}
                        rowKey={(row) => row.id}
                        tabs={tabsProp}
                        summary={t('reviews.match', { count: applications?.total ?? 0 })}
                        pagination={
                            applications
                                ? {
                                      from: applications.from ?? 0,
                                      to: applications.to ?? 0,
                                      total: applications.total,
                                      perPage: applications.per_page,
                                      onPrevious: () => visit({ page: applications.current_page - 1 }),
                                      onNext: () => visit({ page: applications.current_page + 1 }),
                                  }
                                : undefined
                        }
                        empty={<EmptyState icon={<ClipboardCheck className="size-6" />} title={t('reviews.none')} />}
                        columns={[
                            {
                                key: 'applicant',
                                header: t('admissionRecords.applicant'),
                                cell: (row) => (
                                    <a
                                        href={`/staff/students/applications/${row.id}`}
                                        className="flex items-center gap-3"
                                    >
                                        <Avatar name={row.applicant} size={28} />
                                        <span className="flex min-w-0 flex-col">
                                            <span className="truncate font-semibold">{row.applicant}</span>
                                            <span className="font-mono text-xs text-text-muted">
                                                {row.number ?? '—'}
                                            </span>
                                        </span>
                                    </a>
                                ),
                            },
                            {
                                key: 'programme',
                                header: t('reviews.programme'),
                                width: '140px',
                                cell: (row) => <CodePill>{row.code}</CodePill>,
                            },
                            {
                                key: 'note',
                                header: t('admissionList.note'),
                                cell: (row) => <span className="text-text-muted">{row.note ?? '—'}</span>,
                            },
                            {
                                key: 'decided_by',
                                header: t('admissionList.decidedBy'),
                                width: '180px',
                                cell: (row) => <span>{row.decided_by}</span>,
                            },
                        ]}
                    />
                )}

                <section className="flex flex-col gap-4 rounded-xl border border-border bg-bg px-5 py-4">
                    <h2 className="text-md font-semibold text-text">{t('admissionList.trail')}</h2>
                    <ol className="flex flex-wrap gap-x-12 gap-y-4">
                        {trail.map((step, index) => (
                            <li key={index} className="flex max-w-64 flex-col gap-0.5">
                                <span className="flex items-center gap-2 text-base font-semibold text-text">
                                    <span
                                        className={cn(
                                            'size-2 rounded-full',
                                            step.action === 'returned' ? 'bg-amber-500' : 'bg-leaf-500',
                                        )}
                                        aria-hidden
                                    />
                                    {t(`admissionList.steps.${step.action}` as TranslationKey)}
                                </span>
                                <span className="text-sm text-text-muted">
                                    {step.actor} · {when(step.at)}
                                </span>
                                {step.comment && <span className="text-sm text-text-subtle">“{step.comment}”</span>}
                            </li>
                        ))}
                        {list.status === 'pending' && (
                            <li className="flex flex-col gap-0.5">
                                <span className="flex items-center gap-2 text-base font-semibold text-text">
                                    <span className="size-2 rounded-full bg-amber-500" aria-hidden />
                                    {t('admissionList.steps.waiting')}
                                </span>
                                <span className="text-sm text-text-muted">
                                    {t('admissionList.deanOf', { faculty })}
                                </span>
                            </li>
                        )}
                    </ol>
                </section>
            </div>

            <Presence when={deciding}>
                {(kind) => (
                    <DecideModal
                        kind={kind}
                        path={path}
                        admitted={counts.shortlisted ?? 0}
                        waitlisted={counts.waitlisted ?? 0}
                        programmes={programmes.length}
                        signer={auth?.user?.name ?? ''}
                        onClose={() => setDeciding(null)}
                    />
                )}
            </Presence>
        </>
    );
}

AdmissionList.layout = StudentsLayout;

export function ListStatus({ status }: { status: Status }) {
    const { t } = useTranslation();
    const tone = status === 'approved' ? 'leaf' : status === 'returned' ? 'red' : 'amber';

    return <DotPill tone={tone}>{t(`admissionList.status.${status}` as TranslationKey)}</DotPill>;
}

function Banner({
    tone,
    initials,
    title,
    children,
}: {
    tone: 'cobalt' | 'amber' | 'leaf';
    initials: string;
    title: string;
    children: ReactNode;
}) {
    const classes = {
        cobalt: 'border-cobalt-200 bg-cobalt-50 [--title:var(--color-cobalt-700)]',
        amber: 'border-amber-200 bg-amber-50 [--title:var(--color-amber-800)]',
        leaf: 'border-leaf-200 bg-leaf-50 [--title:var(--color-leaf-700)]',
    }[tone];

    return (
        <div className={cn('flex items-start gap-4 rounded-xl border px-5 py-4', classes)}>
            <Avatar name={initials} size={32} />
            <div className="flex flex-col gap-0.5">
                <span className="text-base font-semibold text-[var(--title)]">{title}</span>
                <span className="text-base text-text">{children}</span>
            </div>
        </div>
    );
}

function DecideModal({
    kind,
    path,
    admitted,
    waitlisted,
    programmes,
    signer,
    onClose,
}: {
    kind: 'approve' | 'return';
    path: string;
    admitted: number;
    waitlisted: number;
    programmes: number;
    signer: string;
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const errors = usePage().props.errors as Record<string, string>;
    const [comment, setComment] = useState('');
    const [sending, setSending] = useState(false);
    const approving = kind === 'approve';
    const submit = () => {
        setSending(true);
        router.post(
            `${path}/${approving ? 'approval' : 'return'}`,
            { comment: comment.trim() === '' ? null : comment },
            { preserveScroll: true, onSuccess: onClose, onFinish: () => setSending(false) },
        );
    };

    return (
        <Modal
            open
            width={460}
            onClose={onClose}
            title={
                !approving
                    ? t('admissionList.returnTitle')
                    : admitted === 1
                      ? t('admissionList.approveTitleOne')
                      : t('admissionList.approveTitle', { count: admitted })
            }
            actionsNote={signer ? t('admissionList.signedAs', { name: signer }) : undefined}
            actions={
                <>
                    <Button onClick={onClose}>{t('common.cancel')}</Button>
                    <Button variant="primary" disabled={sending} onClick={submit}>
                        {approving ? t('admissionList.approveConfirm') : t('admissionList.returnConfirm')}
                    </Button>
                </>
            }
        >
            <div className="flex flex-col gap-4">
                <p>
                    {approving
                        ? programmes === 1
                            ? t('admissionList.approveLeadOne', { waitlisted })
                            : t('admissionList.approveLead', { programmes, waitlisted })
                        : t('admissionList.returnLead')}
                </p>
                <Field
                    label={approving ? t('admissionList.comment') : t('admissionList.reason')}
                    aside={approving ? t('reviews.modal.optional') : undefined}
                    error={errors.comment}
                >
                    {(field) => (
                        <TextArea
                            id={field.id}
                            aria-describedby={field.describedBy}
                            value={comment}
                            maxLength={2000}
                            invalid={field.invalid}
                            placeholder={
                                approving ? t('admissionList.commentPlaceholder') : t('admissionList.reasonPlaceholder')
                            }
                            onChange={(event) => setComment(event.target.value)}
                        />
                    )}
                </Field>
            </div>
        </Modal>
    );
}
