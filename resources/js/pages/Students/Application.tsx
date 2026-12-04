import { Head, router, usePage } from '@inertiajs/react';
import { Check, CircleAlert, CircleCheck, ExternalLink, FileText, FileUser, Lock, MessageSquare } from 'lucide-react';
import { useState } from 'react';

import type { ExamResults, Sitting } from '@/components/Application';
import { StatusPill } from '@/components/ApplicationStatus';
import { Avatar } from '@/components/Avatar';
import { Button } from '@/components/Button';
import { CodePill, DotPill } from '@/components/Catalogue';
import { Drawer, Presence } from '@/components/Drawer';
import { EmptyState } from '@/components/EmptyState';
import { useAmount, useDay } from '@/components/Fees';
import { Field, TextArea, TextInput } from '@/components/Field';
import { Glance } from '@/components/Glance';
import { type Intake, intakeTitle } from '@/components/Intakes';
import { Breadcrumb } from '@/components/PageHeader';
import { formatPhone, type Payment } from '@/components/Payments';
import { Facts } from '@/components/RecordPage';
import { UnderlineTabs } from '@/components/UnderlineTabs';
import { StudentsLayout } from '@/layouts/StaffLayout';
import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

interface StoredFile {
    id: number;
    original_name: string;
    size: number;
    mime_type: string;
}

interface Document {
    id: number;
    key: string;
    status: 'uploaded' | 'verified' | 'rejected';
    note: string | null;
    due_on: string | null;
    reviewed_at: string | null;
    created_at: string;
    stored_file: StoredFile;
    previous_stored_file?: StoredFile | null;
    reviewed_by?: { name: string } | null;
    url: string;
    previous_url: string;
}

interface Record {
    id: number;
    number: string | null;
    status: string;
    date_of_birth: string | null;
    sex: string | null;
    nationality: string | null;
    region_of_origin: string | null;
    town_of_origin: string | null;
    id_type: string | null;
    id_last4: string | null;
    address: string | null;
    emergency_name: string | null;
    emergency_relationship: string | null;
    emergency_phone: string | null;
    exam: ExamResults | null;
    submitted_at: string | null;
    user: { id: number; name: string; email: string; phone: string | null };
    intake: Intake;
    choices?: {
        id: number;
        rank: number;
        programme: { name: string; code: string; department?: { faculty?: { name: string } } };
    }[];
    fee_payment?: Payment | null;
}

interface Event {
    id: number;
    action: string;
    at: string;
    actor: string;
    role: string | null;
    self: boolean;
    document: string;
}

interface Props {
    application: Record;
    documents: Document[];
    history: Event[];
    canManage: boolean;
    reviewable: boolean;
    today: string;
}

type Tab = 'overview' | 'documents' | 'payments' | 'history';

const reasons = ['blurred', 'cut', 'wrong', 'expired', 'name'] as const;
type Reason = (typeof reasons)[number];

