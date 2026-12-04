import { Head, router, usePage } from '@inertiajs/react';
import { CircleArrowDown, CircleCheck, ExternalLink } from 'lucide-react';
import { useState } from 'react';

import { Avatar } from '@/components/Avatar';
import { Button } from '@/components/Button';
import { Drawer, Presence } from '@/components/Drawer';
import { useAmount, useDay } from '@/components/Fees';
import { Field, TextArea } from '@/components/Field';
import { PageHeader } from '@/components/PageHeader';
import { type Slip, SlipBadge, type SlipStatus, useWhen } from '@/components/Payments';
import { RecordsTable } from '@/components/RecordsTable';
import { MoneyLayout } from '@/layouts/StaffLayout';
import { useTranslation } from '@/lib/i18n';

interface Row extends Slip {
    url: string;
    user: { id: number; name: string; email: string };
}

interface Props {
    slips: Row[];
    canReview: boolean;
}

type Tab = 'pending' | 'confirmed' | 'rejected' | 'all';

export default function Payments({ slips, canReview }: Props) {
    const { t } = useTranslation();
    const amount = useAmount();
    const day = useDay();
    const when = useWhen();
    const page = usePage();
    const [tab, setTab] = useState<Tab>('pending');
    const [open, setOpen] = useState<number | null>(null);
    const count = (status: SlipStatus) => slips.filter((slip) => slip.status === status).length;
    const shown = tab === 'all' ? slips : slips.filter((slip) => slip.status === tab);
    const current = slips.find((slip) => slip.id === open);

    return (
        <>
            <Head title={t('payments.staff.title')} />
            <div className="mx-auto flex w-full max-w-page flex-col gap-5">
                <PageHeader
                    crumbs={[{ label: t('staff.moneyPanel.title') }, { label: t('payments.staff.title') }]}
                    moduleIcon={<CircleArrowDown className="size-3.5" />}
                    title={t('payments.staff.title')}
                    lead={t('payments.staff.lead')}
                />

                {page.flash.status === 'slip.confirm' && <Notice>{t('payments.staff.confirmedNotice')}</Notice>}
                {page.flash.status === 'slip.reject' && <Notice>{t('payments.staff.rejectedNotice')}</Notice>}

                <RecordsTable
                    key={tab}
                    rows={shown}
                    rowKey={(row) => row.id}
                    onRowClick={(row) => setOpen(row.id)}
                    tabs={{
                        active: tab,
                        onChange: (key) => setTab(key as Tab),
                        segments: [
                            {
                                key: 'pending',
                                label: t('payments.staff.needsReview'),
                                count: count('pending'),
                                tone: 'primary',
                            },
                            { key: 'confirmed', label: t('payments.staff.confirmed'), count: count('confirmed') },
                            { key: 'rejected', label: t('payments.staff.rejected'), count: count('rejected') },
                            { key: 'all', label: t('payments.staff.all'), count: slips.length },
                        ],
                    }}
                    summary={
                        shown.length === 1
                            ? t('payments.staff.oneSlip')
                            : t('payments.staff.summary', { count: shown.length })
                    }
                    empty={<p className="px-5 py-10 text-center text-text-muted">{t('payments.staff.empty')}</p>}
                    columns={[
                        {
                            key: 'sent',
                            header: t('payments.staff.sent'),
                            width: '140px',
                            cell: (row) => (
                                <span className="text-text-muted whitespace-nowrap">{when(row.created_at)}</span>
                            ),
                        },
                        {
                            key: 'student',
                            header: t('payments.staff.student'),
                            cell: (row) => (
                                <span className="flex items-center gap-2.5">
                                    <Avatar name={row.user.name} size={28} />
                                    <span className="flex min-w-0 flex-col">
                                        <span className="truncate font-semibold">{row.user.name}</span>
                                        <span className="truncate text-sm text-text-muted">
                                            {row.payment.purpose ?? t('payments.partPayment')}
                                        </span>
                                    </span>
                                </span>
                            ),
                        },
                        {
                            key: 'bank',
                            header: t('payments.staff.bank'),
                            cell: (row) => (
                                <span className="flex flex-col">
                                    <span>{row.bank}</span>
                                    <span className="font-mono text-sm text-text-muted">{row.slip_number}</span>
                                </span>
                            ),
                        },
                        {
                            key: 'paid_on',
                            header: t('payments.staff.paidOn'),
                            width: '120px',
                            cell: (row) => <span className="whitespace-nowrap">{day(row.paid_on)}</span>,
                        },
                        {
                            key: 'amount',
                            header: t('payments.staff.amount'),
                            align: 'end',
                            width: '140px',
                            cell: (row) => (
                                <span className="font-semibold whitespace-nowrap tabular-nums">
                                    {amount(row.payment.amount)} XAF
                                </span>
                            ),
                        },
                        {
                            key: 'status',
                            header: t('payments.staff.status'),
                            width: '170px',
                            cell: (row) => <SlipBadge status={row.status} />,
                        },
                    ]}
                />
            </div>

            <Presence when={current}>
                {(slip) => (
                    <SlipDrawer
                        slip={slip}
                        open={Boolean(current)}
                        canReview={canReview}
                        onClose={() => setOpen(null)}
                    />
                )}
            </Presence>
        </>
    );
}

