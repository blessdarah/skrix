import { Head, Link, router, usePage } from '@inertiajs/react';
import {
    Ban,
    Check,
    ChevronLeft,
    CircleAlert,
    Clock,
    CreditCard,
    FileText,
    GraduationCap,
    Info,
    Layers,
    Users,
} from 'lucide-react';
import { type ReactNode, useEffect, useRef, useState } from 'react';

import type { Application } from '@/components/Application';
import { PayFee, WaitingForPhone } from '@/components/ApplicationFee';
import { Card } from '@/components/ApplicationStatus';
import { Button } from '@/components/Button';
import { CodePill } from '@/components/Catalogue';
import { useAmount, useDay } from '@/components/Fees';
import { channelNames, formatPhone, promptMinutes, useWhen } from '@/components/Payments';
import { ApplicantLayout } from '@/layouts/ApplicantLayout';
import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

import { type Offer as OfferRecord, type Outcome, useLocalName } from './Decision';

interface Props {
    application: Application & { intake: { academic_year?: { name: string; starts_on: string } } };
    applicant: { name: string; phone: string | null };
    outcome: Outcome & { offer: OfferRecord };
    now: string;
}

type State = 'accept' | 'pay' | 'waiting' | 'accepted' | 'declined' | 'lapsed';

const titles: Record<State, TranslationKey> = {
    accept: 'apply.offer.titles.accept',
    pay: 'apply.offer.titles.pay',
    waiting: 'apply.offer.titles.pay',
    accepted: 'apply.offer.titles.accepted',
    declined: 'apply.offer.titles.declined',
    lapsed: 'apply.offer.titles.lapsed',
};

const pills: Record<State, { label: TranslationKey; className: string }> = {
    accept: { label: 'apply.offer.pills.admitted', className: 'bg-leaf-50 text-leaf-700' },
    pay: { label: 'apply.offer.pills.unpaid', className: 'bg-sand-100 text-text-muted' },
    waiting: { label: 'apply.offer.pills.unpaid', className: 'bg-sand-100 text-text-muted' },
    accepted: { label: 'apply.offer.pills.confirmed', className: 'bg-leaf-50 text-leaf-700' },
    declined: { label: 'apply.offer.pills.declined', className: 'bg-red-50 text-red-700' },
    lapsed: { label: 'apply.offer.pills.lapsed', className: 'bg-sand-100 text-text-muted' },
};