export default function Application({ application, documents, history, canManage, reviewable, today }: Props) {
    const { t, locale } = useTranslation();
    const day = useDay();
    const { flash } = usePage();
    const [tab, setTab] = useState<Tab>(() => {
        const asked = new URLSearchParams(window.location.search).get('tab');

        return asked === 'documents' || asked === 'payments' || asked === 'history' ? asked : 'overview';
    });
    const [requesting, setRequesting] = useState<Document | null>(null);
    const verified = documents.filter((d) => d.status === 'verified').length;
    const toCheck = documents.filter((d) => d.status === 'uploaded');
    const rejected = documents.find((d) => d.status === 'rejected');
    const label = (key: string) => {
        const asked = application.intake.documents.find((d) => d.key === key);

        return asked ? (locale === 'fr' && asked.label_fr ? asked.label_fr : asked.label) : key;
    };
    const paid = application.fee_payment?.status === 'succeeded';
    const glance = [
        application.submitted_at
            ? t('admissionRecords.glanceSubmitted', { date: day(application.submitted_at, false) })
            : t('admissionRecords.glanceDraft'),
        paid && t('admissionRecords.glanceFee'),
        t('admissionRecords.glanceDocuments', { verified, total: application.intake.documents.length }),
    ]
        .filter(Boolean)
        .join(' · ');
    const choose = (next: Tab) => {
        setTab(next);
        const url = new URL(window.location.href);
        url.searchParams.set('tab', next);
        window.history.replaceState(window.history.state, '', url);
    };

    return (
        <>
            <Head title={application.user.name} />
            <div className="mx-auto flex w-full max-w-page flex-col gap-5">
                <header className="flex flex-col gap-4">
                    <Breadcrumb
                        icon={<FileUser className="size-3.5" />}
                        crumbs={[
                            { label: t('staff.studentsPanel.title') },
                            {
                                label: t('admissionRecords.crumb'),
                                href: `/staff/students/applications?intake=${application.intake.id}`,
                            },
                            { label: application.user.name },
                        ]}
                    />
                    <div className="flex flex-wrap items-start gap-4">
                        <Avatar name={application.user.name} size={56} />
                        <div className="flex min-w-0 grow flex-col gap-1.5">
                            <h1 className="font-display text-xl font-semibold tracking-tight">
                                {application.user.name}
                            </h1>
                            <div className="flex flex-wrap items-center gap-2 text-sm text-text-muted">
                                {application.number && <CodePill>{application.number}</CodePill>}
                                <StatusPill status={application.status} />
                                <span>{intakeTitle(application.intake, locale)}</span>
                            </div>
                        </div>
                        <Button
                            icon={<MessageSquare className="size-4" />}
                            disabled
                            title={t('admissionRecords.messagesSoon')}
                        >
                            {t('admissionRecords.message')}
                        </Button>
                    </div>
                </header>

                {(flash.status === 'documentVerified' || flash.status === 'copyRequested') && (
                    <p
                        role="status"
                        className="flex items-center gap-2 rounded-md bg-leaf-50 px-4 py-3 text-base text-leaf-700"
                    >
                        <CircleCheck className="size-4" aria-hidden />
                        {t(
                            flash.status === 'documentVerified'
                                ? 'admissionRecords.verified'
                                : 'admissionRecords.copyRequested',
                        )}
                    </p>
                )}

                <Glance
                    title={t('admissionRecords.glance')}
                    lead={glance}
                    stats={[
                        {
                            label: t('admissionRecords.stats.submitted'),
                            value: application.submitted_at ? day(application.submitted_at) : '—',
                        },
                        {
                            label: t('admissionRecords.stats.documents'),
                            value: `${verified}/${application.intake.documents.length}`,
                        },
                        {
                            label: t('admissionRecords.stats.fee'),
                            value: application.fee_payment
                                ? t(`admissionRecords.payment.${application.fee_payment.status}` as TranslationKey)
                                : '—',
                        },
                        { label: t('admissionRecords.stats.choices'), value: application.choices?.length ?? 0 },
                    ]}
                />

                <UnderlineTabs
                    active={tab}
                    onChange={(key) => choose(key as Tab)}
                    tabs={[
                        { key: 'overview', label: t('admissionRecords.tabs.overview') },
                        {
                            key: 'documents',
                            label: t('admissionRecords.tabs.documents'),
                            count: toCheck.length || undefined,
                        },
                        { key: 'payments', label: t('admissionRecords.tabs.payments') },
                        { key: 'history', label: t('admissionRecords.tabs.history') },
                    ]}
                />

                {tab === 'overview' && (
                    <div className="grid gap-5 lg:grid-cols-[minmax(0,1fr)_340px]">
                        <div className="flex min-w-0 flex-col gap-5">
                            <Choices application={application} />
                            <Exam exam={application.exam} />
                        </div>
                        <aside className="flex flex-col gap-5">
                            {reviewable && toCheck.length > 0 && (
                                <Callout
                                    title={
                                        toCheck.length === 1
                                            ? t('admissionRecords.toCheckOne')
                                            : t('admissionRecords.toCheckTitle', { count: toCheck.length })
                                    }
                                    lead={t('admissionRecords.toCheckLead')}
                                    action={t('admissionRecords.openDocuments')}
                                    onAction={() => choose('documents')}
                                />
                            )}
                            {rejected?.due_on && (
                                <Callout
                                    title={t('admissionRecords.waitingTitle')}
                                    lead={t('admissionRecords.waitingLead', { date: day(rejected.due_on) })}
                                    action={t('admissionRecords.openDocuments')}
                                    onAction={() => choose('documents')}
                                />
                            )}
                            <Applicant application={application} />
                        </aside>
                    </div>
                )}

                {tab === 'documents' && (
                    <Documents
                        application={application}
                        documents={documents}
                        label={label}
                        canReview={canManage && reviewable}
                        canManage={canManage}
                        onRequest={setRequesting}
                    />
                )}

                {tab === 'payments' && <Payments payment={application.fee_payment ?? null} />}

                {tab === 'history' && <History history={history} label={label} />}
            </div>

            <Presence when={requesting}>
                {(document) => (
                    <RequestDrawer
                        application={application}
                        document={document}
                        label={label(document.key)}
                        today={today}
                        onClose={() => setRequesting(null)}
                    />
                )}
            </Presence>
        </>
    );
}

