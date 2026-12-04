import { Head, Link, router, usePage } from '@inertiajs/react';
import { Check, ClipboardCheck, FileText, Inbox } from 'lucide-react';
import { useState } from 'react';

import { StatusPill } from '@/components/ApplicationStatus';
import { Avatar } from '@/components/Avatar';
import { Button } from '@/components/Button';
import { CodePill } from '@/components/Catalogue';
import { Drawer, Modal, Presence } from '@/components/Drawer';
import { EmptyState } from '@/components/EmptyState';
import { Field, TextArea, TextInput } from '@/components/Field';
import { type Intake, intakeTitle } from '@/components/Intakes';
import { PageHeader } from '@/components/PageHeader';
import { RecordsTable } from '@/components/RecordsTable';
import { Select } from '@/components/Select';
import { StudentsLayout } from '@/layouts/StaffLayout';
import { type TranslationKey, useTranslation } from '@/lib/i18n';
import { cn } from '@/lib/cn';

type Decision = 'shortlisted' | 'waitlisted' | 'not_admitted';

interface Choice {
    rank: number;
    programme_id: number;
    name: string;
    code: string;
}

interface Row {
    id: number;
    number: string | null;
    status: string;
    applicant: string;
    exam: { kind: 'gce' | 'bac'; series: string; subjects: number } | null;
    documents: number;
    verified: number;
    unclear: number;
    choices: Choice[] | null;
    decision: Decision | null;
    decided_for: number | null;
    note: string | null;
    decided_by: string;
    decided_at: string | null;
}

interface Programme {
    programme_id: number;
    name: string;
    code: string;
    places: number;
    shortlisted: number;
}

interface Readiness {
    faculty_id: number;
    name: string;
    code: string;
    to_review: number;
    shortlisted: number;
    waitlisted: number;
    not_admitted: number;
    list_id: number | null;
    list_status: 'pending' | 'returned' | 'approved' | null;
}

interface Page {
    data: Row[];
    current_page: number;
    per_page: number;
    total: number;
    from: number | null;
    to: number | null;
}

interface Filter {
    intake: number;
    tab: string;
    programme: number;
}

interface Props {
    intakes: Intake[];
    intake: Intake | null;
    applications?: Page;
    counts?: Record<string, number>;
    programmes?: Programme[];
    faculties?: Readiness[];
    canManage: boolean;
    filter: Filter;
}

const tabs = ['to_review', 'shortlisted', 'waitlisted', 'not_admitted', 'all'] as const;
const decisions: Decision[] = ['shortlisted', 'waitlisted', 'not_admitted'];

