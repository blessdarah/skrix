import { Head, Link, usePage } from '@inertiajs/react';
import { Check, ChevronLeft, FileText, GraduationCap, Info, Receipt, Smartphone } from 'lucide-react';
import { type ReactNode, useState } from 'react';

import type { Application } from '@/components/Application';
import { Card, StatusPill, WithdrawDialog } from '@/components/ApplicationStatus';
import { Button } from '@/components/Button';
import { CodePill } from '@/components/Catalogue';
import { useAmount, useDay } from '@/components/Fees';
import { formatPhone, type Payment, useWhen } from '@/components/Payments';
import { ApplicantLayout } from '@/layouts/ApplicantLayout';
import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

interface Programme {
    id: number;
    code: string;
    name: string;
    name_fr: string | null;
    duration_years: number;
    first_level: number;
    department?: { faculty?: { name: string; name_fr: string | null } };
}

export interface Offer {
    id: number;
    kind: 'place' | 'waitlist';
    status: 'pending' | 'accepted' | 'declined' | 'lapsed';
    expires_at: string;
    payment: Payment | null;
    accepted_at: string | null;
    declined_at: string | null;
    decline_reason: string | null;
    lapsed_at: string | null;
}

export interface Outcome {
    status: 'admitted' | 'waitlisted' | 'not_admitted';
    published_at: string | null;
    programme: Programme | null;
    rank: number;
    note: string;
    letter: { kind: string; reference: string; sent_at: string } | null;
    offer: Offer | null;
}

interface Props {
    application: Application & { intake: { academic_year?: { name: string; starts_on: string } } };
    applicant: { name: string; phone: string | null };
    outcome: Outcome;
    today: string;
}

export function useLocalName() {
    const { locale } = useTranslation();

    return (thing: { name: string; name_fr?: string | null } | undefined) =>
        thing ? (locale === 'fr' && thing.name_fr ? thing.name_fr : thing.name) : '';
}

export default function Decision({ application, applicant, outcome, today }: Props) {
    const { t } = useTranslation();
    const when = useWhen();
    const local = useLocalName();
    const path = `/apply/applications/${application.id}`;
    const intake = application.intake;

    return (
        <>
            <Head title={t('apply.decision.title')} />
            <div className="mx-auto flex max-w-page flex-col gap-6">
                <header className="flex flex-col gap-1.5">
                    <Link href={path} className="flex items-center gap-1 text-sm text-text-muted hover:text-text">
                        <ChevronLeft className="size-4" aria-hidden />
                        {t('apply.myApplication')}
                    </Link>
                    <div className="flex flex-wrap items-center gap-3">
                        <h1 className="font-display text-2xl font-semibold tracking-tight">
                            {t('apply.decision.title')}
                        </h1>
                        <StatusPill status={outcome.status} />
                    </div>
                    <span className="flex flex-wrap items-center gap-2 text-base text-text-muted">
                        {application.number && <CodePill>{application.number}</CodePill>}
                        {[
                            applicant.name,
                            local(intake),
                            outcome.published_at && t('apply.decision.published', { when: when(outcome.published_at) }),
                        ]
                            .filter(Boolean)
                            .join(' · ')}
                    </span>
                </header>

                {outcome.status === 'admitted' && (
                    <Admitted application={application} applicant={applicant} outcome={outcome} today={today} />
                )}
                {outcome.status === 'waitlisted' && (
                    <Waitlisted application={application} applicant={applicant} outcome={outcome} today={today} />
                )}
                {outcome.status === 'not_admitted' && (
                    <NotAdmitted application={application} applicant={applicant} outcome={outcome} today={today} />
                )}
            </div>
        </>
    );
}

Decision.layout = ApplicantLayout;

function daysUntil(day: string, today: string) {
    return Math.round(
        (new Date(`${day.slice(0, 10)}T00:00:00`).getTime() - new Date(`${today.slice(0, 10)}T00:00:00`).getTime()) /
            86_400_000,
    );
}

function Layout({ main, aside }: { main: ReactNode; aside: ReactNode }) {
    return (
        <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_360px]">
            <div className="flex min-w-0 flex-col gap-6">{main}</div>
            <aside className="flex flex-col gap-4 lg:sticky lg:top-6">{aside}</aside>
        </div>
    );
}