function Card({
    title,
    aside,
    children,
    className,
}: {
    title?: string;
    aside?: React.ReactNode;
    children: React.ReactNode;
    className?: string;
}) {
    return (
        <section className={cn('rounded-xl border border-border bg-bg', className)}>
            {(title || aside) && (
                <div className="flex items-center justify-between gap-3 px-5 pt-4 pb-3">
                    {title && <h2 className="text-md font-semibold">{title}</h2>}
                    {aside}
                </div>
            )}
            {children}
        </section>
    );
}

function Callout({
    title,
    lead,
    action,
    onAction,
}: {
    title: string;
    lead: string;
    action: string;
    onAction: () => void;
}) {
    return (
        <section className="flex gap-3 rounded-xl border border-amber-200 bg-amber-50 p-4">
            <span className="flex size-7 shrink-0 items-center justify-center rounded-full bg-amber-500 text-white">
                <CircleAlert className="size-4" aria-hidden />
            </span>
            <div className="flex flex-col items-start gap-2">
                <h2 className="text-base font-semibold text-amber-800">{title}</h2>
                <p className="text-sm text-amber-900/80">{lead}</p>
                <Button size="sm" onClick={onAction}>
                    {action}
                </Button>
            </div>
        </section>
    );
}

function Choices({ application }: { application: Record }) {
    const { t } = useTranslation();
    const choices = [...(application.choices ?? [])].sort((a, b) => a.rank - b.rank);

    return (
        <Card
            title={t('admissionRecords.choices')}
            aside={
                application.submitted_at && (
                    <span className="flex items-center gap-1.5 text-sm text-text-muted">
                        <Lock className="size-3.5" aria-hidden />
                        {t('admissionRecords.lockedAtSubmit')}
                    </span>
                )
            }
        >
            <ol className="flex flex-col px-5 pb-2">
                {choices.map((choice) => (
                    <li
                        key={choice.id}
                        className="flex items-center gap-3 border-t border-sand-100 py-3 first:border-t-0"
                    >
                        <span className="flex size-6 shrink-0 items-center justify-center rounded-md bg-cobalt-50 text-sm font-semibold text-cobalt-700">
                            {choice.rank}
                        </span>
                        <span className="flex min-w-0 flex-col gap-1">
                            <span className="font-semibold">{choice.programme.name}</span>
                            <span className="flex flex-wrap items-center gap-2 text-sm text-text-muted">
                                <CodePill>{choice.programme.code}</CodePill>
                                {choice.programme.department?.faculty?.name}
                            </span>
                        </span>
                    </li>
                ))}
                {choices.length === 0 && <li className="py-3 text-text-muted">—</li>}
            </ol>
        </Card>
    );
}

function Exam({ exam }: { exam: ExamResults | null }) {
    const { t } = useTranslation();
    const gce = exam?.kind === 'gce';

    return (
        <Card title={t('admissionRecords.exam')}>
            {!exam ? (
                <p className="px-5 pb-5 text-text-muted">{t('admissionRecords.noExam')}</p>
            ) : (
                <div className="grid gap-3 px-5 pb-5 sm:grid-cols-2">
                    <SittingCard title={gce ? 'GCE A Level' : 'Baccalauréat'} sitting={exam.advanced} />
                    <SittingCard title={gce ? 'GCE O Level' : 'Probatoire'} sitting={exam.ordinary} />
                </div>
            )}
        </Card>
    );
}

