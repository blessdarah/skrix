import { Head, router } from '@inertiajs/react';
import { Check, FileText, FileUser } from 'lucide-react';

import { StatusPill } from '@/components/ApplicationStatus';
import { Avatar } from '@/components/Avatar';
import { CodePill } from '@/components/Catalogue';
import { EmptyState } from '@/components/EmptyState';
import { useDay } from '@/components/Fees';
import { type Intake, intakeTitle } from '@/components/Intakes';
import { PageHeader } from '@/components/PageHeader';
import { RecordsTable } from '@/components/RecordsTable';
import { Select } from '@/components/Select';
import { StudentsLayout } from '@/layouts/StaffLayout';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

interface Row {
    id: number;
    number: string | null;
    status: string;
    updated_at: string;
    applicant: string;
    first_choice: { name: string; code: string } | null;
    documents: number;
    verified: number;
    unclear: number;
    fee_paid: boolean;
}

interface Page {
    data: Row[];
    current_page: number;
    per_page: number;
    total: number;
    from: number | null;
    to: number | null;
}

interface Props {
    intakes: Intake[];
    intake: Intake | null;
    applications: Page | null;
    counts: Record<string, number>;
    status?: string;
}

const filters = ['submitted', 'needs_info', 'in_vetting', 'draft', 'withdrawn'];

export default function Applications({ intakes, intake, applications, counts, status = '' }: Props) {
    const { t, locale } = useTranslation();
    const day = useDay();
    const visit = (params: { intake?: number; status?: string; page?: number }) =>
        router.get(
            '/staff/students/applications',
            { intake: params.intake ?? intake?.id, status: params.status ?? status, page: params.page },
            { preserveState: true, preserveScroll: true },
        );
    const rows = applications?.data ?? [];
    const total = applications?.total ?? 0;
    const crumbs = [{ label: t('staff.studentsPanel.title') }, { label: t('admissionRecords.crumb') }];

    return (
        <>
            <Head title={t('admissionRecords.title')} />
            <div className="mx-auto flex w-full max-w-page flex-col gap-5">
                <PageHeader
                    crumbs={crumbs}
                    moduleIcon={<FileUser className="size-3.5" />}
                    title={t('admissionRecords.title')}
                    lead={intake ? t('admissionRecords.lead', { intake: intakeTitle(intake, locale) }) : undefined}
                    actions={
                        intakes.length > 1 && intake ? (
                            <div className="w-72">
                                <Select
                                    value={intake.id}
                                    onChange={(id) => visit({ intake: id, status: '' })}
                                    options={intakes.map((i) => ({ value: i.id, label: intakeTitle(i, locale) }))}
                                />
                            </div>
                        ) : undefined
                    }
                />

                {!intake || !applications ? (
                    <EmptyState icon={<FileText className="size-6" />} title={t('admissionRecords.noIntake')}>
                        {t('admissionRecords.noIntakeLead')}
                    </EmptyState>
                ) : (
                    <RecordsTable
                        rows={rows}
                        rowKey={(row) => row.id}
                        onRowClick={(row) => router.visit(`/staff/students/applications/${row.id}`)}
                        tabs={{
                            active: status || 'all',
                            onChange: (key) => visit({ status: key === 'all' ? '' : key }),
                            segments: [
                                { key: 'all', label: t('admissionRecords.all'), count: counts.all ?? 0 },
                                ...filters.map((key) => ({
                                    key,
                                    label: t(`apply.status.states.${key}` as TranslationKey),
                                    count: counts[key] ?? 0,
                                    tone:
                                        key === 'needs_info' && counts[key]
                                            ? ('danger' as const)
                                            : ('neutral' as const),
                                })),
                            ],
                        }}
                        summary={
                            total === 1 ? t('admissionRecords.one') : t('admissionRecords.summary', { count: total })
                        }
                        pagination={{
                            from: applications.from ?? 0,
                            to: applications.to ?? 0,
                            total,
                            perPage: applications.per_page,
                            onPrevious: () => visit({ page: applications.current_page - 1 }),
                            onNext: () => visit({ page: applications.current_page + 1 }),
                        }}
                        empty={
                            <EmptyState
                                icon={<FileText className="size-6" />}
                                title={counts.all ? t('admissionRecords.none') : t('admissionRecords.empty')}
                            >
                                {counts.all ? undefined : t('admissionRecords.emptyLead')}
                            </EmptyState>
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
                                key: 'choice',
                                header: t('admissionRecords.firstChoice'),
                                cell: (row) => {
                                    const first = row.first_choice;

                                    return first ? (
                                        <span className="flex flex-col gap-1">
                                            <span>{first.name}</span>
                                            <CodePill className="self-start">{first.code}</CodePill>
                                        </span>
                                    ) : (
                                        <span className="text-text-subtle">—</span>
                                    );
                                },
                            },
                            {
                                key: 'status',
                                header: t('admissionRecords.status'),
                                width: '150px',
                                cell: (row) => (
                                    <span className="flex">
                                        <StatusPill status={row.status} />
                                    </span>
                                ),
                            },
                            {
                                key: 'documents',
                                header: t('admissionRecords.documents'),
                                width: '130px',
                                cell: (row) => (
                                    <span className="flex flex-col">
                                        <span className="font-semibold tabular-nums">
                                            {row.verified}/{row.documents}
                                        </span>
                                        {row.unclear > 0 && (
                                            <span className="text-xs font-semibold text-amber-700">
                                                {t('admissionRecords.unclear', { count: row.unclear })}
                                            </span>
                                        )}
                                    </span>
                                ),
                            },
                            {
                                key: 'fee',
                                header: t('admissionRecords.fee'),
                                width: '80px',
                                cell: (row) =>
                                    row.fee_paid ? (
                                        <Check
                                            className="size-4 text-leaf-600"
                                            aria-label={t('admissionRecords.payment.succeeded')}
                                        />
                                    ) : (
                                        <span className="text-text-subtle">—</span>
                                    ),
                            },
                            {
                                key: 'updated',
                                header: t('admissionRecords.updated'),
                                width: '130px',
                                cell: (row) => <span className="text-text-muted">{day(row.updated_at)}</span>,
                            },
                        ]}
                    />
                )}
            </div>
        </>
    );
}

Applications.layout = StudentsLayout;