export default function Offer({ application, applicant, outcome, now }: Props) {
    const { t } = useTranslation();
    const local = useLocalName();
    const offer = outcome.offer;
    const path = `/apply/applications/${application.id}`;
    const failed = offer.payment?.status === 'failed' || offer.payment?.status === 'expired';
    const [step, setStep] = useState<'accept' | 'pay'>(failed ? 'pay' : 'accept');
    const [declining, setDeclining] = useState(false);

    const ended =
        offer.status === 'lapsed' || (offer.status === 'pending' && new Date(now) > new Date(offer.expires_at));
    const state: State =
        offer.status === 'accepted'
            ? 'accepted'
            : offer.status === 'declined'
              ? 'declined'
              : ended
                ? 'lapsed'
                : offer.payment?.status === 'pending'
                  ? 'waiting'
                  : step;
    const pill =
        state === 'accept' && offer.kind === 'waitlist'
            ? { label: 'apply.offer.pills.waitlist' as TranslationKey, className: 'bg-cobalt-50 text-cobalt-700' }
            : pills[state];

    return (
        <>
            <Head title={t(titles[state])} />
            <div className="mx-auto flex max-w-page flex-col gap-6">
                <header className="flex flex-wrap items-end justify-between gap-4">
                    <div className="flex flex-col gap-1.5">
                        <Link
                            href={`${path}/decision`}
                            className="flex items-center gap-1 text-sm text-text-muted hover:text-text"
                        >
                            <ChevronLeft className="size-4" aria-hidden />
                            {t('apply.decision.title')}
                        </Link>
                        <div className="flex flex-wrap items-center gap-3">
                            <h1 className="font-display text-2xl font-semibold tracking-tight">{t(titles[state])}</h1>
                            <span
                                className={cn(
                                    'flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-semibold',
                                    pill.className,
                                )}
                            >
                                <span className="size-1.5 rounded-full bg-current" aria-hidden />
                                {t(pill.label)}
                            </span>
                        </div>
                        <span className="flex flex-wrap items-center gap-2 text-base text-text-muted">
                            {outcome.letter && <CodePill>{outcome.letter.reference}</CodePill>}
                            {[applicant.name, local(outcome.programme ?? undefined), local(application.intake)]
                                .filter(Boolean)
                                .join(' · ')}
                        </span>
                    </div>
                    <div className="flex flex-wrap items-center gap-3">
                        {state === 'accept' && (
                            <Button
                                variant="ghost"
                                className="text-red-700 hover:bg-red-50"
                                onClick={() => setDeclining(true)}
                            >
                                {t('apply.offer.decline')}
                            </Button>
                        )}
                        {outcome.letter && (
                            <a
                                href={`${path}/letter/pdf`}
                                download
                                className="inline-flex h-10 items-center gap-2 rounded-md border border-sand-300 px-4 text-base font-semibold whitespace-nowrap surface-raised shadow-raised hover:bg-sand-50"
                            >
                                <FileText className="size-4" aria-hidden />
                                {t('apply.offer.letterPdf')}
                            </a>
                        )}
                    </div>
                </header>

                {state === 'accept' && (
                    <Accept application={application} outcome={outcome} now={now} onPay={() => setStep('pay')} />
                )}
                {state === 'pay' && (
                    <Layout aside={<AmountCard application={application} outcome={outcome} />}>
                        <PayFee
                            application={application}
                            phone={applicant.phone}
                            action={`${path}/offer/payment`}
                            previous={offer.payment ?? null}
                            copy={{
                                title: t('apply.offer.pay.title'),
                                lead: t('apply.offer.pay.lead'),
                                back: t('apply.offer.pay.back'),
                            }}
                            onBack={() => setStep('accept')}
                        />
                    </Layout>
                )}
                {state === 'waiting' && offer.payment && (
                    <Layout aside={<AmountCard application={application} outcome={outcome} />}>
                        <WaitingForPhone
                            application={application}
                            minutes={promptMinutes}
                            payment={offer.payment}
                            cancel={`${path}/offer/payment`}
                            only={['outcome', 'now']}
                            done={{ title: t('apply.offer.pay.doneTitle'), lead: t('apply.offer.pay.doneLead') }}
                        />
                    </Layout>
                )}
                {state === 'accepted' && <Accepted application={application} applicant={applicant} outcome={outcome} />}
                {state === 'declined' && <Declined application={application} outcome={outcome} />}
                {state === 'lapsed' && <Lapsed application={application} outcome={outcome} />}
            </div>
            {declining && (
                <DeclineDialog application={application} outcome={outcome} onClose={() => setDeclining(false)} />
            )}
        </>
    );
}

Offer.layout = ApplicantLayout;

function Layout({ children, aside }: { children: ReactNode; aside?: ReactNode }) {
    return (
        <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_340px]">
            <div className="flex min-w-0 flex-col gap-6">{children}</div>
            {aside && <aside className="flex flex-col gap-4 lg:sticky lg:top-6">{aside}</aside>}
        </div>
    );
}

function acceptBy(application: Props['application'], offer: OfferRecord) {
    if (offer.kind === 'waitlist') return offer.expires_at.slice(0, 10);

    return application.intake.accept_by ?? offer.expires_at.slice(0, 10);
}

function daysBetween(from: string, to: string) {
    return Math.round(
        (new Date(`${to.slice(0, 10)}T00:00:00`).getTime() - new Date(`${from.slice(0, 10)}T00:00:00`).getTime()) /
            86_400_000,
    );
}

function Fact({ label, children }: { label: string; children: ReactNode }) {
    return (
        <div className="flex flex-col gap-1 rounded-lg bg-sand-50 px-3 py-2.5">
            <dt className="text-xs font-semibold tracking-wide text-text-subtle uppercase">{label}</dt>
            <dd className="text-base font-medium">{children}</dd>
        </div>
    );
}