function SittingCard({ title, sitting }: { title: string; sitting: Sitting }) {
    const { t } = useTranslation();
    const subjects = sitting.subjects ?? [];

    return (
        <div className="flex flex-col gap-2 rounded-lg bg-sand-50 p-3">
            <p className="text-xs font-semibold tracking-wide text-text-muted uppercase">
                {title}
                {sitting.session && ` · ${sitting.session}`}
            </p>
            {subjects.length > 0 ? (
                <ul className="flex flex-wrap gap-1.5">
                    {subjects.map((s) => (
                        <li key={s.subject} className="rounded-md border border-border bg-bg px-2 py-0.5 text-sm">
                            {s.subject} <span className="font-semibold">{s.grade}</span>
                        </li>
                    ))}
                </ul>
            ) : (
                <p className="text-sm font-semibold">
                    {[
                        sitting.series && t('admissionRecords.series', { series: sitting.series }),
                        sitting.average && t('admissionRecords.average', { average: sitting.average }),
                    ]
                        .filter(Boolean)
                        .join(' · ') || '—'}
                </p>
            )}
            <p className="text-xs text-text-muted">
                {[
                    sitting.centre && t('admissionRecords.centre', { centre: sitting.centre }),
                    sitting.candidate && t('admissionRecords.candidate', { number: sitting.candidate }),
                ]
                    .filter(Boolean)
                    .join(' · ')}
            </p>
        </div>
    );
}

function Applicant({ application }: { application: Record }) {
    const { t } = useTranslation();
    const day = useDay();
    const dash = (value: string | null | false | undefined) => value || '—';

    return (
        <Card title={t('admissionRecords.applicantCard')}>
            <div className="px-5 pb-5">
                <Facts
                    items={[
                        {
                            label: t('admissionRecords.born'),
                            value: dash(
                                application.date_of_birth &&
                                    [day(application.date_of_birth), application.town_of_origin]
                                        .filter(Boolean)
                                        .join(' · '),
                            ),
                        },
                        {
                            label: t('admissionRecords.sexNationality'),
                            value: dash(
                                application.sex &&
                                    `${t(`apply.form.sexes.${application.sex}` as TranslationKey)} · ${application.nationality ?? ''}`,
                            ),
                        },
                        {
                            label: t('admissionRecords.id'),
                            value: dash(
                                application.id_type &&
                                    t('admissionRecords.idEnds', {
                                        type: t(`apply.form.idTypes.${application.id_type}` as TranslationKey),
                                        last4: application.id_last4 ?? '',
                                    }),
                            ),
                        },
                        {
                            label: t('admissionRecords.phone'),
                            value: dash(application.user.phone && formatPhone(application.user.phone)),
                        },
                        { label: t('admissionRecords.email'), value: application.user.email },
                        { label: t('admissionRecords.address'), value: dash(application.address) },
                        {
                            label: t('admissionRecords.emergency'),
                            value: dash(
                                application.emergency_name &&
                                    `${application.emergency_name} · ${formatPhone(application.emergency_phone)}`,
                            ),
                        },
                    ]}
                />
            </div>
        </Card>
    );
}

function DocumentBadge({ document }: { document: Document }) {
    const { t } = useTranslation();
    if (document.status === 'verified') {
        return <DotPill tone="leaf">{t('admissionRecords.states.verified')}</DotPill>;
    }
    if (document.status === 'rejected') {
        return <DotPill tone="amber">{t('admissionRecords.states.rejected')}</DotPill>;
    }

    return document.previous_stored_file ? (
        <DotPill tone="cobalt">{t('admissionRecords.states.replaced')}</DotPill>
    ) : (
        <DotPill tone="sand">{t('admissionRecords.states.uploaded')}</DotPill>
    );
}

const kind = (file: StoredFile) =>
    file.mime_type === 'application/pdf' ? 'PDF' : file.mime_type.includes('png') ? 'PNG' : 'JPG';
const size = (bytes: number) =>
    bytes >= 1024 * 1024 ? `${(bytes / 1024 / 1024).toFixed(1)} MB` : `${Math.max(1, Math.round(bytes / 1024))} KB`;

