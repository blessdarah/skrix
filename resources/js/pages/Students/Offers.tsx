import { Head, router } from '@inertiajs/react';
import { CircleAlert, Clock, Handshake } from 'lucide-react';
import { useState } from 'react';

import { CodePill } from '@/components/Catalogue';
import { EmptyState } from '@/components/EmptyState';
import { useDay } from '@/components/Fees';
import { type Intake, intakeTitle } from '@/components/Intakes';
import { PageHeader } from '@/components/PageHeader';
import { RecordsTable } from '@/components/RecordsTable';
import { Select } from '@/components/Select';
import { StudentsLayout } from '@/layouts/StaffLayout';
import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

export interface Standing {
    programme_id: number;
    code: string;
    name: string;
    name_fr: string | null;
    places: number;
    accepted: number;
    pending: number;
    declined: number;
    lapsed: number;
    held: number;
    waitlist: number;
    open: number;
}

interface Props {
    intakes: Intake[];
    intake: Intake | null;
    programmes: Standing[];
    today: string;
}

/** Picks the singular form of a counted message, kept under the same key with "One" added. */
export function usePlural() {
    const { t } = useTranslation();

    return (key: string, count: number, params: Record<string, string | number> = {}) =>
        t((count === 1 ? `${key}One` : key) as TranslationKey, { ...params, count });
}

export function daysUntil(today: string, day: string) {
    return Math.round(
        (new Date(`${day.slice(0, 10)}T00:00:00`).getTime() - new Date(`${today.slice(0, 10)}T00:00:00`).getTime()) /
            86_400_000,
    );
}

/** Where an intake's acceptance window stands, for the board's banner. */
export function DeadlineBanner({
    intake,
    today,
    pending,
    held,
}: {
    intake: Intake;
    today: string;
    pending: number;
    held: number;
}) {
    const { t } = useTranslation();
    const plural = usePlural();
    const day = useDay();
    if (!intake.accept_by) return null;
    const left = daysUntil(today, intake.accept_by);
    const lapsed = left < 0;
    if (lapsed && held === 0) return null;

    return (
        <section
            role="status"
            className={cn(
                'flex items-start gap-3 rounded-xl border px-4 py-3.5',
                lapsed ? 'border-red-600/30 bg-red-50' : 'border-amber-500/30 bg-amber-50',
            )}
        >
            <span
                className={cn(
                    'flex size-7 shrink-0 items-center justify-center rounded-full text-white',
                    lapsed ? 'bg-red-600' : 'bg-amber-500',
                )}
            >
                {lapsed ? <CircleAlert className="size-4" aria-hidden /> : <Clock className="size-4" aria-hidden />}
            </span>
            <span className="flex flex-col gap-0.5 text-base">
                <span className={cn('font-semibold', lapsed ? 'text-red-700' : 'text-amber-700')}>
                    {lapsed
                        ? plural('offers.banner.lapsed', held, { date: day(intake.accept_by) })
                        : t('offers.banner.acceptBy', {
                              date: day(intake.accept_by, false),
                              days: left === 0 ? t('offers.lastDay') : plural('offers.days', left),
                          })}
                </span>
                <span>{lapsed ? t('offers.banner.lapsedLead') : plural('offers.banner.acceptByLead', pending)}</span>
            </span>
        </section>
    );
}

