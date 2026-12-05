import { Head, router } from '@inertiajs/react';
import { Inbox, MessageSquare } from 'lucide-react';
import { useState } from 'react';

import { Avatar } from '@/components/Avatar';
import { useDay } from '@/components/Fees';
import { EmptyState } from '@/components/EmptyState';
import {
    changeOf,
    type HelpKind,
    type HelpStatus,
    HelpStatusPill,
    kindIcons,
    useRequestTitle,
} from '@/components/HelpRequests';
import { PageHeader } from '@/components/PageHeader';
import { RecordsTable } from '@/components/RecordsTable';
import { usePlural } from '@/pages/Students/Offers';
import { StudentsLayout } from '@/layouts/StaffLayout';
import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

interface Row {
    id: number;
    number: string | null;
    kind: HelpKind;
    subject: string;
    field: 'name' | 'date_of_birth' | null;
    current_value: string | null;
    requested_value: string | null;
    status: HelpStatus;
    reply_by: string;
    info_due_on: string | null;
    resolved_at: string | null;
    applicant: string;
    application: string | null;
    assigned_to: string | null;
    mine: boolean;
}

interface Props {
    filter: { tab: string; q: string };
    counts: Record<string, number>;
    due: { overdue: number; tomorrow: number; unassigned: number };
    rows: {
        data: Row[];
        current_page: number;
        per_page: number;
        total: number;
        from: number | null;
        to: number | null;
    };
    today: string;
}

const tabs = ['open', 'needs_info', 'resolved', 'all'];