function Documents({
    application,
    documents,
    label,
    canReview,
    canManage,
    onRequest,
}: {
    application: Record;
    documents: Document[];
    label: (key: string) => string;
    canReview: boolean;
    canManage: boolean;
    onRequest: (document: Document) => void;
}) {
    const { t } = useTranslation();
    const day = useDay();
    const asked = application.intake.documents;
    const ordered = asked.flatMap((item) => documents.filter((d) => d.key === item.key));
    const first = ordered.find((d) => d.status === 'uploaded') ?? ordered[0];
    const [selectedKey, setSelectedKey] = useState(first?.key ?? null);
    const selected = documents.find((d) => d.key === selectedKey) ?? null;
    const verified = documents.filter((d) => d.status === 'verified').length;
    const [verifying, setVerifying] = useState(false);

    const verify = (document: Document) => {
        setVerifying(true);
        router.post(
            `/staff/students/applications/${application.id}/documents/${document.id}/verification`,
            {},
            { preserveScroll: true, onFinish: () => setVerifying(false) },
        );
    };

    return (
        <div className="grid gap-5 lg:grid-cols-[minmax(0,5fr)_minmax(0,7fr)]">
            <Card
                title={t('admissionRecords.docCount', { count: asked.length })}
                aside={
                    <span className="text-sm text-text-muted">
                        {t('admissionRecords.docSummary', {
                            verified,
                            toCheck: documents.filter((d) => d.status === 'uploaded').length,
                        })}
                    </span>
                }
                className="self-start overflow-hidden"
            >
                <ul>
                    {asked.map((item) => {
                        const document = documents.find((d) => d.key === item.key);
                        const active = document && document.key === selectedKey;

                        return (
                            <li key={item.key} className="border-t border-sand-100">
                                <button
                                    type="button"
                                    disabled={!document}
                                    onClick={() => document && setSelectedKey(document.key)}
                                    aria-current={active || undefined}
                                    className={cn(
                                        'flex w-full items-center gap-3 px-5 py-3 text-left',
                                        active
                                            ? 'bg-cobalt-50 shadow-[inset_3px_0_0_var(--color-cobalt-600)]'
                                            : 'hover:bg-sand-50',
                                        !document && 'cursor-default',
                                    )}
                                >
                                    <span className="flex size-9 shrink-0 items-center justify-center rounded-md bg-sand-100 text-xs font-semibold text-text-muted">
                                        {document ? (
                                            kind(document.stored_file)
                                        ) : (
                                            <FileText className="size-4" aria-hidden />
                                        )}
                                    </span>
                                    <span className="flex min-w-0 grow flex-col">
                                        <span className="truncate font-semibold">{label(item.key)}</span>
                                        <span className="truncate text-sm text-text-muted">
                                            {document
                                                ? [
                                                      document.stored_file.original_name,
                                                      size(document.stored_file.size),
                                                      document.status === 'verified' &&
                                                      document.reviewed_by &&
                                                      document.reviewed_at
                                                          ? t('admissionRecords.verifiedBy', {
                                                                name: document.reviewed_by.name,
                                                                date: day(document.reviewed_at, false),
                                                            })
                                                          : t('admissionRecords.sentOn', {
                                                                date: day(document.created_at, false),
                                                            }),
                                                  ].join(' · ')
                                                : item.required
                                                  ? t('admissionRecords.notUploaded')
                                                  : t('admissionRecords.optional')}
                                        </span>
                                    </span>
                                    {document && <DocumentBadge document={document} />}
                                </button>
                            </li>
                        );
                    })}
                </ul>
                <p className="flex items-center gap-2 border-t border-sand-100 px-5 py-3 text-sm text-text-muted">
                    <Lock className="size-3.5" aria-hidden />
                    {t('admissionRecords.originals')}
                </p>
            </Card>

            {selected ? (
                <Card className="flex flex-col overflow-hidden">
                    <div className="flex items-start justify-between gap-3 px-5 pt-4 pb-3">
                        <div className="min-w-0">
                            <h2 className="text-md font-semibold">{label(selected.key)}</h2>
                            <p className="truncate text-sm text-text-muted">
                                {selected.stored_file.original_name} · {size(selected.stored_file.size)} ·{' '}
                                {t('admissionRecords.sentOn', { date: day(selected.created_at) })}
                            </p>
                        </div>
                        <a
                            href={selected.url}
                            target="_blank"
                            rel="noreferrer"
                            className="flex size-8 shrink-0 items-center justify-center rounded-md border border-border text-text-muted hover:bg-sand-50"
                            aria-label={t('admissionRecords.openFile')}
                            title={t('admissionRecords.openFile')}
                        >
                            <ExternalLink className="size-4" />
                        </a>
                    </div>

                    {selected.previous_stored_file && selected.previous_url ? (
                        <div className="grid grid-cols-2 gap-3 bg-sand-50 p-4">
                            <Preview
                                url={selected.previous_url}
                                file={selected.previous_stored_file}
                                caption={t('admissionRecords.previous')}
                                tag={t('admissionRecords.replaced')}
                            />
                            <Preview
                                url={selected.url}
                                file={selected.stored_file}
                                caption={t('admissionRecords.current')}
                                tag={t('admissionRecords.newCopy')}
                                highlight
                            />
                        </div>
                    ) : (
                        <div className="bg-sand-50 p-4">
                            <Preview url={selected.url} file={selected.stored_file} tall />
                        </div>
                    )}

                    {selected.status === 'rejected' && selected.due_on && (
                        <div className="flex flex-col gap-1 border-t border-sand-100 px-5 py-4">
                            <p className="text-sm font-semibold text-amber-700">
                                {t('admissionRecords.requested', { date: day(selected.due_on) })}
                            </p>
                            {selected.note && <p className="text-base">“{selected.note}”</p>}
                            {selected.reviewed_by && selected.reviewed_at && (
                                <p className="text-sm text-text-muted">
                                    {t('admissionRecords.requestedBy', {
                                        name: selected.reviewed_by.name,
                                        date: day(selected.reviewed_at),
                                    })}
                                </p>
                            )}
                        </div>
                    )}

                    <div className="mt-auto flex flex-wrap items-center justify-end gap-2.5 border-t border-sand-100 px-5 py-3">
                        <span className="mr-auto text-sm text-text-muted">
                            {!canManage
                                ? t('admissionRecords.readOnlyNote')
                                : !canReview
                                  ? t('admissionRecords.notReviewable')
                                  : selected.status === 'uploaded'
                                    ? t('admissionRecords.cantReview')
                                    : null}
                        </span>
                        {canReview && selected.status !== 'verified' && (
                            <>
                                <Button
                                    onClick={() => verify(selected)}
                                    loading={verifying}
                                    icon={<Check className="size-4" />}
                                >
                                    {t('admissionRecords.verify')}
                                </Button>
                                <Button variant="primary" onClick={() => onRequest(selected)}>
                                    {selected.status === 'rejected' || selected.previous_stored_file
                                        ? t('admissionRecords.requestAgain')
                                        : t('admissionRecords.requestCopy')}
                                </Button>
                            </>
                        )}
                    </div>
                </Card>
            ) : (
                <Card>
                    <EmptyState icon={<FileText className="size-6" />} title={t('admissionRecords.notUploaded')} />
                </Card>
            )}
        </div>
    );
}

