import { Head, Link, router, usePage } from '@inertiajs/react';
import { ArrowLeft, Smartphone } from 'lucide-react';
import { useState } from 'react';

import { Button } from '@/components/Button';
import { useAmount, useDay } from '@/components/Fees';
import { Field, TextInput } from '@/components/Field';
import { channelNames, type Hold, type Statement } from '@/components/Payments';
import { StudentLayout } from '@/layouts/StudentLayout';
import { cn } from '@/lib/cn';
import { useTranslation } from '@/lib/i18n';

type Wallet = 'mtn_momo' | 'orange_money';

interface Props {
    statement: Statement;
    holds: Hold[] | null;
    phone: string | null;
    minimum: number;
}

interface Option {
    key: string;
    label: string;
    hint?: string;
    amount: number;
    purpose: string;
}

const wallets: Array<{ key: Wallet; tile: string }> = [
    { key: 'mtn_momo', tile: 'bg-[#FFCC00] text-ink-900' },
    { key: 'orange_money', tile: 'bg-[#FF7900] text-white' },
];

export default function Pay({ statement, holds, phone, minimum }: Props) {
    const { t } = useTranslation();
    const amount = useAmount();
    const day = useDay();
    const errors = usePage().props.errors as Record<string, string>;
    const options = amountOptions(statement, holds ?? [], t, day);
    const [choice, setChoice] = useState(options[0]?.key ?? 'other');
    const [other, setOther] = useState('');
    const [wallet, setWallet] = useState<Wallet>('mtn_momo');
    const [number, setNumber] = useState((phone ?? '').replace(/^\+?237\s*/, ''));
    const [sending, setSending] = useState(false);

    const floor = Math.min(minimum, statement.left);
    const picked = options.find((option) => option.key === choice);
    const pay = picked ? picked.amount : Number(other.replace(/\D/g, '')) || 0;
    const purpose = picked?.purpose ?? t('payments.partPayment');
    const valid = pay >= floor && pay <= statement.left && number.replace(/\D/g, '').length >= 8;

    const submit = (event: { preventDefault: () => void }) => {
        event.preventDefault();
        router.post(
            '/student/fees/payments',
            { channel: wallet, phone: `+237 ${number.trim()}`, amount: pay, purpose: purpose.slice(0, 120) },
            { onStart: () => setSending(true), onFinish: () => setSending(false) },
        );
    };

    return (
        <>
            <Head title={t('payments.title')} />
            <form onSubmit={submit} className="flex flex-col gap-6">
                <header className="flex flex-col gap-1">
                    <Link
                        href="/student/fees"
                        className="flex items-center gap-1 text-sm font-semibold text-cobalt-700 hover:underline"
                    >
                        <ArrowLeft className="size-3.5" aria-hidden />
                        {t('payments.backToFees')}
                    </Link>
                    <h1 className="font-display text-xl font-semibold tracking-tight">{t('payments.title')}</h1>
                    <p className="text-base text-text-muted">{t('payments.lead')}</p>
                </header>

                <div className="grid items-start gap-5 lg:grid-cols-[minmax(0,1fr)_380px]">
                    <section className="flex flex-col gap-6 rounded-xl border border-border bg-bg p-5">
                        <fieldset className="flex flex-col gap-2">
                            <legend className="mb-2 text-sm font-semibold">{t('payments.howMuch')}</legend>
                            {options.map((option) => (
                                <Choice
                                    key={option.key}
                                    checked={choice === option.key}
                                    onSelect={() => setChoice(option.key)}
                                    label={option.label}
                                    hint={option.hint}
                                    aside={
                                        <span className="text-md font-semibold tabular-nums">
                                            {amount(option.amount)}
                                        </span>
                                    }
                                />
                            ))}
                            <Choice
                                checked={choice === 'other'}
                                onSelect={() => setChoice('other')}
                                label={t('payments.another')}
                                aside={
                                    <span className="text-sm text-text-muted">
                                        {t('payments.min', { amount: amount(floor) })}
                                    </span>
                                }
                            />
                            {choice === 'other' && (
                                <Field
                                    label={t('payments.amountLabel')}
                                    hint={t('payments.amountHint', { min: amount(floor), max: amount(statement.left) })}
                                    error={errors.amount}
                                >
                                    {(field) => (
                                        <TextInput
                                            id={field.id}
                                            aria-describedby={field.describedBy}
                                            invalid={field.invalid}
                                            inputMode="numeric"
                                            autoFocus
                                            value={other}
                                            onChange={(event) => setOther(event.target.value)}
                                            className="max-w-xs"
                                        />
                                    )}
                                </Field>
                            )}
                            {choice !== 'other' && errors.amount && (
                                <p className="text-xs text-danger">{errors.amount}</p>
                            )}
                        </fieldset>

                        <fieldset className="flex flex-col gap-2">
                            <legend className="mb-2 text-sm font-semibold">{t('payments.payWith')}</legend>
                            <div className="grid gap-2 sm:grid-cols-2">
                                {wallets.map(({ key, tile }) => (
                                    <label
                                        key={key}
                                        className={cn(
                                            'flex cursor-pointer flex-col gap-3 rounded-lg border p-3 transition',
                                            wallet === key
                                                ? 'border-cobalt-600 bg-cobalt-50 shadow-[0_0_0_1px_var(--color-cobalt-600)]'
                                                : 'border-border hover:bg-sand-25',
                                        )}
                                    >
                                        <span className="flex items-center justify-between">
                                            <span
                                                aria-hidden
                                                className={cn(
                                                    'flex size-7 items-center justify-center rounded-md',
                                                    tile,
                                                )}
                                            >
                                                <Smartphone className="size-4" />
                                            </span>
                                            <input
                                                type="radio"
                                                name="channel"
                                                value={key}
                                                checked={wallet === key}
                                                onChange={() => setWallet(key)}
                                                className="size-4 accent-cobalt-600"
                                            />
                                        </span>
                                        <span className="font-semibold">{t(channelNames[key])}</span>
                                    </label>
                                ))}
                            </div>
                            {errors.channel && <p className="text-xs text-danger">{errors.channel}</p>}
                        </fieldset>

                        <Field
                            label={t('payments.number', { channel: t(channelNames[wallet]) })}
                            hint={phone ? t('payments.fromProfile') : t('payments.promptHint')}
                            error={errors.phone}
                        >
                            {(field) => (
                                <TextInput
                                    id={field.id}
                                    aria-describedby={field.describedBy}
                                    invalid={field.invalid}
                                    leading={<span className="border-r border-border pr-2">+237</span>}
                                    inputMode="tel"
                                    autoComplete="tel-national"
                                    value={number}
                                    onChange={(event) => setNumber(event.target.value)}
                                    className="max-w-xs"
                                />
                            )}
                        </Field>
                    </section>

                    <aside className="flex flex-col gap-3 rounded-xl border border-border bg-bg p-5 lg:sticky lg:top-6">
                        <h2 className="text-md font-semibold">{t('payments.summary')}</h2>
                        <dl className="flex flex-col text-base">
                            <div className="flex justify-between gap-4 border-b border-sand-100 py-2.5">
                                <dt className="text-text-muted">{t('payments.for')}</dt>
                                <dd className="text-right">{purpose}</dd>
                            </div>
                            <div className="flex justify-between gap-4 border-b border-sand-100 py-2.5">
                                <dt className="text-text-muted">{t('payments.method')}</dt>
                                <dd className="text-right">
                                    {t(channelNames[wallet])}
                                    {number.trim() && ` · ${number.trim()}`}
                                </dd>
                            </div>
                            <div className="flex items-baseline justify-between gap-4 py-2.5">
                                <dt className="font-semibold">{t('payments.youPay')}</dt>
                                <dd className="font-display text-xl font-semibold tabular-nums">{amount(pay)} XAF</dd>
                            </div>
                        </dl>
                        <Button type="submit" variant="primary" size="lg" disabled={!valid} loading={sending}>
                            {t('payments.payButton', { amount: amount(pay) })}
                        </Button>
                        <p className="text-center text-sm text-text-muted">
                            {t('payments.atBank')}{' '}
                            <Link
                                href="/student/fees/slips/create"
                                className="font-semibold text-cobalt-700 hover:underline"
                            >
                                {t('payments.uploadSlip')}
                            </Link>
                        </p>
                    </aside>
                </div>
            </form>
        </>
    );
}