function LetterLink({ application, outcome }: { application: Application; outcome: Outcome }) {
    const { t } = useTranslation();

    if (!outcome.letter) {
        return (
            <p className="flex items-start gap-2.5 rounded-lg bg-sand-100 px-3 py-2.5 text-sm text-text-muted">
                <FileText className="mt-0.5 size-4 shrink-0" aria-hidden />
                {t('apply.decision.letterSoon')}
            </p>
        );
    }

    return (
        <Link
            href={`/apply/applications/${application.id}/letter`}
            className="flex items-center justify-center gap-2 rounded-md border border-border bg-bg px-4 py-2.5 text-base font-semibold text-text shadow-sm hover:bg-sand-50"
        >
            <FileText className="size-4" aria-hidden />
            {outcome.letter.kind === 'offer' ? t('apply.decision.viewOffer') : t('apply.decision.viewLetter')}
        </Link>
    );
}

type Section = Omit<Props, 'outcome'> & { outcome: Outcome };

function Admitted({ application, applicant, outcome, today }: Section) {
    const { t } = useTranslation();
    const day = useDay();
    const amount = useAmount();
    const local = useLocalName();
    const { institution } = usePage().props;
    const intake = application.intake;
    const programme = outcome.programme;
    const fee = intake.acceptance_fee;
    const acceptBy = intake.accept_by;
    const left = acceptBy ? daysUntil(acceptBy, today) : null;
    const year = intake.academic_year;

    return (
        <Layout
            main={
                <>
                    <section className="flex gap-4 rounded-xl border border-leaf-500/30 bg-leaf-50 p-4 md:p-6">
                        <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-leaf-700 text-white">
                            <Check className="size-5" aria-hidden />
                        </span>
                        <span className="flex flex-col gap-1.5">
                            <span className="text-sm font-semibold text-leaf-700">
                                {t('apply.decision.admitted.hello', { name: applicant.name })}
                            </span>
                            <span className="font-display text-xl font-semibold tracking-tight">
                                {outcome.rank > 0 && outcome.rank <= 3
                                    ? t('apply.decision.admitted.title', {
                                          choice: t(`apply.decision.rank.${outcome.rank}` as TranslationKey),
                                      })
                                    : t('apply.decision.admitted.titlePlain')}
                            </span>
                            <span className="text-base">
                                {t('apply.decision.admitted.lead', {
                                    institution: institution.name,
                                    programme: local(programme ?? undefined),
                                    year: year?.name ?? '',
                                })}
                                {acceptBy && ` ${t('apply.decision.admitted.keep', { date: day(acceptBy) })}`}
                            </span>
                        </span>
                    </section>

                    {programme && (
                        <Card>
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
                            <dl className="grid grid-cols-2 gap-4 border-t border-border pt-4 md:grid-cols-3">
                                <Fact label={t('apply.decision.facts.level')}>
                                    {t('apply.decision.facts.levelValue', {
                                        level: programme.first_level,
                                        count: programme.duration_years,
                                    })}
                                </Fact>
                                {year && <Fact label={t('apply.decision.facts.starts')}>{day(year.starts_on)}</Fact>}
                                {fee > 0 && <Fact label={t('apply.decision.facts.acceptanceFee')}>{amount(fee)}</Fact>}
                            </dl>
                        </Card>
                    )}

                    <Card title={t('apply.decision.next.title')}>
                        <ol className="grid gap-4 sm:grid-cols-3">
                            {[
                                {
                                    title:
                                        fee > 0 ? t('apply.decision.next.acceptPay') : t('apply.decision.next.accept'),
                                    note: [
                                        fee > 0 && amount(fee),
                                        acceptBy && t('apply.decision.next.by', { date: day(acceptBy) }),
                                    ]
                                        .filter(Boolean)
                                        .join(' '),
                                },
                                {
                                    title: t('apply.decision.next.matriculation'),
                                    note: t('apply.decision.next.originals'),
                                },
                                { title: t('apply.decision.next.classes'), note: year ? day(year.starts_on) : '' },
                            ].map((step, i) => (
                                <li key={step.title} className="flex gap-3 sm:flex-col">
                                    <span
                                        aria-hidden
                                        className={cn(
                                            'flex size-6 shrink-0 items-center justify-center rounded-full border-2',
                                            i === 0 ? 'border-cobalt-600' : 'border-sand-300',
                                        )}
                                    >
                                        {i === 0 && <span className="size-2 rounded-full bg-cobalt-600" />}
                                    </span>
                                    <span className="flex flex-col gap-0.5">
                                        <span
                                            className={cn(
                                                'text-base font-semibold',
                                                i === 0 ? 'text-cobalt-700' : 'font-medium',
                                            )}
                                        >
                                            {step.title}
                                        </span>
                                        {step.note && <span className="text-sm text-text-muted">{step.note}</span>}
                                    </span>
                                </li>
                            ))}
                        </ol>
                    </Card>
                </>
            }
            aside={
                <section className="flex flex-col gap-4 rounded-xl border border-border bg-bg p-5 shadow-sm">
                    {acceptBy && (
                        <div className="flex items-start justify-between gap-4">
                            <span className="flex flex-col gap-0.5">
                                <span className="text-xs font-semibold tracking-wide text-text-subtle uppercase">
                                    {t('apply.decision.acceptBy')}
                                </span>
                                <span className="text-md font-semibold">{day(acceptBy)}</span>
                            </span>
                            {left !== null && left >= 0 && (
                                <span className="flex flex-col items-end">
                                    <span className="font-display text-xl font-semibold text-cobalt-700 tabular-nums">
                                        {left}
                                    </span>
                                    <span className="text-xs text-text-muted">
                                        {left === 1 ? t('apply.decision.dayLeft') : t('apply.decision.daysLeft')}
                                    </span>
                                </span>
                            )}
                        </div>
                    )}
                    {fee > 0 && (
                        <div className="flex items-center justify-between border-t border-border pt-3 text-base">
                            <span className="font-semibold">{t('apply.decision.payNow')}</span>
                            <span className="font-semibold tabular-nums">{amount(fee)}</span>
                        </div>
                    )}
                    {outcome.offer && (
                        <Button
                            variant={outcome.offer.status === 'pending' ? 'primary' : undefined}
                            href={`/apply/applications/${application.id}/offer`}
                        >
                            {outcome.offer.status !== 'pending'
                                ? t(`apply.decision.offer.${outcome.offer.status}`)
                                : fee > 0
                                  ? t('apply.decision.acceptPay', { amount: amount(fee) })
                                  : t('apply.decision.accept')}
                        </Button>
                    )}
                    <LetterLink application={application} outcome={outcome} />
                </section>
            }
        />
    );
}