function Preview({
    url,
    file,
    caption,
    tag,
    highlight = false,
    tall = false,
}: {
    url: string;
    file: StoredFile;
    caption?: string;
    tag?: string;
    highlight?: boolean;
    tall?: boolean;
}) {
    const image = file.mime_type.startsWith('image/');

    return (
        <figure className="flex min-w-0 flex-col gap-2">
            {caption && (
                <figcaption className="flex items-center justify-between gap-2 text-xs">
                    <span className="truncate font-semibold">{caption}</span>
                    {tag && (
                        <span
                            className={cn(
                                'rounded-full px-2 py-0.5 font-semibold',
                                highlight ? 'bg-cobalt-50 text-cobalt-700' : 'bg-sand-100 text-text-muted',
                            )}
                        >
                            {tag}
                        </span>
                    )}
                </figcaption>
            )}
            <div
                className={cn(
                    'overflow-hidden rounded-md border bg-bg',
                    highlight ? 'border-cobalt-300 ring-2 ring-cobalt-100' : 'border-border',
                    tall ? 'h-[420px]' : 'h-[260px]',
                )}
            >
                {image ? (
                    <img src={url} alt={file.original_name} className="size-full object-contain" />
                ) : (
                    <iframe src={url} title={file.original_name} className="size-full" />
                )}
            </div>
        </figure>
    );
}