function ProgrammeCard({
    application,
    outcome,
    children,
    badge,
}: {
    application: Props['application'];
    outcome: Props['outcome'];
    children?: ReactNode;
    badge?: ReactNode;
}) {
    const { t } = useTranslation();
    const local = useLocalName();
    const programme = outcome.programme;
    if (!programme) return null;

    return (
        <Card>
            <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="flex items-center gap-3">
                    <span className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-cobalt-50 text-cobalt-700">
                        <GraduationCap className="size-5" aria-hidden />
                    </span>
                    <span className="flex flex-col gap-0.5">
                        <span className="text-lg font-semibold">{local(programme)}</span>
                        <span className="flex flex-wrap items-center gap-2 text-sm text-text-muted">
                            <CodePill>{programme.code}</CodePill>
                            {[
                                outcome.rank > 0 &&
                                    outcome.rank <= 3 &&
                                    t('apply.decision.choice', {
                                        choice: t(`apply.decision.rank.${outcome.rank}` as TranslationKey),
                                    }),
                                local(programme.department?.faculty),
                            ]
                                .filter(Boolean)
                                .join(' · ')}
                        </span>
                    </span>
                </div>
                {badge}
            </div>
            {children}
            <span className="sr-only">{application.number}</span>
        </Card>
    );
}