export default function Reviews({
    intakes,
    intake,
    applications,
    counts = {},
    programmes = [],
    faculties = [],
    canManage,
    filter,
}: Props) {
    const { t, locale } = useTranslation();
    const flash = usePage().flash as { status?: string };
    const [deciding, setDeciding] = useState<{ ids: number[]; decision: Decision; clear?: () => void } | null>(null);
    const [open, setOpen] = useState<number | null>(null);
    const [sendingList, setSendingList] = useState(false);
    const rows = applications?.data ?? [];
    const visit = (params: Partial<Filter> & { page?: number }) =>
        router.get(
            '/staff/students/reviews',
            { ...filter, page: undefined, ...params },
            { preserveState: true, preserveScroll: true },
        );
    const programme = programmes.find((p) => p.programme_id === filter.programme);
    const shown = rows.find((r) => r.id === open) ?? null;
    const crumbs = [
        { label: t('staff.studentsPanel.title') },
        ...(intake ? [{ label: intakeTitle(intake, locale) }] : []),
        { label: t('reviews.crumb') },
    ];
    const places = programmes.reduce((sum, p) => sum + p.places, 0);
    const shortlisted = programmes.reduce((sum, p) => sum + p.shortlisted, 0);

    return (
        <>
            <Head title={t('reviews.title')} />
            <div className="mx-auto flex w-full max-w-page flex-col gap-5">
                <PageHeader
                    crumbs={crumbs}
                    moduleIcon={<Inbox className="size-3.5" />}
                    title={t('reviews.title')}
                    lead={
                        intake
                            ? t('reviews.glance', {
                                  applications: counts.all ?? 0,
                                  places,
                                  shortlisted,
                                  waiting: counts.to_review ?? 0,
                              })
                            : undefined
                    }
                    actions={
                        intake ? (
                            <>
                                {intakes.length > 1 && (
                                    <div className="w-72">
                                        <Select
                                            value={intake.id}
                                            onChange={(id) => visit({ intake: id, programme: 0, tab: 'to_review' })}
                                            options={intakes.map((i) => ({
                                                value: i.id,
                                                label: intakeTitle(i, locale),
                                            }))}
                                        />
                                    </div>
                                )}
                                {canManage && faculties.length > 0 && (
                                    <Button variant="primary" onClick={() => setSendingList(true)}>
                                        {t('reviews.sendList.send')}
                                    </Button>
                                )}
                            </>
                        ) : undefined
                    }
                />

                {flash.status && (flash.status.startsWith('decided.') || flash.status === 'reconsidered') && (
                    <p
                        role="status"
                        className="flex items-center gap-2 rounded-md bg-leaf-50 px-4 py-3 text-base text-leaf-700"
                    >
                        <Check className="size-4" aria-hidden />
                        {t(`reviews.flash.${flash.status.replace('decided.', '')}` as TranslationKey)}
                    </p>
                )}

                {!intake ? (
                    <EmptyState icon={<FileText className="size-6" />} title={t('admissionRecords.noIntake')}>
                        {t('admissionRecords.noIntakeLead')}
                    </EmptyState>
                ) : (
                    <RecordsTable
                        key={`${filter.tab}-${filter.programme}-${applications?.current_page}`}
                        rows={rows}
                        rowKey={(row) => row.id}
                        onRowClick={(row) => setOpen(row.id)}
                        tabs={{
                            active: filter.tab,
                            onChange: (tab) => visit({ tab }),
                            segments: tabs.map((key) => ({
                                key,
                                label: t(`reviews.tabs.${key}` as TranslationKey),
                                count: counts[key] ?? 0,
                                tone: key === 'to_review' ? ('primary' as const) : ('neutral' as const),
                            })),
                        }}
                        addFilter={
                            <div className="w-64">
                                <Select
                                    value={filter.programme}
                                    onChange={(id) => visit({ programme: id })}
                                    options={[
                                        { value: 0, label: t('reviews.everyProgramme') },
                                        ...programmes.map((p) => ({
                                            value: p.programme_id,
                                            label: `${p.code} · ${p.name}`,
                                        })),
                                    ]}
                                />
                            </div>
                        }
                        summary={t('reviews.match', { count: applications?.total ?? 0 })}
                        footerNote={
                            programme
                                ? t('reviews.places', {
                                      programme: programme.name,
                                      places: programme.places,
                                      shortlisted: programme.shortlisted,
                                  })
                                : undefined
                        }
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
                        empty={
                            <EmptyState
                                icon={<ClipboardCheck className="size-6" />}
                                title={filter.tab === 'to_review' ? t('reviews.caughtUp') : t('reviews.none')}
                            >
                                {filter.tab === 'to_review' ? t('reviews.caughtUpLead') : undefined}
                            </EmptyState>
                        }
                        bulkActions={
                            canManage
                                ? (selected, clear) =>
                                      decisions.map((decision) => (
                                          <button
                                              key={decision}
                                              type="button"
                                              onClick={() =>
                                                  setDeciding({ ids: selected.map(Number), decision, clear })
                                              }
                                              className="rounded-md px-3 py-1.5 text-sm font-semibold text-white hover:bg-white/10"
                                          >
                                              {t(`reviews.do.${decision}` as TranslationKey)}
                                          </button>
                                      ))
                                : undefined
                        }
                        columns={[
                            {
                                key: 'applicant',
                                header: t('admissionRecords.applicant'),
                                cell: (row) => (
                                    <span className="flex items-center gap-3">
                                        <Avatar name={row.applicant} size={28} />
                                        <span className="flex min-w-0 flex-col">
                                            <span className="truncate font-semibold">{row.applicant}</span>
                                            <span className="font-mono text-xs text-text-muted">
                                                {row.number ?? '—'}
                                            </span>
                                        </span>
                                    </span>
                                ),
                            },
                            {
                                key: 'exam',
                                header: t('reviews.exam'),
                                width: '150px',
                                cell: (row) => <span>{examLabel(row, t)}</span>,
                            },
                            {
                                key: 'documents',
                                header: t('admissionRecords.documents'),
                                width: '170px',
                                cell: (row) => <Documents row={row} />,
                            },
                            {
                                key: 'programme',
                                header: t('reviews.programme'),
                                cell: (row) => {
                                    const decided = row.choices?.find((c) => c.programme_id === row.decided_for);
                                    const first = decided ?? row.choices?.find((c) => c.rank === 1);

                                    return first ? (
                                        <CodePill>{first.code}</CodePill>
                                    ) : (
                                        <span className="text-text-subtle">—</span>
                                    );
                                },
                            },
                            {
                                key: 'stage',
                                header: t('reviews.stage'),
                                width: '170px',
                                cell: (row) => (
                                    <span className="flex">
                                        {row.decision ? (
                                            <DecisionPill decision={row.decision} />
                                        ) : (
                                            <StatusPill status={row.status} />
                                        )}
                                    </span>
                                ),
                            },
                        ]}
                    />
                )}
            </div>

            <Presence when={shown}>
                {(row) => (
                    <ApplicantDrawer
                        row={row}
                        canManage={canManage}
                        onClose={() => setOpen(null)}
                        onDecide={(decision) => setDeciding({ ids: [row.id], decision })}
                    />
                )}
            </Presence>
            <Presence when={sendingList && intake ? intake : null}>
                {(i) => <SendListModal intake={i} faculties={faculties} onClose={() => setSendingList(false)} />}
            </Presence>
            <Presence when={deciding}>
                {(d) => (
                    <DecisionModal
                        intake={filter.intake}
                        ids={d.ids}
                        initial={d.decision}
                        rows={rows.filter((r) => d.ids.includes(r.id))}
                        programme={programme}
                        programmes={programmes}
                        onClose={() => setDeciding(null)}
                        onDone={() => {
                            d.clear?.();
                            setDeciding(null);
                            setOpen(null);
                        }}
                    />
                )}
            </Presence>
        </>
    );
}

