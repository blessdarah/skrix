import { Head } from '@inertiajs/react';
import { Check, CircleAlert, Receipt, Star, Upload, Wallet } from 'lucide-react';

import { Button } from '@/components/Button';
import { EmptyState } from '@/components/EmptyState';
import { useAmount, useDay } from '@/components/Fees';
import { StudentLayout } from '@/layouts/StudentLayout';
import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

type RowState = 'paid' | 'overdue' | 'due' | 'upcoming';

interface Line {
    id: number;
    label: string;
    note: string | null;
    kind: 'charge' | 'discount' | 'penalty';
    scholarship_award_id: number | null;
    amount: number;
}

interface Row {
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

interface Payment {
    id: number;
    number: string;
    amount: number;
    channel: 'mtn_momo' | 'orange_money' | 'bank' | 'cash';
    paid_at: string;
}

type HoldBlock = 'registration' | 'results' | 'transcripts' | 'exams' | 'halls';

interface Hold {
    id: number;
    kind: 'financial' | 'academic';
    reason: string;
    blocks: HoldBlock[];
    placed_at: string;
}

interface Props {
    year: { id: number; name: string } | null;
    holds: Hold[] | null;
    statement: {
        invoices: Array<{ id: number; number: string; level: number | null; programme?: { name: string } }> | null;
        rows: Row[];
        total: number;
        discounts: number;
        paid: number;
        left: number;
        due_now: number;
        receipts: Payment[];
    };
}

const states: Record<RowState, { label: TranslationKey; pill: string; dot: string }> = {
    paid: { label: 'student.fees.paid', pill: 'bg-leaf-50 text-leaf-700', dot: 'bg-leaf-500' },
    overdue: { label: 'student.fees.overdue', pill: 'bg-bg text-red-700', dot: 'bg-red-600' },
    due: { label: 'student.fees.dueToday', pill: 'bg-amber-50 text-amber-700', dot: 'bg-amber-500' },
    upcoming: { label: 'student.fees.upcoming', pill: 'bg-sand-100 text-text-muted', dot: 'bg-sand-500' },
};

const channels: Record<Payment['channel'], TranslationKey> = {
    mtn_momo: 'student.fees.channels.mtn_momo',
    orange_money: 'student.fees.channels.orange_money',
    bank: 'student.fees.channels.bank',
    cash: 'student.fees.channels.cash',
};

export default function Fees({ year, statement, holds }: Props) {
    const { t } = useTranslation();
    const amount = useAmount();
    const day = useDay();
    const invoice = statement.invoices?.[0];
    const overdue = statement.rows.find((row) => row.state === 'overdue');
    const feeHold = holds?.find((hold) => hold.kind === 'financial');
    const held = feeHold && feeHold.blocks.map((block) => t(`student.fees.holdWhat.${block}`)).join(', ');
    const discounts = bursaries(statement.rows.flatMap((row) => row.discounts.map((line) => ({ line, row }))));
    const yearTotal = statement.total - statement.discounts;
    const paidShare = yearTotal > 0 ? (statement.paid / yearTotal) * 100 : 0;
    const discountShare = yearTotal > 0 ? (statement.discounts / (yearTotal + statement.discounts)) * 100 : 0;
    const weekday = (iso: string) =>
        `${new Date(`${iso.slice(0, 10)}T00:00:00`).toLocaleDateString(undefined, { weekday: 'short' })} ${day(iso, false)}`;

    return (
        <>
            <Head title={t('student.fees.title')} />
            <div className="flex flex-col gap-6">
                <header className="flex flex-col gap-1">
                    <p className="text-sm text-text-muted">
                        {[
                            t('student.nav.fees'),
                            year?.name,
                            invoice?.programme?.name,
                            invoice?.level && t('student.fees.level', { level: invoice.level }),
                        ]
                            .filter(Boolean)
                            .join(' · ')}
                    </p>
                    <h1 className="font-display text-xl font-semibold tracking-tight">{t('student.fees.title')}</h1>
                    <p className="text-base text-text-muted">
                        {statement.rows.length === 0
                            ? t('student.fees.noInvoiceLead')
                            : overdue && held
                              ? t('student.fees.overdueHoldLead', { label: overdue.label, what: held })
                              : overdue
                                ? t('student.fees.overdueLead', { label: overdue.label })
                                : statement.left === 0
                                  ? t('student.fees.allPaidLead')
                                  : t('student.fees.onTrackLead')}
                    </p>
                </header>

                {statement.rows.length === 0 ? (
                    <section className="rounded-xl border border-border bg-bg">
                        <EmptyState icon={<Wallet className="size-6" />} title={t('student.fees.noInvoice')}>
                            {t('student.fees.noInvoiceHint')}
                        </EmptyState>
                    </section>
                ) : (
                    <div className="grid gap-5 lg:grid-cols-[minmax(0,1fr)_380px]">
                        <aside className="flex flex-col gap-4 lg:order-2">
                            <section className="rounded-xl border border-border bg-bg p-5 shadow-raised">
                                <div className="flex flex-wrap items-center justify-between gap-2">
                                    <p className="text-sm text-text-muted">
                                        {statement.due_now > 0 ? t('student.fees.dueNow') : t('student.fees.leftToPay')}
                                    </p>
                                    {held && (
                                        <span className="inline-flex items-center gap-1.5 rounded-full bg-red-50 px-2.5 py-0.5 text-xs font-semibold text-red-700">
                                            <span className="size-1.5 rounded-full bg-red-600" aria-hidden />
                                            {t('student.fees.onHold', {
                                                what: t(`student.fees.holdWhat.${feeHold.blocks[0]}`),
                                            })}
                                        </span>
                                    )}
                                </div>
                                <p
                                    className={cn(
                                        'mt-0.5 font-display text-2xl font-semibold tracking-tight tabular-nums',
                                        statement.due_now > 0 ? 'text-red-700' : 'text-text',
                                    )}
                                >
                                    {amount(statement.due_now > 0 ? statement.due_now : statement.left)}{' '}
                                    <span className="text-base font-normal text-text-muted">XAF</span>
                                </p>
                                <div className="mt-4 flex h-1.5 overflow-hidden rounded-full bg-sand-100" aria-hidden>
                                    <span className="bg-leaf-500" style={{ width: `${paidShare}%` }} />
                                    <span className="bg-cat-lilac-text/60" style={{ width: `${discountShare}%` }} />
                                </div>
                                <p className="mt-2 flex justify-between text-sm text-text-muted">
                                    <span>
                                        {t('student.fees.paidSoFar', { amount: amount(statement.paid) })}
                                        {statement.discounts > 0 &&
                                            ` · ${t('student.fees.bursary', { amount: amount(statement.discounts) })}`}
                                    </span>
                                    <span>{t('student.fees.yearTotal', { amount: amount(statement.total) })}</span>
                                </p>
                                <div className="mt-4 flex gap-2">
                                    <Button variant="primary" size="lg" className="grow" disabled>
                                        {statement.left > 0
                                            ? t('student.fees.pay', {
                                                  amount: amount(
                                                      statement.due_now > 0 ? statement.due_now : statement.left,
                                                  ),
                                              })
                                            : t('student.fees.nothingToPay')}
                                    </Button>
                                    <Button size="lg" disabled aria-label={t('student.fees.uploadSlip')}>
                                        <Upload className="size-4" aria-hidden />
                                    </Button>
                                </div>
                                <p className="mt-2.5 text-center text-xs text-text-subtle">
                                    {t('student.fees.payingSoon')}
                                </p>
                            </section>

                            {discounts.map((bursary) => (
                                <section
                                    key={bursary.key}
                                    className="flex gap-3 rounded-xl border border-border bg-bg p-4"
                                >
                                    <span className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-cat-lilac-bg text-cat-lilac-text">
                                        <Star className="size-4" aria-hidden />
                                    </span>
                                    <span className="flex flex-col gap-0.5">
                                        <span className="text-md font-semibold">
                                            {bursary.label}{' '}
                                            <span className="text-cat-lilac-text">{amount(bursary.amount)}</span>
                                        </span>
                                        <span className="text-sm text-text-muted">
                                            {[
                                                bursary.note,
                                                t('student.fees.appliedTo', { label: bursary.rows.join(', ') }),
                                            ]
                                                .filter(Boolean)
                                                .join(' · ')}
                                        </span>
                                    </span>
                                </section>
                            ))}
                        </aside>

                        <div className="flex flex-col gap-5 lg:order-1">
                            <section className="overflow-hidden rounded-xl border border-border bg-bg">
                                <header className="flex flex-wrap items-center justify-between gap-x-4 gap-y-0.5 border-b border-border px-5 py-4">
                                    <h2 className="text-md font-semibold whitespace-nowrap">
                                        {t('student.fees.instalments', { year: year?.name ?? '' })}
                                    </h2>
                                    <span className="text-sm text-text-muted">
                                        {t('student.fees.leftToPayAmount', { amount: amount(statement.left) })}
                                    </span>
                                </header>
                                <div className="hidden grid-cols-[minmax(0,1fr)_140px_150px_110px] gap-4 border-b border-border px-5 py-2.5 text-xs font-semibold tracking-caps text-text-muted uppercase md:grid">
                                    <span>{t('student.fees.item')}</span>
                                    <span>{t('student.fees.due')}</span>
                                    <span>{t('student.fees.status')}</span>
                                    <span className="text-right">{t('student.fees.amountXaf')}</span>
                                </div>
                                <ol>
                                    {statement.rows.map((row, index) => (
                                        <li
                                            key={`${row.invoice_id}-${index}`}
                                            className={cn(
                                                'grid grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-x-3 gap-y-0.5 border-b border-sand-100 px-5 py-3.5 last:border-b-0 md:grid-cols-[minmax(0,1fr)_140px_150px_110px] md:gap-4',
                                                row.state === 'overdue' &&
                                                    'bg-red-50 shadow-[inset_3px_0_0_var(--color-red-600)]',
                                            )}
                                        >
                                            <StateIcon state={row.state} />
                                            <span className="flex min-w-0 flex-col">
                                                <span className="font-semibold">{row.label}</span>
                                                {bursaries(row.discounts.map((line) => ({ line, row }))).length > 0 && (
                                                    <span className="text-sm text-cat-lilac-text">
                                                        {amount(row.charged)} −{' '}
                                                        {bursaries(row.discounts.map((line) => ({ line, row })))
                                                            .map((d) => `${amount(-d.amount)} ${d.label}`)
                                                            .join(', ')}
                                                    </span>
                                                )}
                                                <span
                                                    className={cn(
                                                        'text-sm md:hidden',
                                                        row.state === 'overdue' ? 'text-red-700' : 'text-text-muted',
                                                    )}
                                                >
                                                    {t(states[row.state].label)} · {weekday(row.due_on)}
                                                </span>
                                            </span>
                                            <span
                                                className={cn(
                                                    'hidden md:block',
                                                    row.state === 'overdue' && 'font-semibold text-red-700',
                                                )}
                                            >
                                                {weekday(row.due_on)}
                                            </span>
                                            <span className="hidden md:block">
                                                <span
                                                    className={cn(
                                                        'inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-semibold whitespace-nowrap',
                                                        states[row.state].pill,
                                                    )}
                                                >
                                                    <span
                                                        className={cn('size-1.5 rounded-full', states[row.state].dot)}
                                                    />
                                                    {row.state === 'overdue' && feeHold
                                                        ? t('student.fees.overdueHold')
                                                        : t(states[row.state].label)}
                                                    {row.state !== 'paid' &&
                                                        row.paid > 0 &&
                                                        !(row.state === 'overdue' && feeHold) &&
                                                        ` · ${t('student.fees.partly')}`}
                                                </span>
                                            </span>
                                            <span
                                                className={cn(
                                                    'text-right text-md tabular-nums',
                                                    row.state === 'overdue' && 'font-semibold text-red-700',
                                                )}
                                            >
                                                {amount(row.state === 'paid' ? row.amount : row.left)}
                                            </span>
                                        </li>
                                    ))}
                                </ol>
                            </section>

                            <section className="overflow-hidden rounded-xl border border-border bg-bg">
                                <header className="flex items-center justify-between border-b border-border px-5 py-4">
                                    <h2 className="text-md font-semibold">{t('student.fees.receipts')}</h2>
                                    <span className="text-sm text-text-muted">
                                        {statement.receipts.length === 1
                                            ? t('student.fees.oneReceipt')
                                            : t('student.fees.receiptCount', { count: statement.receipts.length })}
                                    </span>
                                </header>
                                {statement.receipts.length === 0 ? (
                                    <EmptyState
                                        icon={<Receipt className="size-5" />}
                                        title={t('student.fees.noReceipts')}
                                    />
                                ) : (
                                    <ul>
                                        {statement.receipts.map((payment) => (
                                            <li
                                                key={payment.id}
                                                className="flex flex-wrap items-center gap-x-6 gap-y-1 border-b border-sand-100 px-5 py-3.5 last:border-b-0"
                                            >
                                                <span className="font-mono text-sm">{payment.number}</span>
                                                <span className="grow text-base text-text-muted">
                                                    {t(channels[payment.channel])} · {weekday(payment.paid_at)}
                                                </span>
                                                <span className="text-md tabular-nums">{amount(payment.amount)}</span>
                                            </li>
                                        ))}
                                    </ul>
                                )}
                            </section>
                        </div>
                    </div>
                )}
            </div>
        </>
    );
}

function StateIcon({ state }: { state: RowState }) {
    return (
        <span
            aria-hidden
            className={cn(
                'flex size-8 items-center justify-center rounded-full md:hidden',
                state === 'paid' && 'bg-leaf-50 text-leaf-700',
                state === 'overdue' && 'bg-bg text-red-700 ring-1 ring-red-600/30',
                (state === 'upcoming' || state === 'due') && 'ring-1 ring-sand-300',
            )}
        >
            {state === 'paid' ? (
                <Check className="size-4" strokeWidth={3} />
            ) : state === 'overdue' ? (
                <CircleAlert className="size-4" />
            ) : null}
        </span>
    );
}

Fees.layout = StudentLayout;

interface Bursary {
    key: string;
    label: string;
    note: string | null;
    amount: number;
    rows: string[];
}

/** One entry per award, netting out an award that was revoked. */
function bursaries(lines: { line: Line; row: Row }[]): Bursary[] {
    const byAward = new Map<string, Bursary>();
    for (const { line, row } of lines) {
        const key = line.scholarship_award_id ? `award-${line.scholarship_award_id}` : `line-${line.id}`;
        const bursary = byAward.get(key) ?? { key, label: line.label, note: line.note, amount: 0, rows: [] };
        bursary.amount += line.amount;
        if (line.kind === 'discount') {
            bursary.label = line.label;
            bursary.note = line.note;
            if (!bursary.rows.includes(row.label)) bursary.rows.push(row.label);
        }
        byAward.set(key, bursary);
    }

    return [...byAward.values()].filter((bursary) => bursary.amount < 0);
}
