import { router, usePage } from '@inertiajs/react';
import { Check, ChevronLeft, CircleAlert, Info, Landmark, Phone, Smartphone } from 'lucide-react';
import { type ReactNode, useEffect, useState } from 'react';

import type { Application } from '@/components/Application';
import { Button } from '@/components/Button';
import { CodePill } from '@/components/Catalogue';
import { useAmount, useDay } from '@/components/Fees';
import { type Channel, channelNames, formatPhone, type Payment, useWhen } from '@/components/Payments';
import { cn } from '@/lib/cn';
import { useTranslation } from '@/lib/i18n';

type Mobile = Extract<Channel, 'mtn_momo' | 'orange_money'>;

const methods: Array<{ channel: Mobile; tone: string }> = [
    { channel: 'mtn_momo', tone: 'bg-amber-50 text-amber-700' },
    { channel: 'orange_money', tone: 'bg-orange-50 text-orange-700' },
];

function Card({ children, className }: { children: ReactNode; className?: string }) {
    return (
        <section className={cn('flex flex-col gap-5 rounded-xl border border-border bg-bg p-4 md:p-6', className)}>
            {children}
        </section>
    );
}

interface PayCopy {
    title: string;
    lead: string;
    back: string;
}

/**
 * Choose a wallet and the number that approves a fee: the application fee
 * by default, or another fee posted to action.
 */