function SlipDrawer({
    slip,
    open,
    canReview,
    onClose,
}: {
    slip: Row;
    open: boolean;
    canReview: boolean;
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const amount = useAmount();
    const day = useDay();
    const when = useWhen();
    const errors = usePage().props.errors as Record<string, string>;
    const [rejecting, setRejecting] = useState(false);
    const [reason, setReason] = useState('');
    const [sending, setSending] = useState(false);
    const pending = slip.status === 'pending';
    const image = slip.stored_file.mime_type.startsWith('image/');
    const decide = (decision: 'confirm' | 'reject') =>
        router.post(
            `/staff/money/slips/${slip.id}/decision`,
            { decision, reason },
            {
                preserveScroll: true,
                onStart: () => setSending(true),
                onFinish: () => setSending(false),
                onSuccess: onClose,
            },
        );

    return (
        <Drawer
            open={open}
            onClose={onClose}
            width={480}
            title={slip.user.name}
            subtitle={`${slip.bank} · ${slip.slip_number}`}
            footer={
                canReview && pending ? (
                    rejecting ? (
                        <>
                            <Button onClick={() => setRejecting(false)}>{t('common.cancel')}</Button>
                            <Button
                                variant="danger"
                                disabled={!reason.trim() || sending}
                                onClick={() => decide('reject')}
                            >
                                {t('payments.staff.reject')}
                            </Button>
                        </>
                    ) : (
                        <>
                            <Button onClick={() => setRejecting(true)}>{t('payments.staff.reject')}</Button>
                            <Button variant="primary" loading={sending} onClick={() => decide('confirm')}>
                                {t('payments.staff.confirm')}
                            </Button>
                        </>
                    )
                ) : undefined
            }
        >
            <div className="flex flex-col gap-5">
                <div className="flex items-center justify-between">
                    <SlipBadge status={slip.status} />
                    <span className="font-display text-xl font-semibold tabular-nums">
                        {amount(slip.payment.amount)} XAF
                    </span>
                </div>

                <a
                    href={slip.url}
                    target="_blank"
                    rel="noreferrer"
                    className="group block overflow-hidden rounded-lg border border-border bg-sand-25"
                >
                    {image ? (
                        <img
                            src={slip.url}
                            alt={slip.stored_file.original_name}
                            className="max-h-80 w-full object-contain"
                        />
                    ) : (
                        <iframe src={slip.url} title={slip.stored_file.original_name} className="h-80 w-full" />
                    )}
                    <span className="flex items-center gap-1.5 border-t border-border px-3 py-2 text-sm font-semibold text-cobalt-700 group-hover:underline">
                        <ExternalLink className="size-3.5" aria-hidden />
                        {t('payments.staff.openFile')}
                    </span>
                </a>

                <dl className="flex flex-col text-base">
                    {[
                        [t('payments.bank'), slip.bank],
                        [t('payments.slipNumber'), <span className="font-mono">{slip.slip_number}</span>],
                        [t('payments.paidOn'), day(slip.paid_on)],
                        [t('payments.staff.for'), slip.payment.purpose ?? t('payments.partPayment')],
                        [t('payments.staff.reference'), <span className="font-mono">{slip.payment.number}</span>],
                        [t('payments.staff.sent'), when(slip.created_at)],
                    ].map(([label, value], index) => (
                        <div key={index} className="flex justify-between gap-4 border-t border-sand-100 py-2.5">
                            <dt className="text-text-muted">{label}</dt>
                            <dd className="text-right font-medium">{value}</dd>
                        </div>
                    ))}
                </dl>

                {slip.reviewed_at && (
                    <p className="text-sm text-text-muted">
                        {t('payments.staff.reviewedBy', {
                            status: t(
                                slip.status === 'confirmed' ? 'payments.confirmedBadge' : 'payments.rejectedBadge',
                            ),
                            name: slip.reviewed_by?.name ?? '',
                            when: when(slip.reviewed_at),
                        })}
                        {slip.reject_reason && ` — “${slip.reject_reason}”`}
                    </p>
                )}

                {rejecting && (
                    <Field
                        label={t('payments.staff.rejectReason')}
                        hint={t('payments.staff.rejectHint')}
                        error={errors.reason}
                    >
                        {(field) => (
                            <TextArea
                                id={field.id}
                                autoFocus
                                maxLength={500}
                                value={reason}
                                onChange={(event) => setReason(event.target.value)}
                            />
                        )}
                    </Field>
                )}
            </div>
        </Drawer>
    );
}

function Notice({ children }: { children: React.ReactNode }) {
    return (
        <p role="status" className="flex items-center gap-2 rounded-md bg-leaf-50 px-4 py-3 text-base text-leaf-700">
            <CircleCheck className="size-4" aria-hidden />
            {children}
        </p>
    );
}

Payments.layout = MoneyLayout;