function examLabel(row: Row, t: ReturnType<typeof useTranslation>['t']) {
    if (!row.exam) {
        return '—';
    }

    return row.exam.kind === 'bac'
        ? t('reviews.bac', { series: row.exam.series || '—' })
        : t('reviews.gce', { count: row.exam.subjects });
}

function Documents({ row }: { row: Row }) {
    const { t } = useTranslation();

    return (
        <span className="flex flex-col">
            <span className="flex items-center gap-1.5 tabular-nums">
                {row.verified === row.documents && row.documents > 0 && (
                    <Check className="size-3.5 text-leaf-600" aria-hidden />
                )}
                {t('reviews.verified', { verified: row.verified, total: row.documents })}
            </span>
            {row.unclear > 0 && (
                <span className="text-xs font-semibold text-amber-700">
                    {t('admissionRecords.unclear', { count: row.unclear })}
                </span>
            )}
        </span>
    );
}

function SendListModal({
    intake,
    faculties,
    onClose,
}: {
    intake: Intake;
    faculties: Readiness[];
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const errors = usePage().props.errors as Record<string, string>;
    const ready = (f: Readiness) =>
        intake.status === 'closed' &&
        f.to_review === 0 &&
        f.shortlisted + f.waitlisted + f.not_admitted > 0 &&
        (f.list_status === null || f.list_status === 'returned');
    const [faculty, setFaculty] = useState<number | null>(faculties.find(ready)?.faculty_id ?? null);
    const [comment, setComment] = useState('');
    const [sending, setSending] = useState(false);
    const submit = () => {
        setSending(true);
        router.post(
            '/staff/students/admission-lists',
            { intake: intake.id, faculty_id: faculty, comment: comment.trim() === '' ? null : comment },
            { onFinish: () => setSending(false) },
        );
    };
    const state = (f: Readiness) => {
        if (f.list_status === 'pending') return t('reviews.sendList.pending');
        if (f.list_status === 'approved') return t('reviews.sendList.approved');
        if (f.to_review > 0) return t('reviews.sendList.toReview', { count: f.to_review });
        const decided = f.shortlisted + f.waitlisted + f.not_admitted;
        if (decided === 0) return t('reviews.sendList.nothingYet');
        if (f.list_status === 'returned') return t('reviews.sendList.returned');

        return t('reviews.sendList.ready', { count: decided });
    };

    return (
        <Modal
            open
            width={520}
            onClose={onClose}
            title={t('reviews.sendList.title')}
            subtitle={t('reviews.sendList.lead')}
            actions={
                <>
                    <Button onClick={onClose}>{t('common.cancel')}</Button>
                    <Button variant="primary" disabled={sending || faculty === null} onClick={submit}>
                        {t('reviews.sendList.confirm')}
                    </Button>
                </>
            }
        >
            <div className="flex flex-col gap-4 text-text">
                {intake.status !== 'closed' && (
                    <p className="rounded-md bg-amber-50 px-4 py-3 text-sm text-amber-800">
                        {t('reviews.sendList.intakeOpen')}
                    </p>
                )}
                <fieldset className="flex flex-col gap-2">
                    <legend className="mb-2 text-xs font-semibold tracking-wide text-text-subtle uppercase">
                        {t('reviews.sendList.faculty')}
                    </legend>
                    {faculties.map((f) => (
                        <label
                            key={f.faculty_id}
                            className={cn(
                                'flex cursor-pointer items-center gap-3 rounded-md border px-4 py-3',
                                faculty === f.faculty_id
                                    ? 'border-cobalt-600 bg-cobalt-50 shadow-[0_0_0_3px_#3451D11A]'
                                    : 'border-border bg-bg',
                                !ready(f) && 'cursor-not-allowed',
                            )}
                        >
                            <input
                                type="radio"
                                name="faculty"
                                className="size-4 accent-primary"
                                checked={faculty === f.faculty_id}
                                disabled={!ready(f)}
                                onChange={() => setFaculty(f.faculty_id)}
                            />
                            <span className={cn('flex flex-1 flex-col', !ready(f) && 'opacity-60')}>
                                <span className="font-semibold">{f.name}</span>
                                <span className="text-sm text-text-muted">{state(f)}</span>
                            </span>
                            {f.list_id && (
                                <Link
                                    href={`/staff/students/admission-lists/${f.list_id}`}
                                    className="text-sm font-semibold text-primary"
                                >
                                    {t('reviews.sendList.open')}
                                </Link>
                            )}
                        </label>
                    ))}
                </fieldset>
                <Field
                    label={t('reviews.sendList.comment')}
                    aside={t('reviews.modal.optional')}
                    error={errors.faculty_id ?? errors.comment ?? errors.intake}
                >
                    {(field) => (
                        <TextArea
                            id={field.id}
                            aria-describedby={field.describedBy}
                            value={comment}
                            maxLength={2000}
                            invalid={field.invalid}
                            placeholder={t('reviews.sendList.commentPlaceholder')}
                            onChange={(event) => setComment(event.target.value)}
                        />
                    )}
                </Field>
            </div>
        </Modal>
    );
}

export function DecisionPill({ decision }: { decision: Decision }) {
    const { t } = useTranslation();
    const tone =
        decision === 'shortlisted'
            ? 'bg-leaf-50 text-leaf-700'
            : decision === 'waitlisted'
              ? 'bg-amber-50 text-amber-700'
              : 'bg-red-50 text-red-700';

    return (
        <span className={cn('flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-sm font-semibold', tone)}>
            <span className="size-1.5 rounded-full bg-current" aria-hidden />
            {t(`reviews.decisions.${decision}` as TranslationKey)}
        </span>
    );
}

function ApplicantDrawer({
    row,
    canManage,
    onClose,
    onDecide,
}: {
    row: Row;
    canManage: boolean;
    onClose: () => void;
    onDecide: (decision: Decision) => void;
}) {
    const { t } = useTranslation();
    const [sending, setSending] = useState(false);
    const vetted = row.status === 'in_vetting';
    const reconsider = () => {
        setSending(true);
        router.delete(`/staff/students/applications/${row.id}/decision`, {
            preserveScroll: true,
            onSuccess: onClose,
            onFinish: () => setSending(false),
        });
    };

    return (
        <Drawer
            open
            width={480}
            onClose={onClose}
            title={row.applicant}
            subtitle={[row.number, examLabel(row, t)].filter(Boolean).join(' · ')}
            footer={
                canManage ? (
                    row.decision ? (
                        <Button disabled={sending} onClick={reconsider}>
                            {t('reviews.reconsider')}
                        </Button>
                    ) : (
                        <>
                            <Button
                                variant="ghost"
                                className="mr-auto text-red-700"
                                onClick={() => onDecide('not_admitted')}
                            >
                                {t('reviews.do.not_admitted')}
                            </Button>
                            <Button disabled={!vetted} onClick={() => onDecide('waitlisted')}>
                                {t('reviews.do.waitlisted')}
                            </Button>
                            <Button variant="primary" disabled={!vetted} onClick={() => onDecide('shortlisted')}>
                                {t('reviews.do.shortlisted')}
                            </Button>
                        </>
                    )
                ) : undefined
            }
        >
            <div className="flex items-center gap-2">
                {row.decision ? <DecisionPill decision={row.decision} /> : <StatusPill status={row.status} />}
            </div>
            {row.decision && (
                <p className="rounded-md bg-sand-50 px-4 py-3 text-sm text-text-muted">
                    {t('reviews.decidedBy', { name: row.decided_by || '—' })}
                    {row.note && <span className="mt-1 block text-text">“{row.note}”</span>}
                </p>
            )}
            <section className="flex flex-col gap-2">
                <h3 className="text-xs font-semibold tracking-wide text-text-subtle uppercase">
                    {t('reviews.choices')}
                </h3>
                <ol className="flex flex-col divide-y divide-border rounded-md border border-border">
                    {(row.choices ?? []).map((choice) => (
                        <li key={choice.programme_id} className="flex items-center gap-3 px-4 py-2.5 text-base">
                            <span className="w-5 text-sm text-text-subtle tabular-nums">{choice.rank}</span>
                            <span className="grow">{choice.name}</span>
                            <CodePill>{choice.code}</CodePill>
                        </li>
                    ))}
                </ol>
            </section>
            <section className="flex flex-col gap-2">
                <h3 className="text-xs font-semibold tracking-wide text-text-subtle uppercase">
                    {t('admissionRecords.documents')}
                </h3>
                <Documents row={row} />
            </section>
            <Link
                href={`/staff/students/applications/${row.id}`}
                className="text-sm font-semibold text-cobalt-700 hover:underline"
            >
                {t('reviews.openRecord')}
            </Link>
            {canManage && !vetted && !row.decision && (
                <p className="mt-auto rounded-md bg-red-50 px-4 py-3 text-sm text-red-700">
                    {t('reviews.resolveFirst')}
                </p>
            )}
        </Drawer>
    );
}

function DecisionModal({
    intake,
    ids,
    initial,
    rows,
    programme,
    programmes,
    onClose,
    onDone,
}: {
    intake: number;
    ids: number[];
    initial: Decision;
    rows: Row[];
    programme?: Programme;
    programmes: Programme[];
    onClose: () => void;
    onDone: () => void;
}) {
    const { t } = useTranslation();
    const errors = usePage().props.errors as Record<string, string>;
    const [decision, setDecision] = useState<Decision>(initial);
    const [note, setNote] = useState('');
    const [sending, setSending] = useState(false);
    const names = rows.map((r) => r.applicant);
    const unverified = rows.filter((r) => r.status !== 'in_vetting').length;
    const allowed = (option: Decision) => option === 'not_admitted' || unverified === 0;
    const target = (row: Row) => programme?.programme_id ?? row.choices?.find((c) => c.rank === 1)?.programme_id;
    const impact = programmes
        .map((p) => ({ ...p, adding: rows.filter((r) => target(r) === p.programme_id).length }))
        .filter((p) => p.adding > 0);
    const submit = () => {
        setSending(true);
        router.post(
            '/staff/students/reviews/decisions',
            { intake, applications: ids, decision, note, programme_id: programme?.programme_id ?? null },
            { preserveScroll: true, onSuccess: onDone, onFinish: () => setSending(false) },
        );
    };

    return (
        <Modal
            open
            width={560}
            onClose={onClose}
            title={ids.length === 1 ? t('reviews.modal.titleOne') : t('reviews.modal.title', { count: ids.length })}
            subtitle={
                <>
                    {names.length > 0 && names.length <= 3 ? `${names.join(', ')}. ` : ''}
                    {t('reviews.modal.quiet')}
                </>
            }
            actionsNote={t('reviews.modal.logged')}
            actions={
                <>
                    <Button onClick={onClose}>{t('common.cancel')}</Button>
                    <Button variant="primary" disabled={sending || !allowed(decision)} onClick={submit}>
                        {t(`reviews.modal.confirm.${decision}` as TranslationKey, { count: ids.length })}
                    </Button>
                </>
            }
        >
            <div className="flex flex-col gap-4 text-text">
                <fieldset className="flex flex-col gap-2">
                    <legend className="mb-2 text-xs font-semibold tracking-wide text-text-subtle uppercase">
                        {t('reviews.modal.decision')}
                    </legend>
                    {decisions.map((option) => (
                        <label
                            key={option}
                            className={cn(
                                'flex cursor-pointer items-start gap-3 rounded-md border px-4 py-3',
                                decision === option
                                    ? 'border-cobalt-600 bg-cobalt-50 shadow-[0_0_0_3px_#3451D11A]'
                                    : 'border-border bg-bg',
                                !allowed(option) && 'cursor-not-allowed opacity-50',
                            )}
                        >
                            <input
                                type="radio"
                                name="decision"
                                className="mt-0.5 size-4 accent-primary"
                                checked={decision === option}
                                disabled={!allowed(option)}
                                onChange={() => setDecision(option)}
                            />
                            <span className="flex flex-col">
                                <span className="font-semibold">
                                    {t(`reviews.modal.options.${option}` as TranslationKey)}
                                </span>
                                <span className="text-sm text-text-muted">
                                    {t(`reviews.modal.hints.${option}` as TranslationKey)}
                                </span>
                            </span>
                        </label>
                    ))}
                </fieldset>

                {unverified > 0 && (
                    <p className="rounded-md bg-amber-50 px-4 py-3 text-sm text-amber-800">
                        {t('reviews.modal.unverified', { count: unverified })}
                    </p>
                )}

                {decision === 'shortlisted' &&
                    allowed(decision) &&
                    impact.map((p) => {
                        const after = p.shortlisted + p.adding;
                        const over = after > p.places;

                        return (
                            <div
                                key={p.programme_id}
                                className="flex flex-col gap-2 rounded-md border border-border px-4 py-3"
                            >
                                <span className="flex items-baseline justify-between gap-3 text-sm">
                                    <span className="font-semibold">
                                        {t('reviews.modal.places', { programme: p.name })}
                                    </span>
                                    <span className="tabular-nums">
                                        {p.shortlisted} → <b className={over ? 'text-red-700' : undefined}>{after}</b> /{' '}
                                        {p.places}
                                    </span>
                                </span>
                                <span className="h-1.5 overflow-hidden rounded-full bg-sand-100">
                                    <span
                                        className={cn(
                                            'block h-full rounded-full',
                                            over ? 'bg-red-600' : 'bg-cobalt-600',
                                        )}
                                        style={{ width: `${Math.min(100, (after / Math.max(p.places, 1)) * 100)}%` }}
                                    />
                                </span>
                                <span
                                    className={cn('text-xs', over ? 'font-semibold text-red-700' : 'text-text-muted')}
                                >
                                    {over
                                        ? t('reviews.modal.over', { count: after - p.places })
                                        : t('reviews.modal.left', { count: p.places - after })}
                                </span>
                            </div>
                        );
                    })}

                <Field
                    label={decision === 'not_admitted' ? t('reviews.modal.reason') : t('reviews.modal.note')}
                    aside={decision === 'not_admitted' ? undefined : t('reviews.modal.optional')}
                    error={
                        errors.note ?? errors.applications ?? errors.programme_id ?? errors.decision ?? errors.intake
                    }
                >
                    {(field) => (
                        <TextInput
                            id={field.id}
                            aria-describedby={field.describedBy}
                            value={note}
                            maxLength={300}
                            invalid={field.invalid}
                            placeholder={
                                decision === 'not_admitted'
                                    ? t('reviews.modal.reasonPlaceholder')
                                    : t('reviews.modal.notePlaceholder')
                            }
                            onChange={(event) => setNote(event.target.value)}
                        />
                    )}
                </Field>
            </div>
        </Modal>
    );
}

Reviews.layout = StudentsLayout;