export function PayFee({
    application,
    phone,
    onBack,
    action = `/apply/applications/${application.id}/payment`,
    previous = application.fee_payment,
    copy,
}: {
    application: Application;
    phone: string | null;
    onBack: () => void;
    action?: string;
    previous?: Payment | null;
    copy?: PayCopy;
}) {
    const { t } = useTranslation();
    const errors = usePage().props.errors as Record<string, string>;
    const [channel, setChannel] = useState<Mobile>(previous?.channel === 'orange_money' ? 'orange_money' : 'mtn_momo');
    const [other, setOther] = useState(!phone);
    const [number, setNumber] = useState(phone ? phone.replace(/^\+237/, '') : '');
    const [sending, setSending] = useState(false);
    const otherError = Object.entries(errors).find(([field]) => field !== 'phone' && field !== 'channel')?.[1];

    return (
        <>
            {previous && (previous.status === 'failed' || previous.status === 'expired') && (
                <p className="flex items-start gap-2 rounded-xl border border-red-600/30 bg-red-50 px-4 py-3 text-base text-red-700">
                    <CircleAlert className="mt-0.5 size-4 shrink-0" aria-hidden />
                    <span>
                        <span className="font-semibold">{t('apply.form.fee.failedTitle')}</span>{' '}
                        {previous.failure_reason}
                    </span>
                </p>
            )}
            <Card>
                <div className="flex flex-col gap-1">
                    <h2 className="text-lg font-semibold">{copy?.title ?? t('apply.form.fee.title')}</h2>
                    <p className="text-base text-text-muted">{copy?.lead ?? t('apply.form.fee.lead')}</p>
                </div>

                <fieldset className="flex flex-col gap-2">
                    <legend className="mb-2 text-base font-semibold">{t('apply.form.fee.method')}</legend>
                    <div className="grid gap-3 sm:grid-cols-3">
                        {methods.map((method) => (
                            <label
                                key={method.channel}
                                className={cn(
                                    'flex cursor-pointer flex-col gap-3 rounded-xl border p-4 transition',
                                    channel === method.channel
                                        ? 'border-cobalt-600 shadow-[0_0_0_1px_var(--color-cobalt-600)]'
                                        : 'border-border hover:bg-sand-50',
                                )}
                            >
                                <span className="flex items-start justify-between">
                                    <span
                                        className={cn(
                                            'flex size-9 items-center justify-center rounded-md',
                                            method.tone,
                                        )}
                                        aria-hidden
                                    >
                                        <Smartphone className="size-4" />
                                    </span>
                                    <input
                                        type="radio"
                                        name="channel"
                                        checked={channel === method.channel}
                                        onChange={() => setChannel(method.channel)}
                                        className="size-4 accent-cobalt-600"
                                    />
                                </span>
                                <span className="flex flex-col">
                                    <span className="text-base font-semibold">{t(channelNames[method.channel])}</span>
                                    <span className="text-sm text-text-muted">{t('apply.form.fee.instant')}</span>
                                </span>
                            </label>
                        ))}
                        <div
                            aria-disabled
                            title={t('common.comingSoon')}
                            className="flex cursor-not-allowed flex-col gap-3 rounded-xl border border-border p-4 opacity-60"
                        >
                            <span
                                className="flex size-9 items-center justify-center rounded-md bg-sand-100"
                                aria-hidden
                            >
                                <Landmark className="size-4" />
                            </span>
                            <span className="flex flex-col">
                                <span className="text-base font-semibold">{t('apply.form.fee.bank')}</span>
                                <span className="text-sm text-text-muted">{t('common.comingSoon')}</span>
                            </span>
                        </div>
                    </div>
                    {errors.channel && <span className="text-sm text-red-700">{errors.channel}</span>}
                </fieldset>

                <div className="flex flex-col gap-2 border-t border-sand-100 pt-5">
                    <label htmlFor="fee-phone" className="text-base font-semibold">
                        {t('apply.form.fee.number', { channel: t(channelNames[channel]) })}
                    </label>
                    <div className="flex flex-wrap items-center gap-3">
                        <span
                            className={cn(
                                'flex h-10 w-full max-w-80 items-center overflow-hidden rounded-md border bg-bg',
                                errors.phone ? 'border-red-600' : 'border-border',
                                !other && 'bg-sand-50',
                            )}
                        >
                            <span className="border-r border-border px-3 text-base text-text-muted">+237</span>
                            <input
                                id="fee-phone"
                                inputMode="tel"
                                autoComplete="tel-national"
                                readOnly={!other}
                                value={other ? number : formatPhone(`+237${number}`).replace('+237 ', '')}
                                onChange={(event) => setNumber(event.target.value)}
                                placeholder="6 77 12 34 56"
                                aria-invalid={Boolean(errors.phone)}
                                className="h-full min-w-0 grow bg-transparent px-3 text-base outline-none"
                            />
                        </span>
                        {!other && (
                            <button
                                type="button"
                                onClick={() => {
                                    setOther(true);
                                    setNumber('');
                                }}
                                className="text-base font-semibold text-cobalt-700 hover:underline"
                            >
                                {t('apply.form.fee.another')}
                            </button>
                        )}
                    </div>
                    {errors.phone ? (
                        <span className="text-sm text-red-700">{errors.phone}</span>
                    ) : (
                        <span className="text-sm text-text-muted">
                            {other ? t('apply.form.fee.anotherHint') : t('apply.form.fee.ownHint')}
                        </span>
                    )}
                </div>

                <p className="flex items-start gap-3 rounded-xl border border-cobalt-200 bg-cobalt-50 px-4 py-3 text-sm">
                    <Info className="mt-0.5 size-4 shrink-0 text-cobalt-700" aria-hidden />
                    <span className="flex flex-col gap-0.5">
                        <span className="text-base font-semibold text-cobalt-800">
                            {t('apply.form.fee.noExtraTitle')}
                        </span>
                        {t('apply.form.fee.noExtra', { channel: t(channelNames[channel]) })}
                    </span>
                </p>
                {otherError && <span className="text-sm text-red-700">{otherError}</span>}
            </Card>

            <footer className="sticky bottom-0 -mx-4 flex items-center gap-3 border-t border-border bg-bg/95 px-4 py-3 backdrop-blur md:static md:mx-0 md:border-0 md:bg-transparent md:p-0 md:backdrop-blur-none">
                <Button onClick={onBack}>
                    <ChevronLeft className="size-4" aria-hidden />
                    {copy?.back ?? t('apply.form.fee.back')}
                </Button>
                <span className="ml-auto hidden text-sm whitespace-nowrap text-text-muted md:block">
                    {t('apply.form.fee.noCharge')}
                </span>
                <Button
                    variant="primary"
                    className="grow md:grow-0"
                    loading={sending}
                    onClick={() =>
                        router.post(
                            action,
                            { channel, phone: number },
                            {
                                preserveScroll: true,
                                onStart: () => setSending(true),
                                onFinish: () => setSending(false),
                            },
                        )
                    }
                >
                    {t('apply.form.fee.send')}
                </Button>
            </footer>
        </>
    );
}

