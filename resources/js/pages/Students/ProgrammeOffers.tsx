import { Head, router, usePage } from '@inertiajs/react';
import { Check, CircleAlert, FileText, Handshake, Plus } from 'lucide-react';
import { type ReactNode, useState } from 'react';

import { Avatar } from '@/components/Avatar';
import { Button } from '@/components/Button';
import { CodePill } from '@/components/Catalogue';
import { Drawer, Modal, Presence } from '@/components/Drawer';
import { EmptyState } from '@/components/EmptyState';
import { useAmount, useDay } from '@/components/Fees';
import { type Intake } from '@/components/Intakes';
import { PageHeader } from '@/components/PageHeader';
import { channelNames, formatPhone, type Payment, useWhen } from '@/components/Payments';
import { type Column, RecordsTable } from '@/components/RecordsTable';
import { StudentsLayout } from '@/layouts/StaffLayout';
import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

import { daysUntil, type Standing, usePlural } from './Offers';

type Tab = 'pending' | 'accepted' | 'declined' | 'lapsed' | 'waitlist';
type Status = 'pending' | 'accepted' | 'declined' | 'lapsed';

interface OfferRow {
    id: number;
    application_id: number;
    number: string | null;
    applicant: string;
    reference: string | null;
    status: Status;
    expires_at: string;
    accepted_at: string | null;
    declined_at: string | null;
    decline_reason: string | null;
    lapsed_at: string | null;
    released_at: string | null;
    payment: Payment | null;
}

interface WaitingRow {
    rank: number;
    application_id: number;
    number: string | null;
    applicant: string;
    decided_at: string | null;
    offer: Status | null;
    offer_id: number | null;
    expires_at: string | null;
}

interface Detail extends OfferRow {
    rank: number;
    sent_at: string | null;
    code: string | null;
    created_at: string;
    trail: Array<{ action: string; at: string; actor: string | null }>;
}

interface Page<Row> {
    data: Row[];
    current_page: number;
    per_page: number;
    total: number;
    from: number | null;
    to: number | null;
}

interface Props {
    intake: Intake;
    programme: Standing;
    filter: { intake: number; tab: Tab; q: string; offer: number };
    counts: Record<Tab, number>;
    rows: Page<OfferRow | WaitingRow>;
    offer: Detail | null;
    canManage: boolean;
    today: string;
    sendable: number;
    next: WaitingRow[];
    window: number;
}

const tabs: Tab[] = ['pending', 'accepted', 'declined', 'lapsed', 'waitlist'];

const statusTones: Record<Status, string> = {
    pending: 'bg-amber-50 text-amber-700',
    accepted: 'bg-leaf-50 text-leaf-700',
    declined: 'bg-red-50 text-red-700',
    lapsed: 'bg-sand-100 text-text-muted',
};

function Pill({ className, children }: { className: string; children: ReactNode }) {
    return (
        <span
            className={cn(
                'flex items-center gap-1.5 self-start rounded-full px-2.5 py-0.5 text-xs font-semibold whitespace-nowrap',
                className,
            )}
        >
            <span className="size-1.5 rounded-full bg-current" aria-hidden />
            {children}
        </span>
    );
}

function Applicant({ name, number }: { name: string; number: string | null }) {
    return (
        <span className="flex items-center gap-3">
            <Avatar name={name} size={28} />
            <span className="flex min-w-0 flex-col">
                <span className="truncate font-semibold">{name}</span>
                <span className="font-mono text-xs text-text-muted">{number ?? '—'}</span>
            </span>
        </span>
    );
}