function Choice({
    checked,
    onSelect,
    label,
    hint,
    aside,
}: {
    checked: boolean;
    onSelect: () => void;
    label: string;
    hint?: string;
    aside: React.ReactNode;
}) {
    return (
        <label
            className={cn(
                'flex cursor-pointer items-center gap-3 rounded-lg border px-4 py-3 transition',
                checked
                    ? 'border-cobalt-600 bg-cobalt-50 shadow-[0_0_0_1px_var(--color-cobalt-600)]'
                    : 'border-border hover:bg-sand-25',
            )}
        >
            <input
                type="radio"
                name="amount"
                checked={checked}
                onChange={onSelect}
                className="size-4 accent-cobalt-600"
            />
            <span className="flex grow flex-col">
                <span className="font-semibold">{label}</span>
                {hint && <span className={cn('text-sm', checked ? 'text-cobalt-700' : 'text-text-muted')}>{hint}</span>}
            </span>
            {aside}
        </label>
    );
}

/**
 * What is due now, then that plus the next instalment, then everything left:
 * the amounts a student usually pays, without repeating one.
 */
function amountOptions(
    statement: Statement,
    holds: Hold[],
    t: ReturnType<typeof useTranslation>['t'],
    day: ReturnType<typeof useDay>,
): Option[] {
    const open = statement.rows.filter((row) => row.state !== 'paid' && row.left > 0);
    const due = open.filter((row) => row.state === 'overdue' || row.state === 'due');
    const next = open.find((row) => row.state === 'upcoming');
    const hold = holds.find((h) => h.kind === 'financial');
    const options: Option[] = [];

    if (due.length > 0) {
        const total = due.reduce((sum, row) => sum + row.left, 0);
        const names = due.map((row) => row.label).join(', ');
        options.push({
            key: 'due',
            label: t(due.some((row) => row.state === 'overdue') ? 'payments.overdueOption' : 'payments.dueOption', {
                label: names,
            }),
            hint: hold
                ? t('payments.liftsHold', { what: t(`student.fees.holdWhat.${hold.blocks[0]}`) })
                : t('payments.clearsDue'),
            amount: total,
            purpose: names,
        });
        if (next) {
            const later = open.find((row) => row.state === 'upcoming' && row !== next);
            options.push({
                key: 'next',
                label: t('payments.andNext', { first: names, second: next.label }),
                hint: later
                    ? t('payments.nothingUntil', { date: day(later.due_on, false) })
                    : t('payments.everythingHint'),
                amount: total + next.left,
                purpose: `${names}, ${next.label}`,
            });
        }
    } else if (next) {
        options.push({
            key: 'next',
            label: next.label,
            amount: next.left,
            purpose: next.label,
        });
    }

    if (!options.some((option) => option.amount === statement.left) && statement.left > 0) {
        options.push({
            key: 'all',
            label: t('payments.everything'),
            hint: t('payments.everythingHint'),
            amount: statement.left,
            purpose: open.map((row) => row.label).join(', '),
        });
    }

    return options;
}

Pay.layout = StudentLayout;