export default function Offers({ intakes, intake, programmes, today }: Props) {
    const { t, locale } = useTranslation();
    const [tab, setTab] = useState('all');
    const [search, setSearch] = useState('');
    const crumbs = [
        { label: t('staff.studentsPanel.title') },
        ...(intake ? [{ label: intakeTitle(intake, locale) }] : []),
        { label: t('offers.title') },
    ];
    const name = (p: Standing) => (locale === 'fr' && p.name_fr ? p.name_fr : p.name);
    const needle = search.trim().toLowerCase();
    const rows = programmes
        .filter((p) => tab === 'all' || p.open > 0)
        .filter((p) => !needle || name(p).toLowerCase().includes(needle) || p.code.toLowerCase().includes(needle));
    const sum = (key: keyof Standing) => programmes.reduce((total, p) => total + (p[key] as number), 0);
    const offers = sum('accepted') + sum('pending') + sum('declined') + sum('lapsed');
    const open = (programme: Standing) =>
        router.visit(`/staff/students/offers/${programme.programme_id}?intake=${intake?.id ?? ''}`);

    return (
        <>
            <Head title={t('offers.title')} />
            <div className="mx-auto flex w-full max-w-page flex-col gap-5">
                <PageHeader
                    crumbs={crumbs}
                    moduleIcon={<Handshake className="size-3.5" />}
                    title={t('offers.title')}
                    meta={intake ? <CodePill className="order-last self-start">{intake.code}</CodePill> : undefined}
                    actions={
                        intakes.length > 1 && intake ? (
                            <div className="w-72">
                                <Select
                                    value={intake.id}
                                    onChange={(id) => router.get('/staff/students/offers', { intake: id })}
                                    options={intakes.map((i) => ({ value: i.id, label: intakeTitle(i, locale) }))}
                                />
                            </div>
                        ) : undefined
                    }
                />

                {!intake ? (
                    <EmptyState icon={<Handshake className="size-6" />} title={t('offers.noIntake')}>
                        {t('offers.noIntakeLead')}
                    </EmptyState>
                ) : (
                    <>
                        <DeadlineBanner intake={intake} today={today} pending={sum('pending')} held={sum('held')} />
                        <RecordsTable
                            rows={rows}
                            rowKey={(row) => row.programme_id}
                            onRowClick={open}
                            tabs={{
                                active: tab,
                                onChange: setTab,
                                segments: [
                                    { key: 'all', label: t('offers.tabs.all'), count: programmes.length },
                                    {
                                        key: 'open',
                                        label: t('offers.tabs.open'),
                                        count: programmes.filter((p) => p.open > 0).length,
                                    },
                                ],
                            }}
                            search={{ value: search, onChange: setSearch, placeholder: t('offers.search') }}
                            footerNote={
                                offers === 0
                                    ? t('offers.noOffers')
                                    : t('offers.totals', {
                                          offers,
                                          accepted: sum('accepted'),
                                          percent: Math.round((sum('accepted') / offers) * 100),
                                          pending: sum('pending'),
                                          declined: sum('declined'),
                                          lapsed: sum('lapsed'),
                                      })
                            }
                            pagination={{
                                from: 1,
                                to: rows.length,
                                total: rows.length,
                                perPage: Math.max(rows.length, 25),
                            }}
                            empty={<EmptyState icon={<Handshake className="size-6" />} title={t('offers.none')} />}
                            columns={[
                                {
                                    key: 'programme',
                                    header: t('offers.columns.programme'),
                                    cell: (p) => (
                                        <span className="flex min-w-0 flex-col">
                                            <span className="truncate font-semibold">{name(p)}</span>
                                            <span className="font-mono text-xs text-text-muted">{p.code}</span>
                                        </span>
                                    ),
                                },
                                {
                                    key: 'places',
                                    header: t('offers.columns.places'),
                                    width: '90px',
                                    align: 'end',
                                    cell: (p) => <span className="tabular-nums">{p.places}</span>,
                                },
                                {
                                    key: 'accepted',
                                    header: t('offers.columns.accepted'),
                                    width: '210px',
                                    cell: (p) => {
                                        const percent = p.places ? Math.round((p.accepted / p.places) * 100) : 0;

                                        return (
                                            <span className="flex items-center gap-3">
                                                <span className="w-8 font-semibold tabular-nums">{p.accepted}</span>
                                                <span className="h-1.5 w-20 overflow-hidden rounded-full bg-sand-200">
                                                    <span
                                                        className="block h-full rounded-full bg-leaf-500"
                                                        style={{ width: `${Math.min(percent, 100)}%` }}
                                                    />
                                                </span>
                                                <span className="text-xs text-text-subtle tabular-nums">
                                                    {percent}%
                                                </span>
                                            </span>
                                        );
                                    },
                                },
                                {
                                    key: 'pending',
                                    header: t('offers.columns.pending'),
                                    width: '100px',
                                    align: 'end',
                                    cell: (p) => (
                                        <span
                                            className={cn(
                                                'tabular-nums',
                                                p.pending > 0 ? 'text-amber-700' : 'text-text-subtle',
                                            )}
                                        >
                                            {p.pending}
                                        </span>
                                    ),
                                },
                                {
                                    key: 'declined',
                                    header: t('offers.columns.declined'),
                                    width: '100px',
                                    align: 'end',
                                    cell: (p) => (
                                        <span className={cn('tabular-nums', p.declined === 0 && 'text-text-subtle')}>
                                            {p.declined}
                                        </span>
                                    ),
                                },
                                {
                                    key: 'held',
                                    header: t('offers.columns.held'),
                                    width: '90px',
                                    align: 'end',
                                    cell: (p) => (
                                        <span
                                            className={cn(
                                                'tabular-nums',
                                                p.held > 0 ? 'font-semibold text-red-700' : 'text-text-subtle',
                                            )}
                                        >
                                            {p.held}
                                        </span>
                                    ),
                                },
                                {
                                    key: 'open',
                                    header: t('offers.columns.open'),
                                    width: '80px',
                                    align: 'end',
                                    cell: (p) => (
                                        <span
                                            className={cn(
                                                'tabular-nums',
                                                p.open > 0 ? 'font-semibold text-leaf-700' : 'text-text-subtle',
                                            )}
                                        >
                                            {p.open}
                                        </span>
                                    ),
                                },
                                {
                                    key: 'waitlist',
                                    header: t('offers.columns.waitlist'),
                                    width: '160px',
                                    cell: (p) =>
                                        p.waitlist > 0 ? (
                                            <span className="flex items-center gap-1.5 self-start rounded-full bg-cobalt-50 px-2.5 py-0.5 text-xs font-semibold text-cobalt-700">
                                                <span className="size-1.5 rounded-full bg-current" aria-hidden />
                                                {t('offers.waiting', { count: p.waitlist })}
                                            </span>
                                        ) : (
                                            <span className="text-text-subtle">{t('offers.noWaitlist')}</span>
                                        ),
                                },
                            ]}
                        />
                    </>
                )}
            </div>
        </>
    );
}

Offers.layout = StudentsLayout;