export default function ProgrammeOffers({
    intake,
    programme,
    filter,
    counts,
    rows,
    offer,
    canManage,
    today,
    sendable,
    next,
    window,
}: Props) {
    const { t, locale } = useTranslation();
    const plural = usePlural();
    const day = useDay();
    const when = useWhen();
    const amount = useAmount();
    const flash = usePage().flash as { status?: string };
    const [search, setSearch] = useState(filter.q ?? '');
    const [releasing, setReleasing] = useState<number[] | null>(null);
    const [sending, setSending] = useState(false);
    const queued = next.map((w) => w.application_id);
    const path = `/staff/students/offers/${programme.programme_id}`;
    const name = locale === 'fr' && programme.name_fr ? programme.name_fr : programme.name;
    const visit = (params: Partial<{ tab: Tab; q: string; page: number; offer: number }>, only?: string[]) =>
        router.get(
            path,
            {
                intake: intake.id,
                tab: params.tab ?? filter.tab,
                q: (params.q ?? search) || undefined,
                page: params.page,
                offer: params.offer || undefined,
            },
            { preserveState: true, preserveScroll: true, only },
        );
    const left = intake.accept_by ? daysUntil(today, intake.accept_by) : null;
    const waitlist = filter.tab === 'waitlist';

    const offerColumns: Record<Exclude<Tab, 'waitlist'>, Column<OfferRow>[]> = {
        pending: [
            {
                key: 'expires',
                header: t('offers.columns.acceptBy'),
                width: '160px',
                cell: (row) => <span>{when(row.expires_at)}</span>,
            },
            {
                key: 'payment',
                header: t('offers.columns.payment'),
                width: '220px',
                cell: (row) =>
                    row.payment?.status === 'pending' ? (
                        <Pill className="bg-cobalt-50 text-cobalt-700">{t('offers.payment.waiting')}</Pill>
                    ) : row.payment ? (
                        <span className="text-text-muted">
                            {t(`offers.payment.${row.payment.status}` as TranslationKey)}
                        </span>
                    ) : (
                        <span className="text-text-subtle">{t('offers.payment.none')}</span>
                    ),
            },
        ],
        accepted: [
            {
                key: 'accepted',
                header: t('offers.columns.accepted_at'),
                width: '130px',
                cell: (row) => <span>{row.accepted_at ? day(row.accepted_at, false) : '—'}</span>,
            },
            {
                key: 'paid',
                header: t('offers.columns.paid', { amount: amount(intake.acceptance_fee) }),
                width: '240px',
                cell: (row) =>
                    row.payment?.status === 'succeeded' ? (
                        <span className="flex flex-col">
                            <span className="text-leaf-700">
                                {t('offers.paidWith', { channel: t(channelNames[row.payment.channel]) })}
                            </span>
                            <span className="font-mono text-xs text-text-muted">{row.payment.number}</span>
                        </span>
                    ) : (
                        <span className="text-text-subtle">{t('offers.noFee')}</span>
                    ),
            },
        ],
        declined: [
            {
                key: 'declined',
                header: t('offers.columns.declined_at'),
                width: '130px',
                cell: (row) => <span>{row.declined_at ? day(row.declined_at, false) : '—'}</span>,
            },
            {
                key: 'reason',
                header: t('offers.columns.reason'),
                width: '280px',
                cell: (row) =>
                    row.decline_reason ? (
                        <span className="line-clamp-2">{row.decline_reason}</span>
                    ) : (
                        <span className="text-text-subtle">{t('offers.noReason')}</span>
                    ),
            },
        ],
        lapsed: [
            {
                key: 'check',
                header: t('offers.columns.check'),
                width: '200px',
                cell: (row) =>
                    row.payment ? (
                        <span className="text-text-muted">
                            {t(`offers.payment.${row.payment.status}` as TranslationKey)}
                        </span>
                    ) : (
                        <span className="text-text-muted">{t('offers.payment.notFound')}</span>
                    ),
            },
            {
                key: 'place',
                header: t('offers.columns.place'),
                width: '130px',
                cell: (row) =>
                    row.released_at ? (
                        <Pill className="bg-leaf-50 text-leaf-700">{t('offers.released')}</Pill>
                    ) : (
                        <Pill className="bg-sand-100 text-text-muted">{t('offers.held')}</Pill>
                    ),
            },
        ],
    };

    const columns: Column<OfferRow | WaitingRow>[] = waitlist
        ? [
              {
                  key: 'rank',
                  header: t('offers.columns.rank'),
                  width: '80px',
                  align: 'end',
                  cell: (row) => <span className="font-semibold tabular-nums">{(row as WaitingRow).rank}</span>,
              },
              {
                  key: 'applicant',
                  header: t('offers.columns.applicant'),
                  cell: (row) => <Applicant name={row.applicant} number={row.number} />,
              },
              {
                  key: 'decided',
                  header: t('offers.columns.waitlisted'),
                  width: '160px',
                  cell: (row) => {
                      const decided = (row as WaitingRow).decided_at;

                      return <span>{decided ? day(decided) : '—'}</span>;
                  },
              },
              {
                  key: 'status',
                  header: t('offers.columns.status'),
                  width: '260px',
                  cell: (row) => {
                      const w = row as WaitingRow;
                      if (w.offer) {
                          return (
                              <Pill className={statusTones[w.offer]}>
                                  {w.offer === 'pending' && w.expires_at
                                      ? t('offers.waitlist.offeredUntil', { when: when(w.expires_at) })
                                      : t(`offers.waitlist.${w.offer}` as TranslationKey)}
                              </Pill>
                          );
                      }

                      return queued.includes(w.application_id) ? (
                          <Pill className="bg-cobalt-50 text-cobalt-700">{t('offers.waitlist.queued')}</Pill>
                      ) : (
                          <Pill className="bg-sand-100 text-text-muted">{t('offers.waitlist.waiting')}</Pill>
                      );
                  },
              },
          ]
        : [
              {
                  key: 'applicant',
                  header: t('offers.columns.applicant'),
                  cell: (row) => <Applicant name={row.applicant} number={row.number} />,
              },
              {
                  key: 'reference',
                  header: t('offers.columns.offer'),
                  width: '190px',
                  cell: (row) => <span className="font-mono text-sm">{(row as OfferRow).reference ?? '—'}</span>,
              },
              ...(offerColumns[filter.tab as Exclude<Tab, 'waitlist'>] as Column<OfferRow | WaitingRow>[]),
          ];

    const heldIds = rows.data
        .filter((r): r is OfferRow => 'id' in r && r.status === 'lapsed' && !r.released_at)
        .map((r) => r.id);

    return (
        <>
            <Head title={name} />
            <div className="mx-auto flex w-full max-w-page flex-col gap-5">
                <PageHeader
                    crumbs={[
                        { label: t('staff.studentsPanel.title') },
                        { label: t('offers.title'), href: `/staff/students/offers?intake=${intake.id}` },
                        { label: name },
                    ]}
                    moduleIcon={<Handshake className="size-3.5" />}
                    title={name}
                    lead={
                        <span className="flex flex-wrap items-center gap-2">
                            <CodePill>{programme.code}</CodePill>
                            {intake.accept_by && left !== null && (
                                <Pill className={left < 0 ? 'bg-red-50 text-red-700' : 'bg-amber-50 text-amber-700'}>
                                    {left < 0
                                        ? t('offers.deadlinePassed', { date: day(intake.accept_by) })
                                        : t('offers.acceptingUntil', { date: day(intake.accept_by) })}
                                </Pill>
                            )}
                            <span className="text-sm text-text-muted">
                                {plural('offers.placesLine', programme.places)} ·{' '}
                                {plural('offers.openLine', programme.open)}
                            </span>
                        </span>
                    }
                    actions={
                        canManage && sendable > 0 ? (
                            <Button variant="primary" onClick={() => setSending(true)}>
                                {plural('offers.waitlist.send', sendable)}
                            </Button>
                        ) : canManage && programme.held > 0 ? (
                            <Button
                                variant="primary"
                                onClick={() =>
                                    filter.tab === 'lapsed' ? setReleasing(heldIds) : visit({ tab: 'lapsed', page: 1 })
                                }
                            >
                                {plural('offers.release.button', programme.held)}
                            </Button>
                        ) : undefined
                    }
                />

                {flash.status === 'offersReleased' && (
                    <p
                        role="status"
                        className="flex items-center gap-2 rounded-md bg-leaf-50 px-4 py-3 text-base text-leaf-700"
                    >
                        <Check className="size-4" aria-hidden />
                        {t('offers.release.done')}
                    </p>
                )}

                {flash.status === 'waitlistOffered' && (
                    <p
                        role="status"
                        className="flex items-center gap-2 rounded-md bg-leaf-50 px-4 py-3 text-base text-leaf-700"
                    >
                        <Check className="size-4" aria-hidden />
                        {t('offers.waitlist.done')}
                    </p>
                )}

                {sendable > 0 && (
                    <section
                        className="flex items-start gap-3 rounded-xl border border-cobalt-200 bg-cobalt-50 px-4 py-3.5"
                        role="status"
                    >
                        <span className="flex size-7 shrink-0 items-center justify-center rounded-full bg-cobalt-600 text-white">
                            <Plus className="size-4" aria-hidden />
                        </span>
                        <span className="flex flex-col gap-0.5 text-base">
                            <span className="font-semibold text-cobalt-800">
                                {plural('offers.waitlist.banner', sendable)}
                            </span>
                            <span>{t('offers.waitlist.bannerLead')}</span>
                        </span>
                    </section>
                )}

                {programme.held > 0 && (
                    <section
                        className="flex items-start gap-3 rounded-xl border border-red-600/30 bg-red-50 px-4 py-3.5"
                        role="status"
                    >
                        <span className="flex size-7 shrink-0 items-center justify-center rounded-full bg-red-600 text-white">
                            <CircleAlert className="size-4" aria-hidden />
                        </span>
                        <span className="flex flex-col gap-0.5 text-base">
                            <span className="font-semibold text-red-700">
                                {plural('offers.heldBanner.title', programme.held)}
                            </span>
                            <span>{t('offers.heldBanner.lead')}</span>
                        </span>
                    </section>
                )}

                <RecordsTable
                    key={`${filter.tab}-${rows.current_page}`}
                    rows={rows.data}
                    rowKey={(row) => ('id' in row ? row.id : row.application_id)}
                    onRowClick={(row) =>
                        'id' in row
                            ? visit({ offer: row.id, page: rows.current_page }, ['offer', 'filter'])
                            : router.visit(`/staff/students/applications/${row.application_id}`)
                    }
                    tabs={{
                        active: filter.tab,
                        onChange: (tab) => visit({ tab: tab as Tab, page: 1 }),
                        segments: tabs.map((key) => ({
                            key,
                            label: t(`offers.status.${key}` as TranslationKey),
                            count: counts[key] ?? 0,
                            tone: key === 'lapsed' && programme.held > 0 ? ('danger' as const) : ('neutral' as const),
                        })),
                    }}
                    search={{
                        value: search,
                        onChange: (value) => {
                            setSearch(value);
                            visit({ q: value, page: 1 });
                        },
                        placeholder: t('offers.searchApplicants'),
                    }}
                    bulkActions={
                        canManage && filter.tab === 'lapsed' && heldIds.length > 0
                            ? (selected, clear) => {
                                  const ids = selected.filter((id): id is number => heldIds.includes(id as number));

                                  return (
                                      <>
                                          <span className="text-sm">
                                              {ids.length < selected.length
                                                  ? t('offers.release.skipping', {
                                                        count: selected.length - ids.length,
                                                    })
                                                  : t('offers.release.selected', { count: ids.length })}
                                          </span>
                                          <Button size="sm" variant="ghost" onClick={clear}>
                                              {t('common.clear')}
                                          </Button>
                                          <Button
                                              size="sm"
                                              variant="primary"
                                              disabled={ids.length === 0}
                                              onClick={() => setReleasing(ids)}
                                          >
                                              {plural('offers.release.button', ids.length)}
                                          </Button>
                                      </>
                                  );
                              }
                            : undefined
                    }
                    pagination={{
                        from: rows.from ?? 0,
                        to: rows.to ?? 0,
                        total: rows.total,
                        perPage: rows.per_page,
                        onPrevious: () => visit({ page: rows.current_page - 1 }),
                        onNext: () => visit({ page: rows.current_page + 1 }),
                    }}
                    empty={
                        <EmptyState
                            icon={<FileText className="size-6" />}
                            title={filter.q ? t('offers.noMatch') : t(`offers.empty.${filter.tab}` as TranslationKey)}
                        />
                    }
                    columns={columns}
                />
            </div>

            <Presence when={offer}>
                {(detail) => (
                    <OfferDrawer
                        offer={detail}
                        name={name}
                        onClose={() => visit({ offer: 0, page: rows.current_page }, ['offer', 'filter'])}
                    />
                )}
            </Presence>
            <Presence when={sending ? next : null}>
                {(queue) => (
                    <SendModal
                        queue={queue}
                        intake={intake.id}
                        programme={programme.programme_id}
                        name={name}
                        hours={window}
                        onClose={() => setSending(false)}
                    />
                )}
            </Presence>
            <Presence when={releasing}>
                {(ids) => <ReleaseModal ids={ids} onClose={() => setReleasing(null)} />}
            </Presence>
        </>
    );
}