export default function Requests({ filter, counts, due, rows, today }: Props) {
    const { t } = useTranslation();
    const day = useDay();
    const title = useRequestTitle();
    const plural = usePlural();
    const [search, setSearch] = useState(filter.q ?? '');
    const visit = (params: { tab?: string; q?: string; page?: number }) =>
        router.get(
            '/staff/students/requests',
            { tab: params.tab ?? filter.tab, q: params.q ?? search, page: params.page },
            { preserveState: true, preserveScroll: true },
        );
    const tomorrow = new Date(`${today}T00:00:00`);
    tomorrow.setDate(tomorrow.getDate() + 1);
    const tomorrowDay = tomorrow.toISOString().slice(0, 10);
    const notes = [
        due.overdue > 0 && plural('requests.due.overdue', due.overdue),
        due.tomorrow > 0 && plural('requests.due.tomorrow', due.tomorrow),
        due.unassigned > 0 && plural('requests.due.unassigned', due.unassigned),
    ].filter(Boolean);

    return (
        <>
            <Head title={t('requests.title')} />
            <div className="mx-auto flex w-full max-w-page flex-col gap-5">
                <PageHeader
                    crumbs={[{ label: t('staff.studentsPanel.title') }, { label: t('requests.title') }]}
                    moduleIcon={<Inbox className="size-3.5" />}
                    title={t('requests.title')}
                    lead={t('requests.lead')}
                />
                <RecordsTable
                    rows={rows.data}
                    rowKey={(row) => row.id}
                    onRowClick={(row) => router.visit(`/staff/students/requests/${row.id}`)}
                    tabs={{
                        active: filter.tab,
                        onChange: (tab) => visit({ tab, page: 1 }),
                        segments: tabs.map((key) => ({
                            key,
                            label: t(`requests.tabs.${key}` as TranslationKey),
                            count: counts[key] ?? 0,
                        })),
                    }}
                    search={{
                        value: search,
                        onChange: (value) => {
                            setSearch(value);
                            visit({ q: value, page: 1 });
                        },
                        placeholder: t('requests.search'),
                    }}
                    footerNote={notes.length > 0 ? notes.join(' · ') : undefined}
                    pagination={{
                        from: rows.from ?? 0,
                        to: rows.to ?? 0,
                        total: rows.total,
                        perPage: rows.per_page,
                        onPrevious: () => visit({ page: rows.current_page - 1 }),
                        onNext: () => visit({ page: rows.current_page + 1 }),
                    }}
                    empty={
                        <EmptyState icon={<MessageSquare className="size-6" />} title={t('requests.none')}>
                            {filter.tab === 'open' ? t('requests.noneLead') : undefined}
                        </EmptyState>
                    }
                    columns={[
                        {
                            key: 'request',
                            header: t('requests.columns.request'),
                            width: '210px',
                            cell: (row) => {
                                const Icon = kindIcons[row.kind];

                                return (
                                    <span className="flex items-center gap-2.5">
                                        <span className="flex size-7 shrink-0 items-center justify-center rounded-md bg-cobalt-50 text-cobalt-700">
                                            <Icon className="size-3.5" aria-hidden />
                                        </span>
                                        <span className="flex min-w-0 flex-col">
                                            <span className="font-mono text-sm">{row.number}</span>
                                            <span className="truncate text-xs text-text-muted">
                                                {t(`help.kinds.${row.kind}` as TranslationKey)}
                                            </span>
                                        </span>
                                    </span>
                                );
                            },
                        },
                        {
                            key: 'applicant',
                            header: t('requests.columns.applicant'),
                            cell: (row) => (
                                <span className="flex min-w-0 flex-col">
                                    <span className="truncate font-semibold">{row.applicant}</span>
                                    <span className="font-mono text-xs text-text-muted">{row.application}</span>
                                </span>
                            ),
                        },
                        {
                            key: 'subject',
                            header: t('requests.columns.subject'),
                            cell: (row) => {
                                const change = changeOf(row);

                                return (
                                    <span className="flex min-w-0 flex-col">
                                        <span className="truncate">{title(row)}</span>
                                        {change && <span className="truncate text-xs text-text-muted">{change}</span>}
                                    </span>
                                );
                            },
                        },
                        {
                            key: 'status',
                            header: t('requests.columns.status'),
                            width: '170px',
                            cell: (row) => <HelpStatusPill status={row.status} staff />,
                        },
                        {
                            key: 'due',
                            header: t('requests.columns.replyBy'),
                            width: '140px',
                            cell: (row) => {
                                if (row.status === 'resolved') {
                                    return (
                                        <span className="text-text-muted">
                                            {row.resolved_at ? day(row.resolved_at, false) : '—'}
                                        </span>
                                    );
                                }
                                if (row.status === 'needs_info') {
                                    return (
                                        <span className="flex flex-col text-sm">
                                            <span className="text-text-muted">{t('requests.waitingOn')}</span>
                                            {row.info_due_on && <span>{day(row.info_due_on, false)}</span>}
                                        </span>
                                    );
                                }
                                const overdue = row.reply_by < today;
                                const soon = row.reply_by === tomorrowDay || row.reply_by === today;

                                return (
                                    <span className="flex flex-col text-sm">
                                        <span
                                            className={cn(
                                                'font-semibold',
                                                overdue ? 'text-red-700' : soon ? 'text-amber-700' : 'text-text',
                                            )}
                                        >
                                            {overdue ? t('requests.overdue') : day(row.reply_by, false)}
                                        </span>
                                        {overdue && (
                                            <span className="text-xs text-red-700">{day(row.reply_by, false)}</span>
                                        )}
                                    </span>
                                );
                            },
                        },
                        {
                            key: 'assigned',
                            header: t('requests.columns.assigned'),
                            width: '150px',
                            cell: (row) =>
                                row.assigned_to ? (
                                    <span className="flex items-center gap-2">
                                        <Avatar name={row.assigned_to} size={24} />
                                        <span className="truncate">
                                            {row.mine ? t('requests.you') : row.assigned_to}
                                        </span>
                                    </span>
                                ) : (
                                    <span className="flex items-center gap-2 text-text-subtle">
                                        <span
                                            className="size-6 rounded-full border border-dashed border-border-strong"
                                            aria-hidden
                                        />
                                        {t('requests.nobody')}
                                    </span>
                                ),
                        },
                    ]}
                />
            </div>
        </>
    );
}

Requests.layout = StudentsLayout;
