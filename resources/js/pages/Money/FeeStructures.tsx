import { Head, Link, router, useForm } from '@inertiajs/react';
import { ArrowRight, CircleAlert, Copy, Download, FileText, Plus, ReceiptText, Upload } from 'lucide-react';
import { useState } from 'react';

import { Button } from '@/components/Button';
import { CodePill } from '@/components/Catalogue';
import { Drawer, Modal, Presence } from '@/components/Drawer';
import { Field, TextInput } from '@/components/Field';
import {
    type AcademicYear,
    FeeStatusBadge,
    type FeeStructureSummary,
    type Totals,
    useAmount,
    useDay,
} from '@/components/Fees';
import { PageHeader } from '@/components/PageHeader';
import { RecordsTable } from '@/components/RecordsTable';
import { Select } from '@/components/Select';
import { cn } from '@/lib/cn';
import { useTranslation } from '@/lib/i18n';
import { MoneyLayout } from '@/layouts/StaffLayout';

interface Row extends FeeStructureSummary {
    programmes: number;
    required: Totals;
}

interface Props {
    years: AcademicYear[];
    counts: Record<number, number>;
    year: AcademicYear | null;
    previous: AcademicYear | null;
    structures: Row[];
    uncovered: Array<{ programme_id: number; programme: string; level: number }> | null;
    canEdit: boolean;
    faculties: Array<{ id: number; name: string; code: string }>;
}

const path = '/staff/money/fee-structures';

export default function FeeStructures({
    years,
    counts,
    year,
    previous,
    structures,
    uncovered,
    canEdit,
    faculties,
}: Props) {
    const { t } = useTranslation();
    const amount = useAmount();
    const day = useDay();
    const [search, setSearch] = useState('');
    const [creating, setCreating] = useState(() => canEdit && new URLSearchParams(window.location.search).has('new'));
    const [copying, setCopying] = useState(false);

    const gaps = uncovered ?? [];
    const notApproved = structures.filter((s) => s.status !== 'approved').length;
    const previousCount = previous ? (counts[previous.id] ?? 0) : 0;
    const needle = search.trim().toLowerCase();
    const shown = structures.filter(
        (s) => !needle || s.name.toLowerCase().includes(needle) || s.code.toLowerCase().includes(needle),
    );
    const pending = structures.filter((s) => s.status === 'submitted').length;
    const drafts = structures.filter((s) => s.status === 'draft' || s.status === 'returned').length;

    const invoicing = structures
        .map((s) => s.invoices_on)
        .filter((d): d is string => Boolean(d))
        .sort()[0];

    return (
        <>
            <Head title={t('money.feeStructures')} />
            <div className="mx-auto flex max-w-page flex-col gap-5">
                <PageHeader
                    crumbs={[{ label: t('staff.moneyPanel.title'), href: path }, { label: t('money.feeStructures') }]}
                    moduleIcon={<ReceiptText className="size-3.5" />}
                    title={t('money.feeStructures')}
                    meta={null}
                    lead={
                        year && structures.length > 0 ? (
                            <span className="mt-1 flex flex-wrap items-center gap-2">
                                <span className="rounded-md bg-sand-100 px-2 py-0.5 text-sm text-text-muted">
                                    {t('money.academicYear', { year: year.name })}
                                </span>
                                {notApproved > 0 && (
                                    <span className="inline-flex items-center gap-1.5 rounded-full bg-amber-50 px-2.5 py-0.5 text-sm font-medium text-amber-700">
                                        <span className="size-1.5 rounded-full bg-amber-500" aria-hidden />
                                        {invoicing
                                            ? t('money.invoicingOpens', {
                                                  date: day(invoicing, false),
                                                  count: notApproved,
                                              })
                                            : t('money.notApproved', { count: notApproved })}
                                    </span>
                                )}
                            </span>
                        ) : undefined
                    }
                    actions={
                        canEdit &&
                        year && (
                            <>
                                {previous && previousCount > 0 && structures.length > 0 && (
                                    <Button
                                        size="lg"
                                        icon={<Copy className="size-4" />}
                                        onClick={() => setCopying(true)}
                                    >
                                        {t('money.copyFrom', { year: previous.name })}
                                    </Button>
                                )}
                                <Button
                                    size="lg"
                                    variant="primary"
                                    icon={<Plus className="size-4" />}
                                    onClick={() => setCreating(true)}
                                >
                                    {t('money.newFeeStructure')}
                                </Button>
                            </>
                        )
                    }
                />

                {!year ? (
                    <EmptyYear />
                ) : structures.length === 0 && (counts[year.id] ?? 0) === 0 ? (
                    <FirstRun
                        year={year}
                        previous={previous}
                        previousCount={previousCount}
                        gaps={gaps.length}
                        canEdit={canEdit}
                        onCopy={() => setCopying(true)}
                        onCreate={() => setCreating(true)}
                    />
                ) : (
                    <>
                        {gaps.length > 0 && <CoverageBanner year={year} gaps={gaps} />}

                        <RecordsTable
                            rows={shown}
                            rowKey={(row) => row.id}
                            tabs={{
                                active: String(year.id),
                                onChange: (key) => router.get(path, { year: key }, { preserveScroll: true }),
                                segments: years.slice(0, 3).map((y, index) => ({
                                    key: String(y.id),
                                    label: y.name,
                                    count: counts[y.id] ?? 0,
                                    tone: index === 0 ? 'primary' : 'neutral',
                                })),
                            }}
                            search={{ value: search, onChange: setSearch, placeholder: t('money.searchStructures') }}
                            onClearFilters={() => setSearch('')}
                            summary={
                                shown.length === 1
                                    ? t('money.oneStructure')
                                    : t('money.structureCount', { count: shown.length })
                            }
                            footerNote={[
                                pending > 0 && t('money.pendingCount', { count: pending }),
                                drafts > 0 && t('money.draftCount', { count: drafts }),
                                gaps.length > 0 && t('money.uncoveredCount', { count: gaps.length }),
                            ]
                                .filter(Boolean)
                                .join(' · ')}
                            onRowClick={(row) => router.visit(`${path}/${row.id}`)}
                            columns={[
                                {
                                    key: 'structure',
                                    header: t('money.feeStructure'),
                                    cell: (row) => (
                                        <span className="flex items-center gap-2">
                                            <Link
                                                href={`${path}/${row.id}`}
                                                onClick={(event) => event.stopPropagation()}
                                                className="font-semibold hover:text-primary"
                                            >
                                                {row.name}
                                            </Link>
                                            <CodePill>{row.code}</CodePill>
                                        </span>
                                    ),
                                },
                                {
                                    key: 'year',
                                    header: t('money.year'),
                                    width: '110px',
                                    cell: () => <span className="tabular-nums">{year.name}</span>,
                                },
                                {
                                    key: 'programmes',
                                    header: t('money.programmes'),
                                    width: '120px',
                                    align: 'end',
                                    cell: (row) => <span className="tabular-nums">{row.programmes}</span>,
                                },
                                {
                                    key: 'perYear',
                                    header: t('money.perYearNational'),
                                    width: '170px',
                                    align: 'end',
                                    cell: (row) => (
                                        <span className="tabular-nums">
                                            {amount(row.required.national)}{' '}
                                            <span className="text-text-subtle">XAF</span>
                                        </span>
                                    ),
                                },
                                {
                                    key: 'status',
                                    header: t('money.status'),
                                    width: '150px',
                                    cell: (row) => <FeeStatusBadge structure={row} />,
                                },
                            ]}
                        />
                    </>
                )}
            </div>

            <Presence when={creating && year}>
                {(y) => <NewStructureDrawer year={y} faculties={faculties} onClose={() => setCreating(false)} />}
            </Presence>
            <Presence when={copying && year && previous && { year, previous }}>
                {({ year: to, previous: from }) => (
                    <CopyModal from={from} to={to} count={previousCount} onClose={() => setCopying(false)} />
                )}
            </Presence>
        </>
    );
}