ProgrammeOffers.layout = StudentsLayout;

function Fact({ label, children }: { label: string; children: ReactNode }) {
    return (
        <div className="flex items-center justify-between gap-4 px-4 py-2.5 text-sm">
            <dt className="text-text-muted">{label}</dt>
            <dd className="text-right font-medium">{children}</dd>
        </div>
    );
}

function OfferDrawer({ offer, name, onClose }: { offer: Detail; name: string; onClose: () => void }) {
    const { t } = useTranslation();
    const day = useDay();
    const when = useWhen();
    const amount = useAmount();
    const paid = offer.payment?.status === 'succeeded' ? offer.payment : null;
    const events = [
        ...offer.trail.map((e) => ({
            label: t(`offers.trail.${e.action}` as TranslationKey),
            at: e.at,
            actor: e.actor,
        })),
        { label: t('offers.trail.made'), at: offer.created_at, actor: null },
    ];

    return (
        <Drawer
            open
            width={480}
            onClose={onClose}
            title={offer.applicant}
            subtitle={offer.number ?? undefined}
            footer={
                <Button href={`/staff/students/applications/${offer.application_id}`} className="mr-auto">
                    {t('offers.openApplication')}
                </Button>
            }
        >
            <Pill className={statusTones[offer.status]}>
                {offer.status === 'lapsed' && offer.released_at
                    ? t('offers.releasedPill')
                    : t(`offers.status.${offer.status}` as TranslationKey)}
            </Pill>
            <dl className="flex flex-col divide-y divide-border rounded-lg border border-border bg-bg">
                <div className="flex items-center gap-3 px-4 py-3">
                    <FileText className="size-4 text-text-muted" aria-hidden />
                    <span className="flex flex-col">
                        <span className="text-base font-semibold">{t('offers.letter')}</span>
                        <span className="font-mono text-xs text-text-muted">{offer.reference ?? '—'}</span>
                    </span>
                </div>
                <Fact label={t('offers.columns.programme')}>
                    {offer.rank > 0 && offer.rank <= 3
                        ? t('offers.programmeChoice', {
                              programme: name,
                              choice: t(`apply.decision.rank.${offer.rank}` as TranslationKey),
                          })
                        : name}
                </Fact>
                {offer.sent_at && <Fact label={t('offers.issued')}>{day(offer.sent_at)}</Fact>}
                <Fact label={t('offers.columns.acceptBy')}>{when(offer.expires_at)}</Fact>
                {offer.code && (
                    <Fact label={t('offers.code')}>
                        <span className="font-mono">{offer.code}</span>
                    </Fact>
                )}
                {offer.decline_reason && <Fact label={t('offers.columns.reason')}>{offer.decline_reason}</Fact>}
            </dl>
            {paid && (
                <dl className="flex flex-col divide-y divide-border rounded-lg border border-border bg-bg">
                    <div className="flex items-start justify-between gap-3 px-4 py-3">
                        <span className="flex flex-col">
                            <span className="text-xs font-semibold tracking-wide text-text-subtle uppercase">
                                {t('apply.offer.fees.acceptance')}
                            </span>
                            <span className="text-lg font-semibold tabular-nums">{amount(paid.amount)} XAF</span>
                        </span>
                        <Pill className="bg-leaf-50 text-leaf-700">{t('apply.offer.paid')}</Pill>
                    </div>
                    <Fact label={t('apply.offer.receipt')}>
                        <span className="font-mono">{paid.number}</span>
                    </Fact>
                    {paid.reference && (
                        <Fact label={t('apply.offer.transaction', { channel: t(channelNames[paid.channel]) })}>
                            <span className="font-mono">{paid.reference}</span>
                        </Fact>
                    )}
                    <Fact label={t('apply.offer.paidFrom')}>
                        {[formatPhone(paid.phone), paid.paid_at && when(paid.paid_at)].filter(Boolean).join(' · ')}
                    </Fact>
                </dl>
            )}
            <section className="flex flex-col gap-2">
                <h3 className="text-xs font-semibold tracking-wide text-text-subtle uppercase">
                    {t('offers.timeline')}
                </h3>
                <ol className="flex flex-col gap-2.5">
                    {events.map((e, i) => (
                        <li key={`${e.at}-${i}`} className="flex items-start gap-3 text-sm">
                            <span
                                className={cn(
                                    'mt-1.5 size-2 shrink-0 rounded-full',
                                    i === 0 ? 'bg-cobalt-600' : 'bg-sand-400',
                                )}
                                aria-hidden
                            />
                            <span className="grow">
                                {e.label}
                                {e.actor && <span className="text-text-muted"> · {e.actor}</span>}
                            </span>
                            <span className="shrink-0 text-text-muted">{when(e.at)}</span>
                        </li>
                    ))}
                </ol>
            </section>
        </Drawer>
    );
}

