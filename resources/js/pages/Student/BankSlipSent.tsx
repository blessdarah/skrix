import { Head, Link, router } from '@inertiajs/react';
import { ArrowLeft, Check, FileText } from 'lucide-react';
import { useState } from 'react';

import { Button } from '@/components/Button';
import { useAmount, useDay } from '@/components/Fees';
import { type Slip, SlipBadge, useWhen } from '@/components/Payments';
import { StudentLayout } from '@/layouts/StudentLayout';
import { cn } from '@/lib/cn';
import { useTranslation } from '@/lib/i18n';

export default function BankSlipSent({ slip }: { slip: Slip }) {
    const { t } = useTranslation();
    const amount = useAmount();
    const day = useDay();
    const when = useWhen();
    const [replacing, setReplacing] = useState(false);
    const file = `/files/${slip.stored_file_id}`;
    const weekday = (iso: string) =>
        `${new Date(`${iso.slice(0, 10)}T00:00:00`).toLocaleDateString(undefined, { weekday: 'short' })} ${day(iso)}`;
    const checked = slip.status !== 'pending';

    return (
        <>
            <Head title={t('payments.slipReceived')} />
            <div className="flex flex-col gap-6">
                <header className="flex flex-col gap-1">
                    <Link
                        href="/student/fees"
                        className="flex items-center gap-1 text-sm font-semibold text-cobalt-700 hover:underline"
                    >
                        <ArrowLeft className="size-3.5" aria-hidden />
                        {t('payments.backToFees')}
                    </Link>
                    <h1 className="font-display text-xl font-semibold tracking-tight">{t('payments.slipReceived')}</h1>
                    <p className="text-base text-text-muted">{t('payments.slipLead')}</p>
                </header>

                {slip.status === 'rejected' && (
                    <p role="alert" className="rounded-md bg-red-50 px-4 py-3 text-base text-red-700">
                        {t('payments.rejectedBecause', { reason: slip.reject_reason ?? '' })}{' '}
                        <Link href="/student/fees/slips/create" className="font-semibold underline">
                            {t('payments.sendAnother')}
                        </Link>
                    </p>
                )}

                <div className="grid items-start gap-5 lg:grid-cols-[minmax(0,1fr)_380px]">
                    <section className="flex flex-col gap-4 rounded-xl border border-border bg-bg p-5">
                        <div className="flex items-start gap-4">
                            <a
                                href={file}
                                target="_blank"
                                rel="noreferrer"
                                aria-label={t('payments.viewSlip')}
                                className="flex h-16 w-12 shrink-0 items-center justify-center rounded-md border border-border bg-sand-25 text-text-subtle hover:border-cobalt-600"
                            >
                                <FileText className="size-5" aria-hidden />
                            </a>
                            <div className="flex flex-col gap-1">
                                <SlipBadge status={slip.status} />
                                <p className="font-display text-2xl font-semibold tabular-nums">
                                    {amount(slip.payment.amount)}{' '}
                                    <span className="text-base font-normal text-text-muted">XAF</span>
                                </p>
                                <p className="text-sm text-text-muted">
                                    {slip.stored_file.original_name} ·{' '}
                                    {t('payments.uploaded', { when: when(slip.created_at) })}
                                </p>
                            </div>
                        </div>
                        <dl className="flex flex-col text-base">
                            {[
                                [t('payments.bank'), slip.bank],
                                [t('payments.paidOn'), weekday(slip.paid_on)],
                                [t('payments.slipNumber'), <span className="font-mono">{slip.slip_number}</span>],
                                [t('payments.for'), slip.payment.purpose ?? t('payments.partPayment')],
                            ].map(([label, value], index) => (
                                <div key={index} className="flex justify-between gap-4 border-t border-sand-100 py-2.5">
                                    <dt className="text-text-muted">{label}</dt>
                                    <dd className="text-right font-medium">{value}</dd>
                                </div>
                            ))}
                        </dl>
                    </section>

                    <aside className="flex flex-col gap-4 rounded-xl border border-border bg-bg p-5">
                        <h2 className="text-md font-semibold">{t('payments.whatNext')}</h2>
                        <ol className="flex flex-col gap-3">
                            <Step state="done" title={t('payments.stepUploaded')} detail={when(slip.created_at)} />
                            <Step
                                state={checked ? (slip.status === 'confirmed' ? 'done' : 'stopped') : 'current'}
                                title={t('payments.stepChecks')}
                                detail={
                                    slip.reviewed_at
                                        ? `${slip.reviewed_by?.name ?? ''} · ${when(slip.reviewed_at)}`
                                        : undefined
                                }
                            />
                            <Step
                                state={slip.status === 'confirmed' ? 'done' : 'upcoming'}
                                title={t('payments.stepReceipt')}
                                detail={slip.status === 'confirmed' ? slip.payment.number : undefined}
                            />
                        </ol>
                        {slip.status === 'pending' ? (
                            <div className="flex items-center justify-between border-t border-sand-100 pt-3">
                                <Button
                                    variant="ghost"
                                    size="sm"
                                    disabled={replacing}
                                    onClick={() =>
                                        router.delete(`/student/fees/slips/${slip.id}`, {
                                            onStart: () => setReplacing(true),
                                            onFinish: () => setReplacing(false),
                                        })
                                    }
                                >
                                    {t('payments.replace')}
                                </Button>
                            </div>
                        ) : (
                            <Button href="/student/fees">{t('payments.toFees')}</Button>
                        )}
                    </aside>
                </div>
            </div>
        </>
    );
}

function Step({
    state,
    title,
    detail,
}: {
    state: 'done' | 'current' | 'upcoming' | 'stopped';
    title: string;
    detail?: string;
}) {
    return (
        <li className="flex gap-3">
            <span
                aria-hidden
                className={cn(
                    'mt-0.5 flex size-5 shrink-0 items-center justify-center rounded-full border',
                    state === 'done' && 'border-leaf-500 bg-leaf-500 text-white',
                    state === 'current' && 'border-amber-500 bg-amber-50',
                    state === 'stopped' && 'border-red-600 bg-red-50',
                    state === 'upcoming' && 'border-sand-300',
                )}
            >
                {state === 'done' && <Check className="size-3" strokeWidth={3} />}
                {state === 'current' && <span className="size-2 rounded-full bg-amber-500" />}
                {state === 'stopped' && <span className="size-2 rounded-full bg-red-600" />}
            </span>
            <span className="flex flex-col">
                <span
                    className={cn(
                        'text-base font-semibold',
                        state === 'current' && 'text-amber-700',
                        state === 'upcoming' && 'font-normal text-text-muted',
                    )}
                >
                    {title}
                </span>
                {detail && <span className="text-sm text-text-muted">{detail}</span>}
            </span>
        </li>
    );
}

BankSlipSent.layout = StudentLayout;