function Accept({
    application,
    outcome,
    now,
    onPay,
}: {
    application: Props['application'];
    outcome: Props['outcome'];
    now: string;
    onPay: () => void;
}) {
    const { t } = useTranslation();
    const day = useDay();
    const when = useWhen();
    const amount = useAmount();
    const local = useLocalName();
    const [agreed, setAgreed] = useState(false);
    const [accepting, setAccepting] = useState(false);
    const errors = usePage().props.errors as Record<string, string>;
    const offer = outcome.offer;
    const programme = outcome.programme;
    const fee = application.intake.acceptance_fee;
    const deadline = acceptBy(application, offer);
    const left = daysBetween(now, deadline);
    const waitlist = offer.kind === 'waitlist';
    const minutesLeft = Math.max(
        Math.floor((new Date(offer.expires_at).getTime() - new Date(now).getTime()) / 60_000),
        0,
    );
    const year = application.intake.academic_year;

    const proceed = () => {
        if (fee > 0) {
            onPay();
            return;
        }
        router.post(
            `/apply/applications/${application.id}/offer/acceptance`,
            {},
            { preserveScroll: true, onStart: () => setAccepting(true), onFinish: () => setAccepting(false) },
        );
    };

    const means: Array<[ReactNode, string]> = [
        [
            <Check key="c" className="size-4" />,
            t('apply.offer.means.place', { programme: local(programme ?? undefined), year: year?.name ?? '' }),
        ],
        [<Layers key="l" className="size-4" />, t('apply.offer.means.one')],
        ...(fee > 0
            ? ([
                  [<CreditCard key="p" className="size-4" />, t('apply.offer.means.fee', { amount: amount(fee) })],
              ] as Array<[ReactNode, string]>)
            : []),
        [<FileText key="f" className="size-4" />, t('apply.offer.means.originals')],
    ];

    return (
        <Layout
            aside={
                <Card title={t('apply.offer.fees.title', { year: year?.name ?? '' })}>
                    {fee > 0 ? (
                        <div className="flex items-center justify-between gap-3 rounded-lg border border-cobalt-200 bg-cobalt-50 px-3 py-3">
                            <span className="flex flex-col">
                                <span className="text-base font-semibold">{t('apply.offer.fees.acceptance')}</span>
                                <span className="text-sm text-cobalt-700">{t('apply.offer.fees.now')}</span>
                            </span>
                            <span className="text-md font-semibold tabular-nums">{amount(fee)}</span>
                        </div>
                    ) : (
                        <p className="text-base">{t('apply.offer.fees.none')}</p>
                    )}
                    <p className="text-sm text-text-muted">{t('apply.offer.fees.rest')}</p>
                </Card>
            }
        >
            {waitlist && (
                <section className="flex flex-col gap-4 rounded-xl border border-leaf-500/30 bg-leaf-50 p-4 md:p-5">
                    <span className="flex flex-col gap-1">
                        <span className="text-sm font-semibold text-leaf-700">{t('apply.offer.waitlist.news')}</span>
                        <span className="font-display text-xl font-semibold tracking-tight">
                            {t('apply.offer.waitlist.title')}
                        </span>
                        <span className="text-base">{t('apply.offer.waitlist.lead')}</span>
                    </span>
                    <div className="flex flex-col gap-3 rounded-lg bg-bg p-4">
                        <span className="text-xs font-semibold tracking-wide text-text-subtle uppercase">
                            {t('apply.offer.waitlist.timeLeft')}
                        </span>
                        <div className="grid grid-cols-2 gap-3">
                            {[
                                [Math.floor(minutesLeft / 60), t('apply.offer.waitlist.hours')],
                                [minutesLeft % 60, t('apply.offer.waitlist.minutes')],
                            ].map(([value, label]) => (
                                <span key={label} className="flex flex-col items-center rounded-lg bg-cobalt-50 py-3">
                                    <span className="font-display text-2xl font-semibold text-cobalt-700 tabular-nums">
                                        {value}
                                    </span>
                                    <span className="text-sm text-cobalt-700">{label}</span>
                                </span>
                            ))}
                        </div>
                        <span className="h-1.5 overflow-hidden rounded-full bg-sand-200">
                            <span
                                className="block h-full rounded-full bg-cobalt-600"
                                style={{
                                    width: `${Math.min(100, Math.max(0, 100 - (minutesLeft / (72 * 60)) * 100))}%`,
                                }}
                            />
                        </span>
                        <span className="text-base font-semibold">
                            {fee > 0
                                ? t('apply.offer.waitlist.payBy', { when: when(offer.expires_at) })
                                : t('apply.offer.waitlist.acceptBy', { when: when(offer.expires_at) })}
                        </span>
                        <span className="text-sm text-text-muted">{t('apply.offer.waitlist.shorter')}</span>
                    </div>
                </section>
            )}
            <ProgrammeCard
                application={application}
                outcome={outcome}
                badge={
                    !waitlist &&
                    left >= 0 && (
                        <span className="flex items-center gap-1.5 rounded-full bg-amber-50 px-2.5 py-0.5 text-xs font-semibold text-amber-700">
                            <span className="size-1.5 rounded-full bg-amber-500" aria-hidden />
                            {left === 0
                                ? t('apply.offer.lastDay')
                                : left === 1
                                  ? t('apply.offer.dayLeft')
                                  : t('apply.offer.daysLeft', { count: left })}
                        </span>
                    )
                }
            >
                <dl className="grid grid-cols-2 gap-3 md:grid-cols-4">
                    {programme && (
                        <Fact label={t('apply.decision.facts.level')}>
                            {t('apply.decision.facts.levelValue', {
                                level: programme.first_level,
                                count: programme.duration_years,
                            })}
                        </Fact>
                    )}
                    <Fact label={t('apply.offer.facts.faculty')}>{local(programme?.department?.faculty) || '—'}</Fact>
                    {year && <Fact label={t('apply.decision.facts.starts')}>{day(year.starts_on)}</Fact>}
                    <Fact label={t('apply.decision.acceptBy')}>
                        {waitlist ? when(offer.expires_at) : t('apply.offer.deadline', { date: day(deadline) })}
                    </Fact>
                </dl>
                <div className="flex flex-col gap-3 border-t border-border pt-4">
                    <h2 className="text-base font-semibold">{t('apply.offer.means.title')}</h2>
                    <ul className="flex flex-col gap-2.5">
                        {means.map(([icon, text]) => (
                            <li key={text} className="flex items-start gap-3 text-base">
                                <span className="mt-0.5 shrink-0 text-text-muted" aria-hidden>
                                    {icon}
                                </span>
                                {text}
                            </li>
                        ))}
                    </ul>
                </div>
            </ProgrammeCard>

            <section className="flex flex-col rounded-xl border border-border bg-bg">
                <label className="flex cursor-pointer items-start gap-3 p-4 md:p-5">
                    <input
                        type="checkbox"
                        checked={agreed}
                        onChange={(event) => setAgreed(event.target.checked)}
                        className="mt-0.5 size-4 shrink-0 accent-cobalt-600"
                    />
                    <span className="text-base">{t('apply.offer.agree', { year: year?.name ?? '' })}</span>
                </label>
                <footer className="flex flex-wrap items-center gap-3 border-t border-border bg-sand-50 px-4 py-3 md:px-5">
                    <span className="text-sm text-text-muted">
                        {fee > 0 ? t('apply.offer.nextPay') : t('apply.offer.nextFree')}
                    </span>
                    <Button
                        variant="primary"
                        className="ml-auto"
                        disabled={!agreed}
                        loading={accepting}
                        onClick={proceed}
                    >
                        {fee > 0 ? t('apply.decision.acceptPay', { amount: amount(fee) }) : t('apply.decision.accept')}
                    </Button>
                </footer>
            </section>
            {Object.values(errors)[0] && <p className="text-sm text-red-700">{Object.values(errors)[0]}</p>}
        </Layout>
    );
}

