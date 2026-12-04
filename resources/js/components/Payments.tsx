import { router, usePage } from '@inertiajs/react';
import { CircleCheck, CircleX, Smartphone } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';

import { Button } from '@/components/Button';
import { useAmount } from '@/components/Fees';
import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

export type RowState = 'paid' | 'overdue' | 'due' | 'upcoming';

export interface Line {
    id: number;
    label: string;
    note: string | null;
    kind: 'charge' | 'discount' | 'penalty';
    scholarship_award_id: number | null;
    amount: number;
}

export interface Row {
    invoice_id: number;
    label: string;
    due_on: string;
    charged: number;
    amount: number;
    paid: number;
    left: number;
    state: RowState;
    discounts: Line[];
    penalties: Line[];
}

export type Channel = 'mtn_momo' | 'orange_money' | 'bank' | 'cash';

export interface Payment {
    id: number;
    number: string;
    amount: number;
    channel: Channel;
    reference: string | null;
    status: 'pending' | 'succeeded' | 'failed' | 'expired';
    phone: string | null;
    purpose: string | null;
    failure_reason: string | null;
    paid_at: string | null;
    created_at: string;
    updated_at: string;
}

export type HoldBlock = 'registration' | 'results' | 'transcripts' | 'exams' | 'halls';

export interface Hold {
    id: number;
    kind: 'financial' | 'academic';
    reason: string;
    blocks: HoldBlock[];
    placed_at: string;
}

export interface Statement {
    invoices: Array<{ id: number; number: string; level: number | null; programme?: { name: string } }> | null;
    rows: Row[];
    total: number;
    discounts: number;
    paid: number;
    left: number;
    due_now: number;
    receipts: Payment[];
}

export const channelNames: Record<Channel, TranslationKey> = {
    mtn_momo: 'student.fees.channels.mtn_momo',
    orange_money: 'student.fees.channels.orange_money',
    bank: 'student.fees.channels.bank',
    cash: 'student.fees.channels.cash',
};

/** Matches payments.Expiry on the server. */
export const promptMinutes = 5;

export function useWhen() {
    const { locale } = useTranslation();

    return (at: string) =>
        new Date(at).toLocaleString(locale === 'fr' ? 'fr-FR' : 'en-GB', {
            day: 'numeric',
            month: 'short',
            hour: '2-digit',
            minute: '2-digit',
        });
}

/**
 * Follows a payment named in the page's query: while it waits for the phone,
 * the statement is reloaded every two seconds, which asks the provider again.
 */
export function PaymentModal({
    payment,
    statement,
    lifted,
}: {
    payment: Payment;
    statement: Statement;
    lifted: Hold[];
}) {
    const pending = payment.status === 'pending';
    const dialog = useRef<HTMLDialogElement>(null);

    useEffect(() => {
        if (!dialog.current?.open) dialog.current?.showModal();
    }, []);

    useEffect(() => {
        if (!pending) return;
        const timer = window.setInterval(
            () => router.reload({ only: ['payment', 'statement', 'holds', 'lifted'] }),
            2000,
        );

        return () => window.clearInterval(timer);
    }, [pending]);

    const close = () => router.visit('/student/fees', { replace: true, preserveScroll: true });

    return (
        <dialog
            ref={dialog}
            aria-label={payment.status}
            onCancel={(event) => {
                event.preventDefault();
                if (!pending) close();
            }}
            className="frost m-auto w-[400px] max-w-[calc(100vw-32px)] rounded-2xl p-6 text-text shadow-modal"
        >
            <div className="flex flex-col items-center gap-4 text-center">
                {pending ? (
                    <Waiting payment={payment} />
                ) : payment.status === 'succeeded' ? (
                    <Paid payment={payment} statement={statement} lifted={lifted} onClose={close} />
                ) : (
                    <Failed payment={payment} onClose={close} />
                )}
            </div>
        </dialog>
    );
}