function Waitlisted({ application, applicant, outcome }: Section) {
    const { t } = useTranslation();
    const day = useDay();
    const when = useWhen();
    const amount = useAmount();
    const local = useLocalName();
    const [leaving, setLeaving] = useState(false);
    const intake = application.intake;
    const paid = application.fee_payment?.status === 'succeeded' ? application.fee_payment.amount : 0;

    return (
        <Layout
            main={
                <>
                    {outcome.offer && (
                        <section className="flex flex-col gap-3 rounded-xl border border-leaf-500/30 bg-leaf-50 p-4 md:p-6">
                            <span className="text-sm font-semibold text-leaf-700">
                                {t('apply.offer.waitlist.news')}
                            </span>
                            <span className="font-display text-xl font-semibold tracking-tight">
                                {outcome.offer.status === 'pending'
                                    ? t('apply.offer.waitlist.title')
                                    : t(`apply.decision.offer.${outcome.offer.status}` as TranslationKey)}
                            </span>
                            {outcome.offer.status === 'pending' && (
                                <span className="text-base">
                                    {t('apply.decision.waitlisted.offerBy', { when: when(outcome.offer.expires_at) })}
                                </span>
                            )}
                            <Button
                                variant={outcome.offer.status === 'pending' ? 'primary' : undefined}
                                href={`/apply/applications/${application.id}/offer`}
                                className="self-start"
                            >
                                {outcome.offer.status === 'pending'
                                    ? intake.acceptance_fee > 0
                                        ? t('apply.decision.acceptPay', { amount: amount(intake.acceptance_fee) })
                                        : t('apply.decision.accept')
                                    : t('apply.decision.waitlisted.viewOffer')}
                            </Button>
                        </section>
                    )}
                    <Card>
                        <span className="font-display text-xl font-semibold tracking-tight">
                            {t('apply.decision.waitlisted.title')}
                        </span>
                        <span className="text-base text-text-muted">
                            {t('apply.decision.waitlisted.lead', { programme: local(outcome.programme ?? undefined) })}
                        </span>
                    </Card>
                    <Card title={t('apply.decision.waitlisted.how')}>
                        <ol className="flex flex-col gap-4">
                            {[
                                intake.accept_by
                                    ? t('apply.decision.waitlisted.step1', { date: day(intake.accept_by) })
                                    : t('apply.decision.waitlisted.step1Plain'),
                                t('apply.decision.waitlisted.step2'),
                                intake.acceptance_fee > 0
                                    ? t('apply.decision.waitlisted.step3', { amount: amount(intake.acceptance_fee) })
                                    : t('apply.decision.waitlisted.step3Plain'),
                            ].map((text, i) => (
                                <li key={i} className="flex gap-3 text-base">
                                    <span className="flex size-6 shrink-0 items-center justify-center rounded-md bg-sand-100 text-sm font-semibold">
                                        {i + 1}
                                    </span>
                                    {text}
                                </li>
                            ))}
                        </ol>
                    </Card>
                    <section className="flex gap-3 rounded-xl border border-amber-200 bg-amber-50 p-4">
                        <span className="flex size-8 shrink-0 items-center justify-center rounded-md bg-amber-500 text-white">
                            <Smartphone className="size-4" aria-hidden />
                        </span>
                        <span className="flex flex-col gap-0.5">
                            <span className="text-base font-semibold text-amber-800">
                                {t('apply.decision.waitlisted.phone')}
                            </span>
                            <span className="text-sm text-text">
                                {t('apply.decision.waitlisted.phoneLead', { phone: formatPhone(applicant.phone) })}
                            </span>
                        </span>
                    </section>
                </>
            }
            aside={
                <>
                    <section className="flex flex-col gap-3 rounded-xl border border-border bg-bg p-5">
                        <LetterLink application={application} outcome={outcome} />
                    </section>
                    {outcome.offer?.status !== 'pending' && (
                        <Button
                            variant="ghost"
                            className="text-red-700 hover:bg-red-50"
                            onClick={() => setLeaving(true)}
                        >
                            {t('apply.decision.waitlisted.leave')}
                        </Button>
                    )}
                    {leaving && (
                        <WithdrawDialog application={application} paidAmount={paid} onClose={() => setLeaving(false)} />
                    )}
                </>
            }
        />
    );
}