function AmountCard({ application, outcome }: { application: Props['application']; outcome: Props['outcome'] }) {
    const { t } = useTranslation();
    const amount = useAmount();
    const local = useLocalName();

    return (
        <Card>
            <span className="text-xs font-semibold tracking-wide text-text-subtle uppercase">
                {t('apply.offer.pay.amount')}
            </span>
            <span className="font-display text-2xl font-semibold tabular-nums">
                {amount(application.intake.acceptance_fee)}
            </span>
            <dl className="flex flex-col gap-2 border-t border-border pt-3 text-sm">
                <Row label={t('apply.offer.pay.for')}>{t('apply.offer.fees.acceptance')}</Row>
                <Row label={t('apply.offer.pay.programme')}>{local(outcome.programme ?? undefined)}</Row>
                {outcome.letter && (
                    <Row label={t('apply.offer.pay.offer')}>
                        <CodePill>{outcome.letter.reference}</CodePill>
                    </Row>
                )}
            </dl>
        </Card>
    );
}

function Row({ label, children }: { label: string; children: ReactNode }) {
    return (
        <div className="flex items-center justify-between gap-4">
            <dt className="text-text-muted">{label}</dt>
            <dd className="text-right font-medium">{children}</dd>
        </div>
    );
}

function Accepted({ application, applicant, outcome }: Omit<Props, 'now'>) {
    const { t } = useTranslation();
    const amount = useAmount();
    const when = useWhen();
    const local = useLocalName();
    const { institution } = usePage().props;
    const offer = outcome.offer;
    const payment = offer.payment?.status === 'succeeded' ? offer.payment : null;
    const year = application.intake.academic_year;

    return (
        <Layout
            aside={
                payment && (
                    <Card
                        title={t('apply.offer.fees.acceptance')}
                        aside={
                            <span className="flex items-center gap-1.5 rounded-full bg-leaf-50 px-2.5 py-0.5 text-xs font-semibold text-leaf-700">
                                <span className="size-1.5 rounded-full bg-current" aria-hidden />
                                {t('apply.offer.paid')}
                            </span>
                        }
                    >
                        <span className="font-display text-2xl font-semibold tabular-nums">
                            {amount(payment.amount)}
                        </span>
                        <dl className="flex flex-col gap-2 border-t border-border pt-3 text-sm">
                            <Row label={t('apply.offer.receipt')}>
                                <CodePill>{payment.number}</CodePill>
                            </Row>
                            {payment.reference && (
                                <Row
                                    label={t('apply.offer.transaction', { channel: t(channelNames[payment.channel]) })}
                                >
                                    <CodePill>{payment.reference}</CodePill>
                                </Row>
                            )}
                            {payment.phone && <Row label={t('apply.offer.paidFrom')}>{formatPhone(payment.phone)}</Row>}
                            {payment.paid_at && <Row label={t('apply.offer.paidOn')}>{when(payment.paid_at)}</Row>}
                        </dl>
                    </Card>
                )
            }
        >
            <section className="flex gap-4 rounded-xl border border-leaf-500/30 bg-leaf-50 p-4 md:p-6">
                <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-leaf-700 text-white">
                    <Check className="size-5" aria-hidden />
                </span>
                <span className="flex flex-col gap-1">
                    <span className="font-display text-xl font-semibold tracking-tight text-leaf-700">
                        {t('apply.offer.welcome', { institution: institution.name, name: applicant.name })}
                    </span>
                    <span className="text-base">
                        {payment
                            ? t('apply.offer.welcomePaid', {
                                  amount: amount(payment.amount),
                                  programme: local(outcome.programme ?? undefined),
                                  year: year?.name ?? '',
                              })
                            : t('apply.offer.welcomeFree', {
                                  programme: local(outcome.programme ?? undefined),
                                  year: year?.name ?? '',
                              })}
                    </span>
                </span>
            </section>
            <Card title={t('apply.offer.matriculation.title')}>
                <ol className="flex flex-col gap-3">
                    {(['originals', 'photo', 'medical'] as const).map((key, i) => (
                        <li key={key} className="flex items-start gap-3 text-base">
                            <span className="flex size-6 shrink-0 items-center justify-center rounded-full bg-cobalt-50 text-xs font-semibold text-cobalt-700">
                                {i + 1}
                            </span>
                            {t(`apply.offer.matriculation.${key}`)}
                        </li>
                    ))}
                </ol>
                <p className="flex items-start gap-2.5 rounded-lg bg-sand-50 px-3 py-2.5 text-sm text-text-muted">
                    <Users className="mt-0.5 size-4 shrink-0" aria-hidden />
                    {t('apply.offer.matriculation.account')}
                </p>
            </Card>
        </Layout>
    );
}