/** +237677412290 as people read it: +237 6 77 41 22 90. */
export function formatPhone(phone: string | null) {
    const match = phone?.match(/^\+237(\d)(\d{2})(\d{2})(\d{2})(\d{2})$/);

    return match ? `+237 ${match.slice(1).join(' ')}` : (phone ?? '');
}

function Badge({ tone, children }: { tone: 'cobalt' | 'leaf' | 'red'; children: React.ReactNode }) {
    return (
        <span
            aria-hidden
            className={cn(
                'flex size-20 items-center justify-center rounded-full',
                tone === 'cobalt' && 'bg-cobalt-50',
                tone === 'leaf' && 'bg-leaf-50',
                tone === 'red' && 'bg-red-50',
            )}
        >
            <span
                className={cn(
                    'flex size-14 items-center justify-center rounded-2xl text-white',
                    tone === 'cobalt' && 'surface-primary shadow-primary',
                    tone === 'leaf' && 'bg-leaf-500',
                    tone === 'red' && 'bg-red-600',
                )}
            >
                {children}
            </span>
        </span>
    );
}

function Facts({ rows }: { rows: Array<[string, React.ReactNode]> }) {
    return (
        <dl className="w-full rounded-xl border border-border bg-bg text-sm">
            {rows.map(([label, value]) => (
                <div
                    key={label}
                    className="flex justify-between gap-4 border-b border-sand-100 px-4 py-3 last:border-b-0"
                >
                    <dt className="text-text-muted">{label}</dt>
                    <dd className="text-right font-medium">{value}</dd>
                </div>
            ))}
        </dl>
    );
}

function Waiting({ payment }: { payment: Payment }) {
    const { t } = useTranslation();
    const amount = useAmount();
    const university = usePage().props.institution.name;
    const deadline = new Date(payment.created_at).getTime() + promptMinutes * 60_000;
    const [now, setNow] = useState(() => Date.now());
    const [cancelling, setCancelling] = useState(false);

    useEffect(() => {
        const timer = window.setInterval(() => setNow(Date.now()), 1000);

        return () => window.clearInterval(timer);
    }, []);

    const left = Math.max(0, Math.round((deadline - now) / 1000));
    const clock = `${Math.floor(left / 60)}:${String(left % 60).padStart(2, '0')}`;

    return (
        <>
            <Badge tone="cobalt">
                <Smartphone className="size-6" />
            </Badge>
            <div className="flex flex-col gap-1">
                <h2 className="font-display text-xl font-semibold">{t('payments.checkPhone')}</h2>
                <p className="text-base text-text-muted">
                    {t('payments.promptSent', {
                        channel: t(channelNames[payment.channel]),
                        phone: formatPhone(payment.phone),
                        amount: amount(payment.amount),
                        university: String(university),
                    })}
                </p>
            </div>
            <span
                role="status"
                className="flex items-center gap-2 rounded-full bg-bg px-3 py-1 text-sm font-semibold shadow-raised"
            >
                <span className="size-2 animate-pulse rounded-full bg-cobalt-600" aria-hidden />
                {t('payments.waiting', { time: clock })}
            </span>
            <Facts
                rows={[
                    [t('payments.for'), payment.purpose ?? t('payments.partPayment')],
                    [t('payments.reference'), <span className="font-mono">{payment.reference ?? '—'}</span>],
                ]}
            />
            <p className="text-sm text-text-muted">{t('payments.noPrompt')}</p>
            <Button
                variant="ghost"
                className="text-red-700 hover:bg-red-50"
                disabled={cancelling}
                onClick={() =>
                    router.delete(`/student/fees/payments/${payment.id}`, {
                        onStart: () => setCancelling(true),
                        onFinish: () => setCancelling(false),
                    })
                }
            >
                {t('payments.cancel')}
            </Button>
        </>
    );
}