function CoverageBanner({ year, gaps }: { year: AcademicYear; gaps: NonNullable<Props['uncovered']> }) {
    const { t } = useTranslation();
    const named = gaps.slice(0, 3).map((g) => `${g.programme} L${g.level}`);

    return (
        <section className="flex items-start gap-3 rounded-xl border border-amber-500/30 bg-amber-50 px-4 py-3.5">
            <span className="flex size-8 shrink-0 items-center justify-center rounded-full bg-amber-500 text-white">
                <CircleAlert className="size-4" aria-hidden />
            </span>
            <div className="flex min-w-0 flex-col gap-0.5">
                <p className="text-md font-semibold text-amber-700">
                    {gaps.length === 1
                        ? t('money.oneUncovered', { year: year.name })
                        : t('money.manyUncovered', { count: gaps.length, year: year.name })}
                </p>
                <p className="text-base text-text">
                    {named.join(', ')}
                    {gaps.length > named.length && ` ${t('money.andMore', { count: gaps.length - named.length })}`}
                    {'. '}
                    {t('money.uncoveredLead')}
                </p>
            </div>
        </section>
    );
}

function EmptyYear() {
    const { t } = useTranslation();

    return (
        <section className="rounded-xl border border-dashed border-sand-300 px-6 py-16 text-center">
            <p className="text-md font-semibold">{t('money.noYear')}</p>
            <p className="mt-1 text-base text-text-muted">{t('money.noYearLead')}</p>
            <Button className="mt-4" href="/staff/academics/calendar">
                {t('money.openCalendar')}
            </Button>
        </section>
    );
}