function Declined({ application, outcome }: Omit<Props, 'now' | 'applicant'>) {
    const { t } = useTranslation();
    const when = useWhen();
    const local = useLocalName();
    const offer = outcome.offer;

    return (
        <Layout>
            <section className="flex gap-4 rounded-xl border border-cobalt-200 bg-cobalt-50 p-4 md:p-5">
                <span className="flex size-9 shrink-0 items-center justify-center rounded-full bg-cobalt-600 text-white">
                    <Check className="size-4" aria-hidden />
                </span>
                <span className="flex flex-col gap-1">
                    <span className="text-base font-semibold text-cobalt-800">{t('apply.offer.declined.title')}</span>
                    <span className="text-base">
                        {t('apply.offer.declined.lead', { programme: local(outcome.programme ?? undefined) })}
                    </span>
                </span>
            </section>
            <Card title={t('apply.offer.declined.yours')}>
                <dl className="flex flex-col gap-2.5 text-base">
                    <Row label={t('apply.offer.pay.programme')}>{local(outcome.programme ?? undefined)}</Row>
                    {offer.declined_at && <Row label={t('apply.offer.declined.on')}>{when(offer.declined_at)}</Row>}
                    {offer.decline_reason && <Row label={t('apply.offer.declined.reason')}>{offer.decline_reason}</Row>}
                    <Row label={t('apply.offer.declined.charged')}>{t('apply.offer.declined.none')}</Row>
                </dl>
            </Card>
            <Card title={t('apply.offer.declined.changed')}>
                <p className="text-base">{t('apply.offer.declined.changedLead')}</p>
                <Button href={`/apply/applications/${application.id}`} className="self-start">
                    {t('apply.offer.back')}
                </Button>
            </Card>
        </Layout>
    );
}

function Lapsed({ application, outcome }: Omit<Props, 'now' | 'applicant'>) {
    const { t } = useTranslation();
    const day = useDay();
    const amount = useAmount();
    const fee = application.intake.acceptance_fee;
    const when = useWhen();
    const deadline = acceptBy(application, outcome.offer);
    const ended = outcome.offer.kind === 'waitlist' ? when(outcome.offer.expires_at) : day(deadline);

    return (
        <Layout>
            <section className="flex gap-4 rounded-xl border border-red-600/30 bg-red-50 p-4 md:p-5" role="status">
                <span className="flex size-9 shrink-0 items-center justify-center rounded-full bg-red-600 text-white">
                    <CircleAlert className="size-4" aria-hidden />
                </span>
                <span className="flex flex-col gap-1">
                    <span className="text-base font-semibold text-red-700">
                        {t('apply.offer.lapsed.title', { date: ended })}
                    </span>
                    <span className="text-base">
                        {fee > 0
                            ? t('apply.offer.lapsed.lead', { amount: amount(fee) })
                            : t('apply.offer.lapsed.leadFree')}
                    </span>
                </span>
            </section>
            <ProgrammeCard application={application} outcome={outcome} />
            <Card title={t('apply.offer.lapsed.what')}>
                <ul className="flex flex-col gap-2.5">
                    <li className="flex items-start gap-3 text-base">
                        <Clock className="mt-0.5 size-4 shrink-0 text-text-muted" aria-hidden />
                        {t('apply.offer.lapsed.paid')}
                    </li>
                    <li className="flex items-start gap-3 text-base">
                        <Info className="mt-0.5 size-4 shrink-0 text-text-muted" aria-hidden />
                        {t('apply.offer.lapsed.again')}
                    </li>
                </ul>
                <Button href={`/apply/applications/${application.id}`} className="self-start">
                    {t('apply.offer.back')}
                </Button>
            </Card>
        </Layout>
    );
}