function ReleaseModal({ ids, onClose }: { ids: number[]; onClose: () => void }) {
    const { t } = useTranslation();
    const plural = usePlural();
    const [sending, setSending] = useState(false);
    const errors = usePage().props.errors as Record<string, string>;

    return (
        <Modal
            open
            onClose={onClose}
            title={plural('offers.release.title', ids.length)}
            actions={
                <>
                    <Button onClick={onClose}>{t('common.cancel')}</Button>
                    <Button
                        variant="primary"
                        loading={sending}
                        onClick={() =>
                            router.post(
                                '/staff/students/offers/releases',
                                { offers: ids },
                                {
                                    preserveScroll: true,
                                    onStart: () => setSending(true),
                                    onFinish: () => setSending(false),
                                    onSuccess: onClose,
                                },
                            )
                        }
                    >
                        {plural('offers.release.confirm', ids.length)}
                    </Button>
                </>
            }
        >
            <p className="text-base">{t('offers.release.lead')}</p>
            <p className="rounded-md bg-amber-50 px-4 py-3 text-sm text-amber-800">{t('offers.release.warning')}</p>
            {errors.offers && <p className="text-sm text-red-700">{errors.offers}</p>}
        </Modal>
    );
}

function SendModal({
    queue,
    intake,
    programme,
    name,
    hours,
    onClose,
}: {
    queue: WaitingRow[];
    intake: number;
    programme: number;
    name: string;
    hours: number;
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const plural = usePlural();
    const when = useWhen();
    const [sending, setSending] = useState(false);
    const [until] = useState(() => new Date(Date.now() + hours * 3_600_000).toISOString());
    const errors = usePage().props.errors as Record<string, string>;

    return (
        <Modal
            open
            width={520}
            onClose={onClose}
            title={plural('offers.waitlist.title', queue.length)}
            subtitle={t('offers.waitlist.subtitle', { programme: name })}
            actions={
                <>
                    <Button onClick={onClose}>{t('common.cancel')}</Button>
                    <Button
                        variant="primary"
                        loading={sending}
                        onClick={() =>
                            router.post(
                                `/staff/students/offers/${programme}/waitlist-offers`,
                                { intake, count: queue.length },
                                {
                                    preserveScroll: true,
                                    onStart: () => setSending(true),
                                    onFinish: () => setSending(false),
                                    onSuccess: onClose,
                                },
                            )
                        }
                    >
                        {plural('offers.waitlist.send', queue.length)}
                    </Button>
                </>
            }
        >
            <ol className="flex flex-col divide-y divide-border rounded-lg border border-border bg-bg">
                {queue.map((w) => (
                    <li key={w.application_id} className="flex items-center gap-3 px-4 py-2.5">
                        <Applicant name={w.applicant} number={w.number} />
                    </li>
                ))}
            </ol>
            <div className="flex items-center justify-between gap-4 rounded-lg border border-border bg-bg px-4 py-3">
                <span className="flex flex-col">
                    <span className="text-xs font-semibold tracking-wide text-text-subtle uppercase">
                        {t('offers.waitlist.timeToAccept')}
                    </span>
                    <span className="text-base font-semibold">
                        {t('offers.waitlist.window', { hours, when: when(until) })}
                    </span>
                </span>
            </div>
            <p className="text-sm text-text-muted">{t('offers.waitlist.notice')}</p>
            {errors.count && <p className="text-sm text-red-700">{errors.count}</p>}
        </Modal>
    );
}