function FirstRun({
    year,
    previous,
    previousCount,
    gaps,
    canEdit,
    onCopy,
    onCreate,
}: {
    year: AcademicYear;
    previous: AcademicYear | null;
    previousCount: number;
    gaps: number;
    canEdit: boolean;
    onCopy: () => void;
    onCreate: () => void;
}) {
    const { t } = useTranslation();
    const canCopy = canEdit && previous !== null && previousCount > 0;

    return (
        <section className="flex flex-col items-center gap-6 rounded-xl border border-dashed border-sand-300 px-6 py-14 text-center">
            <div className="flex items-end gap-3" aria-hidden>
                <span className="h-11 w-14 rounded-md border-[1.5px] border-dashed border-sand-400" />
                <span className="flex h-[70px] w-[72px] flex-col gap-1.5 rounded-md border-[1.5px] border-sand-500 bg-bg p-2.5 shadow-raised">
                    <span className="h-1 w-10 rounded-full bg-sand-300" />
                    <span className="h-1 w-8 rounded-full bg-sand-300" />
                    <span className="h-1 w-6 rounded-full bg-sand-300" />
                    <span className="mt-auto self-end text-[9px] font-semibold text-cobalt-600">XAF</span>
                </span>
                <span className="flex h-11 w-14 items-center justify-center rounded-md border-[1.5px] border-dashed border-cobalt-400 bg-cobalt-50 text-cobalt-600">
                    <Plus className="size-3.5" />
                </span>
            </div>
            <div className="flex max-w-[600px] flex-col gap-2">
                <h2 className="text-xl font-semibold tracking-tight">{t('money.setFees', { year: year.name })}</h2>
                <p className="text-md text-text-muted">{t('money.setFeesLead')}</p>
            </div>
            {canEdit && (
                <div className="grid w-full max-w-[880px] gap-3 text-left md:grid-cols-3">
                    <StartCard
                        icon={<Copy className="size-4" />}
                        tone="cobalt"
                        title={t('money.copyLastYear')}
                        badge={canCopy ? t('money.recommended') : undefined}
                        lead={
                            canCopy
                                ? t('money.copyLastYearLead', { count: previousCount, year: previous!.name })
                                : t('money.nothingToCopy')
                        }
                        action={canCopy ? t('money.copyCount', { count: previousCount }) : undefined}
                        onClick={canCopy ? onCopy : undefined}
                        highlighted={canCopy}
                    />
                    <StartCard
                        icon={<FileText className="size-4" />}
                        tone="leaf"
                        title={t('money.startFromTemplate')}
                        lead={t('money.templateLead')}
                        action={t('money.chooseTemplate')}
                        onClick={onCreate}
                    />
                    <StartCard
                        icon={<Upload className="size-4" />}
                        tone="peach"
                        title={t('money.importSpreadsheet')}
                        lead={t('money.importLead')}
                        action={t('common.comingSoon')}
                        actionIcon={<Download className="size-3.5" />}
                    />
                </div>
            )}
            {gaps > 0 && (
                <p className="flex items-center gap-3 rounded-full border border-amber-500/30 bg-amber-50 py-2 pr-4 pl-2 text-base">
                    <span className="flex size-7 items-center justify-center rounded-full bg-amber-500 text-white">
                        <CircleAlert className="size-3.5" aria-hidden />
                    </span>
                    {t('money.levelsNeedStructure', { count: gaps })}
                </p>
            )}
        </section>
    );
}

const tones = {
    cobalt: 'bg-cobalt-50 text-cobalt-600',
    leaf: 'bg-leaf-50 text-leaf-700',
    peach: 'bg-cat-peach-bg text-cat-peach-text',
};

function StartCard({
    icon,
    tone,
    title,
    badge,
    lead,
    action,
    actionIcon,
    onClick,
    highlighted = false,
}: {
    icon: React.ReactNode;
    tone: keyof typeof tones;
    title: string;
    badge?: string;
    lead: string;
    action?: string;
    actionIcon?: React.ReactNode;
    onClick?: () => void;
    highlighted?: boolean;
}) {
    return (
        <button
            type="button"
            onClick={onClick}
            disabled={!onClick}
            className={cn(
                'flex flex-col gap-2 rounded-lg border bg-bg p-4 text-left transition',
                highlighted ? 'border-cobalt-600 shadow-[0_0_0_3px_#3451D11A]' : 'border-border',
                onClick ? 'hover:border-cobalt-400' : 'cursor-default',
            )}
        >
            <span className="flex items-center justify-between">
                <span className={cn('flex size-8 items-center justify-center rounded-md', tones[tone])}>{icon}</span>
                {badge && (
                    <span className="rounded-full bg-leaf-50 px-2 py-0.5 text-xs font-semibold text-leaf-700">
                        {badge}
                    </span>
                )}
            </span>
            <span className="mt-1 text-md font-semibold">{title}</span>
            <span className="text-sm leading-[19px] text-text-muted">{lead}</span>
            {action && (
                <span
                    className={cn(
                        'mt-1 flex items-center gap-1.5 text-sm font-semibold',
                        onClick ? 'text-cobalt-700' : 'text-text-subtle',
                    )}
                >
                    {action}
                    {onClick ? <ArrowRight className="size-3.5" aria-hidden /> : actionIcon}
                </span>
            )}
        </button>
    );
}