function RequestDrawer({
    application,
    document,
    label,
    today,
    onClose,
}: {
    application: Record;
    document: Document;
    label: string;
    today: string;
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const day = useDay();
    const errors = usePage().props.errors as { [field: string]: string };
    const closes = application.intake.closes_on?.slice(0, 10) ?? null;
    const standard = (() => {
        const date = new Date(`${today.slice(0, 10)}T00:00:00Z`);
        date.setUTCDate(date.getUTCDate() + 7);
        const week = date.toISOString().slice(0, 10);

        return closes && week > closes ? closes : week;
    })();
    const [picked, setPicked] = useState<Reason[]>([]);
    const [note, setNote] = useState('');
    const [dueOn, setDueOn] = useState(standard);
    const [sending, setSending] = useState(false);

    const write = (next: Reason[]) =>
        [
            ...next.map((reason) => t(`admissionRecords.drawer.sentences.${reason}`)),
            next.length > 0 ? t('admissionRecords.drawer.closing', { document: label }) : '',
        ]
            .filter(Boolean)
            .join(' ');
    const toggle = (reason: Reason) => {
        const next = picked.includes(reason) ? picked.filter((r) => r !== reason) : [...picked, reason];
        setPicked(next);
        setNote(write(next));
    };
    const send = () => {
        setSending(true);
        router.post(
            `/staff/students/applications/${application.id}/documents/${document.id}/requests`,
            { note, due_on: dueOn },
            { preserveScroll: true, onSuccess: onClose, onFinish: () => setSending(false) },
        );
    };

    return (
        <Drawer
            open
            width={460}
            onClose={onClose}
            title={t('admissionRecords.drawer.title')}
            subtitle={[application.user.name, application.number].filter(Boolean).join(' · ')}
            footerNote={t('admissionRecords.drawer.statusMoves')}
            footer={
                <>
                    <Button onClick={onClose}>{t('common.cancel')}</Button>
                    <Button variant="primary" loading={sending} disabled={!note.trim() || !dueOn} onClick={send}>
                        {t('admissionRecords.drawer.send')}
                    </Button>
                </>
            }
        >
            <div className="flex flex-col gap-1">
                <p className="text-sm font-semibold">{t('admissionRecords.drawer.document')}</p>
                <p className="rounded-md border border-border bg-bg px-3 py-2 text-base">
                    {label} · {document.stored_file.original_name}
                </p>
            </div>
            <fieldset className="flex flex-col gap-2">
                <legend className="mb-2 text-sm font-semibold">{t('admissionRecords.drawer.wrong')}</legend>
                <div className="flex flex-wrap gap-2">
                    {reasons.map((reason) => (
                        <button
                            key={reason}
                            type="button"
                            aria-pressed={picked.includes(reason)}
                            onClick={() => toggle(reason)}
                            className={cn(
                                'flex items-center gap-1 rounded-md border px-2.5 py-1 text-sm',
                                picked.includes(reason)
                                    ? 'border-cobalt-300 bg-cobalt-50 font-semibold text-cobalt-700'
                                    : 'border-border bg-bg hover:bg-sand-50',
                            )}
                        >
                            {picked.includes(reason) && <Check className="size-3.5" aria-hidden />}
                            {t(`admissionRecords.drawer.reasons.${reason}`)}
                        </button>
                    ))}
                </div>
            </fieldset>
            <Field
                label={t('admissionRecords.drawer.note')}
                hint={t('admissionRecords.drawer.noteHint')}
                aside={<span className="tabular-nums">{note.length} / 300</span>}
                error={errors.note}
            >
                {(field) => (
                    <TextArea
                        id={field.id}
                        aria-describedby={field.describedBy}
                        invalid={field.invalid}
                        rows={4}
                        maxLength={300}
                        value={note}
                        onChange={(event) => setNote(event.target.value)}
                    />
                )}
            </Field>
            <Field
                label={t('admissionRecords.drawer.respondBy')}
                hint={closes ? t('admissionRecords.drawer.respondHint', { date: day(closes) }) : undefined}
                error={errors.due_on}
            >
                {(field) => (
                    <TextInput
                        id={field.id}
                        aria-describedby={field.describedBy}
                        invalid={field.invalid}
                        type="date"
                        min={today.slice(0, 10)}
                        max={closes ?? undefined}
                        value={dueOn}
                        onChange={(event) => setDueOn(event.target.value)}
                        className="w-48"
                    />
                )}
            </Field>
            <section className="flex flex-col gap-2 rounded-lg bg-sand-50 p-3">
                <p className="text-xs font-semibold tracking-wide text-text-muted uppercase">
                    {t('admissionRecords.drawer.preview')}
                </p>
                <div className="flex gap-3 rounded-md border border-amber-200 bg-amber-50 p-3">
                    <CircleAlert className="mt-0.5 size-4 shrink-0 text-amber-600" aria-hidden />
                    <div className="flex flex-col gap-1">
                        <p className="text-sm font-semibold text-amber-800">
                            {t('admissionRecords.drawer.previewTitle', { date: dueOn ? day(dueOn, false) : '—' })}
                        </p>
                        <p className="text-sm text-amber-900/80">{note || '—'}</p>
                    </div>
                </div>
            </section>
        </Drawer>
    );
}

function Payments({ payment }: { payment: Payment | null }) {
    const { t } = useTranslation();
    const amount = useAmount();
    const when = useWhen();

    if (!payment) {
        return (
            <Card>
                <EmptyState icon={<FileText className="size-6" />} title={t('admissionRecords.noFee')}>
                    {t('admissionRecords.noFeeLead')}
                </EmptyState>
            </Card>
        );
    }

    return (
        <div className="grid gap-5 lg:grid-cols-[minmax(0,1fr)_340px]">
            <Card
                title={t('admissionRecords.feeCard')}
                aside={
                    <DotPill
                        tone={payment.status === 'succeeded' ? 'leaf' : payment.status === 'pending' ? 'amber' : 'red'}
                    >
                        {t(`admissionRecords.payment.${payment.status}` as TranslationKey)}
                    </DotPill>
                }
            >
                <div className="flex flex-col gap-4 px-5 pb-5">
                    <p className="font-display text-2xl font-semibold tabular-nums">
                        {amount(payment.amount)} <span className="text-sm font-normal text-text-muted">XAF</span>
                    </p>
                    <Facts
                        items={[
                            { label: t('admissionRecords.receipt'), value: <CodePill>{payment.number}</CodePill> },
                            {
                                label: t('admissionRecords.providerRef'),
                                value: payment.reference ? <CodePill>{payment.reference}</CodePill> : '—',
                            },
                            {
                                label: t('admissionRecords.paidWith'),
                                value: [t(`student.fees.channels.${payment.channel}` as TranslationKey), payment.phone]
                                    .filter(Boolean)
                                    .join(' · '),
                            },
                            {
                                label: t('admissionRecords.paidAt'),
                                value: payment.paid_at ? when(payment.paid_at) : '—',
                            },
                        ]}
                    />
                </div>
            </Card>
            <p className="flex items-start gap-2 text-sm text-text-muted">
                <Lock className="mt-0.5 size-3.5 shrink-0" aria-hidden />
                {t('admissionRecords.refundsNote')}
            </p>
        </div>
    );
}

function useWhen() {
    const { locale } = useTranslation();

    return (at: string) =>
        new Date(at).toLocaleString(locale === 'fr' ? 'fr-FR' : 'en-GB', {
            day: 'numeric',
            month: 'short',
            year: 'numeric',
            hour: '2-digit',
            minute: '2-digit',
        });
}

const eventKeys = [
    'started',
    'personal_saved',
    'choices_set',
    'exam_saved',
    'document_uploaded',
    'document_removed',
    'document_replaced',
    'fee_requested',
    'submitted',
    'contact_updated',
    'withdrawn',
    'document_verified',
    'document_requested',
];

function History({ history, label: documentLabel }: { history: Event[]; label: (key: string) => string }) {
    const { t } = useTranslation();
    const when = useWhen();
    const label = (action: string) => {
        const key = action.replace(/^application\./, '');

        return t(`admissionRecords.events.${eventKeys.includes(key) ? key : 'other'}` as TranslationKey);
    };

    if (history.length === 0) {
        return (
            <Card>
                <EmptyState title={t('admissionRecords.noHistory')} />
            </Card>
        );
    }

    return (
        <Card
            aside={
                <span className="ml-auto text-sm text-text-muted">
                    {t('admissionRecords.historyNote', { count: history.length })}
                </span>
            }
            className="overflow-hidden"
        >
            <table className="w-full text-left text-base">
                <thead>
                    <tr className="border-y border-border bg-sand-50 text-xs font-semibold tracking-wide text-text-muted uppercase">
                        <th className="w-48 px-5 py-2">{t('admissionRecords.when')}</th>
                        <th className="px-5 py-2">{t('admissionRecords.event')}</th>
                        <th className="w-64 px-5 py-2">{t('admissionRecords.by')}</th>
                    </tr>
                </thead>
                <tbody>
                    {history.map((event) => (
                        <tr key={event.id} className="border-t border-sand-100">
                            <td className="px-5 py-3 text-sm whitespace-nowrap text-text-muted">{when(event.at)}</td>
                            <td className="px-5 py-3">
                                <span className="block font-semibold">{label(event.action)}</span>
                                {event.document && (
                                    <span className="block text-sm text-text-muted">
                                        {documentLabel(event.document)}
                                    </span>
                                )}
                            </td>
                            <td className="px-5 py-3">
                                <span className="flex items-center gap-2">
                                    <Avatar name={event.actor || 'System'} size={22} />
                                    <span className="truncate text-sm">
                                        {event.self
                                            ? `${event.actor} · ${t('admissionRecords.applicantPortal')}`
                                            : event.actor || t('admissionRecords.system')}
                                    </span>
                                </span>
                            </td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </Card>
    );
}

Application.layout = StudentsLayout;