function NotAdmitted({ application, applicant, outcome }: Section) {
    const { t } = useTranslation();
    const amount = useAmount();
    const local = useLocalName();
    const choices = [...(application.choices ?? [])].sort((a, b) => a.rank - b.rank);
    const payment = application.fee_payment?.status === 'succeeded' ? application.fee_payment : null;
    const faculty = local(outcome.programme?.department?.faculty);

    return (
        <Layout
            main={
                <>
                    <Card>
                        <span className="text-sm font-semibold text-text-muted">
                            {t('apply.decision.notAdmitted.hello', { name: applicant.name })}
                        </span>
                        <span className="font-display text-xl font-semibold tracking-tight">
                            {t('apply.decision.notAdmitted.title')}
                        </span>
                        <span className="text-base text-text-muted">
                            {faculty
                                ? t('apply.decision.notAdmitted.lead', { faculty })
                                : t('apply.decision.notAdmitted.leadPlain')}
                        </span>
                        {outcome.note && (
                            <div className="flex flex-col gap-1.5 rounded-lg border border-border bg-sand-50 p-4">
                                <span className="text-xs font-semibold tracking-wide text-text-subtle uppercase">
                                    {t('apply.decision.notAdmitted.reason')}
                                </span>
                                <span className="text-base font-medium whitespace-pre-line">{outcome.note}</span>
                            </div>
                        )}
                        <p className="flex items-start gap-2.5 rounded-lg bg-sand-100 px-3 py-2.5 text-sm">
                            <Info className="mt-0.5 size-4 shrink-0 text-text-muted" aria-hidden />
                            {t('apply.decision.notAdmitted.final')}
                        </p>
                    </Card>
                    <Card title={t('apply.decision.notAdmitted.choices')}>
                        <ol className="flex flex-col">
                            {choices.map((choice) => (
                                <li
                                    key={choice.id}
                                    className="flex items-center gap-3 border-b border-sand-100 py-3 last:border-b-0"
                                >
                                    <span className="flex size-7 shrink-0 items-center justify-center rounded-md bg-sand-100 text-sm font-semibold">
                                        {choice.rank}
                                    </span>
                                    <span className="grow text-base font-medium">{local(choice.programme)}</span>
                                    <CodePill>{choice.programme.code}</CodePill>
                                </li>
                            ))}
                        </ol>
                    </Card>
                </>
            }
            aside={
                <>
                    <section className="flex flex-col gap-3 rounded-xl border border-border bg-bg p-5">
                        <LetterLink application={application} outcome={outcome} />
                    </section>
                    {payment && (
                        <section className="flex items-center gap-3 rounded-xl border border-border bg-bg p-4">
                            <span className="flex size-9 shrink-0 items-center justify-center rounded-md bg-leaf-50 text-leaf-700">
                                <Receipt className="size-4" aria-hidden />
                            </span>
                            <span className="flex flex-col gap-0.5">
                                <span className="text-base font-semibold">{t('apply.decision.receipt')}</span>
                                <span className="flex flex-wrap items-center gap-2 text-sm text-text-muted">
                                    {amount(payment.amount)}
                                    {payment.reference && <CodePill>{payment.reference}</CodePill>}
                                </span>
                            </span>
                        </section>
                    )}
                </>
            }
        />
    );
}

function Fact({ label, children }: { label: string; children: ReactNode }) {
    return (
        <div className="flex flex-col gap-0.5">
            <dt className="text-xs font-semibold tracking-wide text-text-subtle uppercase">{label}</dt>
            <dd className="text-base font-medium">{children}</dd>
        </div>
    );
}