function NewStructureDrawer({
    year,
    faculties,
    onClose,
}: {
    year: AcademicYear;
    faculties: Props['faculties'];
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const form = useForm({
        academic_year_id: year.id,
        code: '',
        name: '',
        faculty_id: null as number | null,
        template: true,
    });
    const submit = () => form.post(path, { preserveScroll: true });

    return (
        <Drawer
            open
            onClose={onClose}
            title={t('money.newFeeStructure')}
            subtitle={t('money.newStructureLead', { year: year.name })}
            footer={
                <>
                    <Button onClick={onClose}>{t('common.cancel')}</Button>
                    <Button variant="primary" loading={form.processing} onClick={submit}>
                        {t('money.createDraft')}
                    </Button>
                </>
            }
        >
            <form
                className="flex flex-col gap-4"
                onSubmit={(event) => {
                    event.preventDefault();
                    submit();
                }}
            >
                <Field label={t('money.name')} error={form.errors.name}>
                    {(field) => (
                        <TextInput
                            id={field.id}
                            invalid={field.invalid}
                            aria-describedby={field.describedBy}
                            value={form.data.name}
                            placeholder={t('money.namePlaceholder')}
                            onChange={(event) => form.setData('name', event.target.value)}
                        />
                    )}
                </Field>
                <Field label={t('money.code')} hint={t('money.codeHint')} error={form.errors.code}>
                    {(field) => (
                        <TextInput
                            id={field.id}
                            mono
                            invalid={field.invalid}
                            aria-describedby={field.describedBy}
                            value={form.data.code}
                            placeholder="FS-UG"
                            maxLength={20}
                            onChange={(event) => form.setData('code', event.target.value.toUpperCase())}
                        />
                    )}
                </Field>
                <Field label={t('money.faculty')} aside={t('academics.optional')} hint={t('money.facultyHint')}>
                    {(field) => (
                        <Select<number | null>
                            id={field.id}
                            value={form.data.faculty_id}
                            onChange={(id) => form.setData('faculty_id', id)}
                            placeholder={t('money.wholeUniversity')}
                            heading={t('money.faculty')}
                            options={[
                                { value: null, label: t('money.wholeUniversity') },
                                ...faculties.map((f) => ({ value: f.id, label: f.name, hint: f.code })),
                            ]}
                        />
                    )}
                </Field>
                <label className="flex items-start gap-3 rounded-lg border border-border bg-bg p-3">
                    <input
                        type="checkbox"
                        checked={form.data.template}
                        onChange={(event) => form.setData('template', event.target.checked)}
                        className="mt-0.5 size-4 accent-primary"
                    />
                    <span className="flex flex-col gap-0.5">
                        <span className="text-base font-semibold">{t('money.startFromTemplate')}</span>
                        <span className="text-sm text-text-muted">{t('money.templateLead')}</span>
                    </span>
                </label>
                <button type="submit" hidden />
            </form>
        </Drawer>
    );
}

function CopyModal({
    from,
    to,
    count,
    onClose,
}: {
    from: AcademicYear;
    to: AcademicYear;
    count: number;
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const form = useForm({ from_year_id: from.id, to_year_id: to.id, raise: 0 });

    return (
        <Modal
            open
            onClose={onClose}
            width={460}
            title={t('money.copyTitle', { from: from.name, to: to.name })}
            subtitle={t('money.copyLead', { count })}
            actions={
                <>
                    <Button onClick={onClose}>{t('common.cancel')}</Button>
                    <Button
                        variant="primary"
                        loading={form.processing}
                        onClick={() =>
                            form.post('/staff/money/fee-structure-copies', { preserveScroll: true, onSuccess: onClose })
                        }
                    >
                        {t('money.copyCount', { count })}
                    </Button>
                </>
            }
        >
            <Field label={t('money.raiseBy')} hint={t('money.raiseHint')} error={form.errors.raise}>
                {(field) => (
                    <TextInput
                        id={field.id}
                        type="number"
                        min={0}
                        max={100}
                        invalid={field.invalid}
                        aria-describedby={field.describedBy}
                        value={form.data.raise}
                        onChange={(event) => form.setData('raise', Number(event.target.value))}
                        className="w-40"
                    />
                )}
            </Field>
        </Modal>
    );
}

FeeStructures.layout = MoneyLayout;