/**
 * The prompt is on the phone. The page reloads every two seconds, which asks
 * the provider again, until the payment settles: by default the application
 * fee, which submits the application.
 */
export function WaitingForPhone({
    application,
    minutes,
    payment = application.fee_payment as Payment,
    cancel = `/apply/applications/${application.id}/payment`,
    only = ['application', 'problems', 'editable'],
    done,
}: {
    application: Application;
    minutes: number;
    payment?: Payment;
    cancel?: string;
    only?: string[];
    done?: { title: string; lead: string };
}) {
    const { t } = useTranslation();
    const amount = useAmount();
    const total = minutes * 60;
    const deadline = new Date(payment.created_at).getTime() + total * 1000;
    const [now, setNow] = useState(() => Date.now());
    const [cancelling, setCancelling] = useState(false);

    useEffect(() => {
        const tick = window.setInterval(() => setNow(Date.now()), 1000);
        const poll = window.setInterval(() => router.reload({ only }), 2000);

        return () => {
            window.clearInterval(tick);
            window.clearInterval(poll);
        };
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    const left = Math.max(0, Math.round((deadline - now) / 1000));
    const clock = `${Math.floor(left / 60)}:${String(left % 60).padStart(2, '0')}`;
    const ring = 2 * Math.PI * 44;

    return (
        <>
            <Card>
                <div className="flex flex-col items-center gap-5 text-center sm:flex-row sm:text-left">
                    <span className="relative flex size-28 shrink-0 items-center justify-center" role="timer">
                        <svg viewBox="0 0 100 100" className="absolute inset-0 -rotate-90" aria-hidden>
                            <circle cx="50" cy="50" r="44" fill="none" strokeWidth="8" className="stroke-sand-100" />
                            <circle
                                cx="50"
                                cy="50"
                                r="44"
                                fill="none"
                                strokeWidth="8"
                                strokeLinecap="round"
                                strokeDasharray={ring}
                                strokeDashoffset={ring * (1 - left / total)}
                                className="stroke-cobalt-600 transition-[stroke-dashoffset] duration-1000 ease-linear"
                            />
                        </svg>
                        <span className="flex flex-col items-center leading-tight">
                            <span className="font-display text-xl font-semibold tabular-nums">{clock}</span>
                            <span className="text-xs text-text-muted">
                                {t('apply.form.fee.of', { time: `${minutes}:00` })}
                            </span>
                        </span>
                    </span>
                    <div className="flex flex-col items-center gap-2 sm:items-start">
                        <span className="flex items-center gap-1.5 rounded-full bg-amber-50 px-2.5 py-0.5 text-xs font-semibold text-amber-700">
                            <span className="size-1.5 animate-pulse rounded-full bg-amber-500" aria-hidden />
                            {t('apply.form.fee.waitingBadge')}
                        </span>
                        <h2 className="font-display text-xl font-semibold">{t('apply.form.fee.approveTitle')}</h2>
                        <p className="text-base text-text-muted">
                            {t('apply.form.fee.approveLead', {
                                amount: amount(payment.amount),
                                channel: t(channelNames[payment.channel]),
                                phone: formatPhone(payment.phone),
                            })}
                        </p>
                    </div>
                </div>

                <ol className="grid gap-4 border-t border-sand-100 pt-5 sm:grid-cols-3">
                    {(['look', 'pin', 'submit'] as const).map((key, i) => (
                        <li key={key} className="flex flex-col gap-1.5">
                            <span className="flex size-6 items-center justify-center rounded-full bg-cobalt-50 text-xs font-semibold text-cobalt-700">
                                {i + 1}
                            </span>
                            <span className="text-base font-semibold">
                                {key === 'submit' && done ? done.title : t(`apply.form.fee.how.${key}`)}
                            </span>
                            <span className="text-sm text-text-muted">
                                {key === 'submit' && done
                                    ? done.lead
                                    : t(`apply.form.fee.how.${key}Lead`, { amount: amount(payment.amount) })}
                            </span>
                        </li>
                    ))}
                </ol>

                <p className="flex items-start gap-2 rounded-lg bg-sand-50 px-3 py-2.5 text-sm text-text-muted">
                    <Phone className="mt-0.5 size-3.5 shrink-0" aria-hidden />
                    {t('apply.form.fee.noPrompt')}
                </p>
            </Card>

            <footer className="flex flex-wrap items-center gap-3">
                <Button
                    loading={cancelling}
                    onClick={() =>
                        router.delete(cancel, {
                            preserveScroll: true,
                            onStart: () => setCancelling(true),
                            onFinish: () => setCancelling(false),
                        })
                    }
                >
                    {t('apply.form.fee.cancel')}
                </Button>
                <span className="ml-auto text-sm text-text-muted">{t('apply.form.fee.nothingTaken')}</span>
            </footer>
        </>
    );
}

/** The application went in with its fee: the receipt and what comes next. */
export function FeeReceipt({ application, onTrack }: { application: Application; onTrack: () => void }) {
    const { t } = useTranslation();
    const amount = useAmount();
    const when = useWhen();
    const payment = application.fee_payment as Payment;
    const programme = [...(application.choices ?? [])].sort((a, b) => a.rank - b.rank)[0]?.programme;

    return (
        <>
            <Card>
                <div className="flex items-start gap-4">
                    <span className="flex size-11 shrink-0 items-center justify-center rounded-full bg-leaf-500 text-white">
                        <Check className="size-5" aria-hidden />
                    </span>
                    <div className="flex flex-col gap-1">
                        <h2 className="font-display text-xl font-semibold">{t('apply.form.fee.submittedTitle')}</h2>
                        <p className="text-base text-text-muted">
                            {t('apply.form.fee.submittedLead', {
                                amount: amount(payment.amount),
                                programme: programme?.name ?? '',
                            })}
                        </p>
                    </div>
                </div>

                <div className="rounded-xl border border-border">
                    <header className="flex items-center justify-between border-b border-sand-100 px-4 py-3">
                        <h3 className="text-base font-semibold">{t('apply.form.fee.receipt')}</h3>
                        <span className="flex items-center gap-1.5 rounded-full bg-leaf-50 px-2 py-0.5 text-xs font-semibold text-leaf-700">
                            <span className="size-1.5 rounded-full bg-leaf-500" aria-hidden />
                            {t('apply.form.fee.paid')}
                        </span>
                    </header>
                    <dl className="grid gap-x-8 px-4 py-2 text-sm sm:grid-cols-2">
                        {(
                            [
                                [t('payments.receipt'), <CodePill key="n">{payment.number}</CodePill>],
                                [t('apply.form.fee.amount'), `${amount(payment.amount)} XAF`],
                                [t('payments.reference'), <CodePill key="r">{payment.reference ?? '—'}</CodePill>],
                                [
                                    t('payments.paidWith'),
                                    `${t(channelNames[payment.channel])} · ${formatPhone(payment.phone)}`,
                                ],
                                [
                                    t('apply.form.fee.application'),
                                    <CodePill key="a">{application.number ?? '—'}</CodePill>,
                                ],
                                [t('payments.confirmed'), payment.paid_at ? when(payment.paid_at) : '—'],
                            ] as Array<[string, ReactNode]>
                        ).map(([label, value]) => (
                            <div key={label} className="flex items-center justify-between gap-4 py-2">
                                <dt className="whitespace-nowrap text-text-muted">{label}</dt>
                                <dd className="text-right font-medium">{value}</dd>
                            </div>
                        ))}
                    </dl>
                </div>
            </Card>
            <footer className="flex justify-end">
                <Button variant="primary" onClick={onTrack}>
                    {t('apply.form.fee.track')}
                </Button>
            </footer>
        </>
    );
}

/** The order summary beside the pay and waiting screens. */
export function FeeSummary({ application, applicant }: { application: Application; applicant: string }) {
    const { t, locale } = useTranslation();
    const amount = useAmount();
    const day = useDay();
    const choices = [...(application.choices ?? [])].sort((a, b) => a.rank - b.rank);
    const payment = application.fee_payment;
    const intake = application.intake;
    const row = (label: string, value: ReactNode) => (
        <div className="flex items-center justify-between gap-4 py-1.5">
            <dt className="text-text-muted">{label}</dt>
            <dd className="text-right font-medium">{value}</dd>
        </div>
    );

    return (
        <>
            <section className="flex flex-col gap-3 rounded-xl border border-border bg-bg p-4 text-sm">
                <h2 className="text-xs font-semibold tracking-wider text-text-muted uppercase">
                    {t('apply.form.fee.summary')}
                </h2>
                <div className="flex flex-col">
                    <span className="text-base font-semibold">{choices[0]?.programme.name}</span>
                    {choices.length > 1 && (
                        <span className="text-text-muted">
                            {t('apply.form.fee.alsoChosen', {
                                names: choices
                                    .slice(1)
                                    .map((c) => c.programme.name)
                                    .join(', '),
                            })}
                        </span>
                    )}
                </div>
                <dl className="border-b border-sand-100 pb-2">
                    {row(t('apply.form.fee.application'), <CodePill>{application.number ?? '—'}</CodePill>)}
                    {row(t('apply.form.fee.intake'), locale === 'fr' && intake.name_fr ? intake.name_fr : intake.name)}
                    {row(t('apply.form.fee.applicant'), applicant)}
                </dl>
                <dl className="flex items-baseline justify-between">
                    <dt className="font-semibold">{t('apply.form.fee.total')}</dt>
                    <dd className="font-display text-xl font-semibold whitespace-nowrap">
                        {amount(intake.form_fee)} XAF
                    </dd>
                </dl>
            </section>
            {payment?.status === 'pending' ? (
                <section className="flex items-center gap-3 rounded-xl border border-border bg-bg p-4 text-sm">
                    <span className="flex size-9 items-center justify-center rounded-md bg-amber-50 text-amber-700">
                        <Smartphone className="size-4" aria-hidden />
                    </span>
                    <span className="flex flex-col">
                        <span className="font-semibold">{t(channelNames[payment.channel])}</span>
                        <span className="text-text-muted">{formatPhone(payment.phone)}</span>
                    </span>
                </section>
            ) : (
                intake.closes_on && (
                    <section className="flex flex-col gap-2 rounded-xl border border-border bg-sand-50 p-4 text-sm">
                        <span className="self-start rounded-full bg-amber-50 px-2 py-0.5 text-xs font-semibold text-amber-700">
                            {t('apply.form.closes', { date: day(intake.closes_on) })}
                        </span>
                        <p className="text-text-muted">{t('apply.form.fee.oneFee')}</p>
                    </section>
                )
            )}
        </>
    );
}

/** Where a submitted application goes from here. */
export function NextSteps({ application }: { application: Application }) {
    const { t } = useTranslation();
    const day = useDay();
    const items: Array<[string, string | null, boolean]> = [
        [
            t('apply.form.fee.next.submitted'),
            application.submitted_at ? day(application.submitted_at.slice(0, 10)) : null,
            true,
        ],
        [t('apply.form.fee.next.documents'), t('apply.form.fee.next.documentsLead'), false],
        [t('apply.form.fee.next.review'), null, false],
        [
            t('apply.form.fee.next.decision'),
            application.intake.letters_by ? day(application.intake.letters_by) : null,
            false,
        ],
    ];

    return (
        <section className="flex flex-col gap-3 rounded-xl border border-border bg-bg p-4 text-sm">
            <h2 className="text-base font-semibold">{t('apply.form.review.nextTitle')}</h2>
            <ol className="flex flex-col gap-3">
                {items.map(([title, note, done]) => (
                    <li key={title} className="flex items-start gap-2.5">
                        <span
                            className={cn(
                                'mt-0.5 flex size-4 shrink-0 items-center justify-center rounded-full',
                                done ? 'bg-leaf-500 text-white' : 'border border-sand-300',
                            )}
                            aria-hidden
                        >
                            {done && <Check className="size-2.5" />}
                        </span>
                        <span className="flex flex-col">
                            <span className={cn('font-medium', !done && 'text-text-muted')}>{title}</span>
                            {note && <span className="text-xs text-text-muted">{note}</span>}
                        </span>
                    </li>
                ))}
            </ol>
        </section>
    );
}