function DeclineDialog({
    application,
    outcome,
    onClose,
}: {
    application: Props['application'];
    outcome: Props['outcome'];
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const local = useLocalName();
    const dialog = useRef<HTMLDialogElement>(null);
    const [reason, setReason] = useState('');
    const [sending, setSending] = useState(false);
    const errors = usePage().props.errors as Record<string, string>;

    useEffect(() => {
        if (!dialog.current?.open) dialog.current?.showModal();
    }, []);

    const facts: Array<[ReactNode, string]> = [
        [<Ban key="u" className="size-4" />, t('apply.offer.declineDialog.undo')],
        [<Users key="w" className="size-4" />, t('apply.offer.declineDialog.next')],
        [<CreditCard key="c" className="size-4" />, t('apply.offer.declineDialog.charge')],
    ];

    return (
        <dialog
            ref={dialog}
            aria-labelledby="decline-title"
            onCancel={(event) => {
                event.preventDefault();
                onClose();
            }}
            className="frost m-auto w-[460px] max-w-[calc(100vw-32px)] rounded-2xl p-6 text-text shadow-modal"
        >
            <div className="flex flex-col gap-5">
                <div className="flex items-start gap-3">
                    <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-red-600 text-white">
                        <CircleAlert className="size-5" aria-hidden />
                    </span>
                    <div className="flex flex-col gap-1">
                        <h2 id="decline-title" className="font-display text-xl font-semibold">
                            {t('apply.offer.declineDialog.title')}
                        </h2>
                        <span className="flex items-center gap-2 text-sm text-text-muted">
                            {outcome.letter && <CodePill>{outcome.letter.reference}</CodePill>}
                            {local(outcome.programme ?? undefined)}
                        </span>
                    </div>
                </div>
                <ul className="flex flex-col rounded-xl border border-border bg-bg text-base">
                    {facts.map(([icon, text], i) => (
                        <li
                            key={text}
                            className={cn(
                                'flex items-start gap-3 border-b border-sand-100 px-4 py-3 last:border-b-0',
                                i === 0 && 'font-semibold',
                            )}
                        >
                            <span
                                className={cn('mt-0.5 shrink-0', i === 0 ? 'text-red-700' : 'text-text-muted')}
                                aria-hidden
                            >
                                {icon}
                            </span>
                            {text}
                        </li>
                    ))}
                </ul>
                <label className="flex flex-col gap-1.5">
                    <span className="flex items-baseline justify-between text-sm font-semibold">
                        {t('apply.offer.declineDialog.why')}
                        <span className="text-xs font-normal text-text-subtle">
                            {t('apply.offer.declineDialog.optional')}
                        </span>
                    </span>
                    <textarea
                        value={reason}
                        onChange={(event) => setReason(event.target.value)}
                        maxLength={300}
                        rows={3}
                        placeholder={t('apply.offer.declineDialog.placeholder')}
                        className="rounded-md border border-border bg-bg px-3 py-2 text-base outline-none focus:border-cobalt-600"
                    />
                    {errors.reason && <span className="text-sm text-red-700">{errors.reason}</span>}
                </label>
                <div className="flex flex-col gap-2">
                    <Button
                        variant="danger"
                        loading={sending}
                        onClick={() =>
                            router.post(
                                `/apply/applications/${application.id}/offer/decline`,
                                { reason },
                                {
                                    preserveScroll: true,
                                    onStart: () => setSending(true),
                                    onFinish: () => setSending(false),
                                    onSuccess: onClose,
                                },
                            )
                        }
                    >
                        {t('apply.offer.declineDialog.confirm')}
                    </Button>
                    <Button onClick={onClose}>{t('apply.offer.declineDialog.keep')}</Button>
                </div>
            </div>
        </dialog>
    );
}