function Paid({
    payment,
    statement,
    lifted,
    onClose,
}: {
    payment: Payment;
    statement: Statement;
    lifted: Hold[];
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const amount = useAmount();
    const when = useWhen();
    const blocks = lifted.flatMap((hold) => hold.blocks);

    return (
        <>
            <Badge tone="leaf">
                <CircleCheck className="size-6" />
            </Badge>
            <div className="flex flex-col gap-1">
                <h2 className="font-display text-xl font-semibold">
                    {t('payments.paidTitle', { amount: amount(payment.amount) })}
                </h2>
                {blocks.length > 0 && (
                    <p className="text-base font-medium text-leaf-700">
                        {t('payments.holdLifted', { what: t(`student.fees.holdWhat.${blocks[0]}`) })}
                    </p>
                )}
            </div>
            <Facts
                rows={[
                    [t('payments.confirmed'), payment.paid_at ? when(payment.paid_at) : '—'],
                    [t('payments.receipt'), <span className="font-mono">{payment.number}</span>],
                    [t('payments.paidWith'), `${t(channelNames[payment.channel])} · ${formatPhone(payment.phone)}`],
                    [t('payments.leftThisYear'), `${amount(statement.left)} XAF`],
                ]}
            />
            <Button variant="primary" size="lg" className="w-full" onClick={onClose}>
                {t('payments.done')}
            </Button>
        </>
    );
}

function Failed({ payment, onClose }: { payment: Payment; onClose: () => void }) {
    const { t } = useTranslation();
    const amount = useAmount();
    const when = useWhen();

    return (
        <>
            <Badge tone="red">
                <CircleX className="size-6" />
            </Badge>
            <div className="flex flex-col gap-1">
                <h2 className="font-display text-xl font-semibold">{t('payments.failedTitle')}</h2>
                {payment.failure_reason && <p className="text-base text-text-muted">{payment.failure_reason}</p>}
            </div>
            <Facts
                rows={[
                    [t('payments.failed'), when(payment.updated_at)],
                    [t('payments.for'), payment.purpose ?? t('payments.partPayment')],
                    [t('payments.youPay'), `${amount(payment.amount)} XAF`],
                ]}
            />
            <div className="flex w-full flex-col gap-2">
                <Button variant="primary" size="lg" href="/student/fees/pay">
                    {t('payments.tryAgain')}
                </Button>
                <Button variant="ghost" href="/student/fees/slips/create">
                    {t('payments.payAtBank')}
                </Button>
                <Button variant="ghost" onClick={onClose}>
                    {t('payments.close')}
                </Button>
            </div>
        </>
    );
}

export type SlipStatus = 'pending' | 'confirmed' | 'rejected' | 'withdrawn';

export interface Slip {
    id: number;
    bank: string;
    slip_number: string;
    paid_on: string;
    status: SlipStatus;
    reject_reason: string | null;
    reviewed_at: string | null;
    created_at: string;
    stored_file_id: number;
    payment: Payment;
    stored_file: { id: number; original_name: string; mime_type: string };
    reviewed_by?: { id: number; name: string };
}

export const slipBadges: Record<SlipStatus, { label: TranslationKey; className: string; dot: string }> = {
    pending: { label: 'payments.pendingConfirmation', className: 'bg-amber-50 text-amber-700', dot: 'bg-amber-500' },
    confirmed: { label: 'payments.confirmedBadge', className: 'bg-leaf-50 text-leaf-700', dot: 'bg-leaf-500' },
    rejected: { label: 'payments.rejectedBadge', className: 'bg-red-50 text-red-700', dot: 'bg-red-600' },
    withdrawn: { label: 'payments.withdrawnBadge', className: 'bg-sand-100 text-text-muted', dot: 'bg-sand-500' },
};

export function SlipBadge({ status }: { status: SlipStatus }) {
    const { t } = useTranslation();
    const badge = slipBadges[status];

    return (
        <span
            className={cn(
                'inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-semibold whitespace-nowrap',
                badge.className,
            )}
        >
            <span className={cn('size-1.5 rounded-full', badge.dot)} aria-hidden />
            {t(badge.label)}
        </span>
    );
}
