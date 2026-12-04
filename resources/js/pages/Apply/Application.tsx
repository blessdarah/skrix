import { Head, router, usePage } from '@inertiajs/react';
import { Check, ChevronRight, Clock, Lock, Send } from 'lucide-react';
import { type ReactNode, useState } from 'react';

import {
    type Application as ApplicationRecord,
    ChoicesStep,
    DocumentList,
    DocumentsStep,
    ErrorLine,
    ExamStep,
    type Lists,
    PersonalStep,
    type Step,
    steps,
} from '@/components/Application';
import { FeeReceipt, FeeSummary, NextSteps, PayFee, WaitingForPhone } from '@/components/ApplicationFee';
import { AmendNote, AnswersHeader, ContactCard, StatusDashboard } from '@/components/ApplicationStatus';
import { DecisionLetter, type LetterContent } from '@/components/DecisionLetter';
import { Button } from '@/components/Button';
import { CodePill } from '@/components/Catalogue';
import { useAmount, useDay } from '@/components/Fees';
import { intakeTitle } from '@/components/Intakes';
import { ApplicantLayout } from '@/layouts/ApplicantLayout';
import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

interface Problem {
    step: Step;
    field: string;
    message: string;
}

interface Props {
    application: ApplicationRecord;
    problems: Problem[] | null;
    editable: boolean;
    today: string;
    lists: Lists;
    applicant: { name: string; phone: string | null };
    promptMinutes: number;
    amendable: boolean;
    withdrawable: boolean;
    reapply: boolean;
    letter: LetterContent | null;
}

const formSteps = steps.filter((s): s is Exclude<Step, 'submit'> => s !== 'submit');

function initialStep(): Step | null {
    const wanted = new URLSearchParams(window.location.search).get('step');

    return steps.includes(wanted as Step) ? (wanted as Step) : null;
}

export default function Application({
    application,
    applicant,
    problems,
    editable,
    today,
    lists,
    promptMinutes,
    amendable,
    withdrawable,
    reapply,
    letter,
}: Props) {
    const { t, locale } = useTranslation();
    const day = useDay();
    const amount = useAmount();
    const { flash, props } = usePage();
    const { institution } = props;
    const intake = application.intake;
    const missing = problems ?? [];
    const draft = application.status === 'draft';
    const payment = application.fee_payment;
    const waiting = draft && payment?.status === 'pending';
    const paid = !draft && payment?.status === 'succeeded';
    const [step, setStepState] = useState<Step | null>(() => (waiting ? 'submit' : initialStep()));
    const [paying, setPaying] = useState(
        () => draft && (payment?.status === 'failed' || payment?.status === 'expired') && initialStep() === 'submit',
    );
    const feeView = step === 'submit' && (waiting || paid || paying);
    const [answers, setAnswersState] = useState(
        () => new URLSearchParams(window.location.search).get('view') === 'answers',
    );
    const done = (s: Step) => !missing.some((p) => p.step === s);
    const ready = formSteps.every(done);
    const fee = intake.form_fee;
    const firstChoice = [...(application.choices ?? [])].sort((a, b) => a.rank - b.rank)[0]?.programme;
    const daysLeft = intake.closes_on
        ? Math.round(
              (new Date(`${intake.closes_on.slice(0, 10)}T00:00:00`).getTime() -
                  new Date(`${today.slice(0, 10)}T00:00:00`).getTime()) /
                  86_400_000,
          )
        : null;

    const setStep = (next: Step | null) => {
        setStepState(next);
        const url = new URL(window.location.href);
        if (next) url.searchParams.set('step', next);
        else url.searchParams.delete('step');
        window.history.replaceState(window.history.state, '', url);
        window.scrollTo({ top: 0 });
    };
    const setAnswers = (open: boolean, section?: string) => {
        setAnswersState(open);
        const url = new URL(window.location.href);
        if (open) url.searchParams.set('view', 'answers');
        else url.searchParams.delete('view');
        window.history.replaceState(window.history.state, '', url);
        window.setTimeout(() => {
            const target = section && document.getElementById(`answers-${section}`);
            if (target) target.scrollIntoView({ behavior: 'smooth', block: 'start' });
            else window.scrollTo({ top: 0 });
        });
    };
    const index = step ? steps.indexOf(step) : -1;
    const next = () => setStep(steps[index + 1] ?? null);
    const back = () => setStep(index > 0 ? steps[index - 1] : null);

    const stepName = (s: Step) =>
        s === 'submit' && fee > 0 ? t('apply.form.steps.pay', { amount: amount(fee) }) : t(`apply.form.steps.${s}`);
    const status = (s: Step): string => {
        if (s === 'submit' && !draft) return t('status.submitted');
        if (s === 'submit') return ready ? t('apply.form.status.review') : t('apply.form.status.locked');
        if (s === 'choices' && (application.choices?.length ?? 0) > 0) {
            return t('apply.form.status.choicesCount', {
                count: application.choices?.length ?? 0,
                max: intake.max_choices,
            });
        }
        if (s === 'documents') {
            const required = intake.documents.filter((d) => d.required);
            const uploaded = new Set((application.documents ?? []).map((d) => d.key));
            return t('apply.form.status.docsReady', {
                count: required.filter((d) => uploaded.has(d.key)).length,
                total: required.length,
            });
        }
        if (done(s)) return t('apply.form.status.done');
        return s === 'personal' ? t('apply.form.status.startHere') : t('apply.form.status.notStarted');
    };

    const stepProps = { application, editable, lists, onBack: back, onDone: next };
    const closing = !draft
        ? application.submitted_at && (
              <span className="flex items-center gap-1.5 text-sm text-leaf-700">
                  <Check className="size-3.5" aria-hidden />
                  {t('apply.form.submittedOn', { date: day(application.submitted_at.slice(0, 10)) })}
              </span>
          )
        : intake.closes_on &&
          (editable || waiting ? (
              <span className="flex items-center gap-1.5 text-sm font-semibold text-amber-700">
                  <Clock className="size-3.5" aria-hidden />
                  {t('apply.form.closes', { date: day(intake.closes_on) })} ·{' '}
                  {daysLeft === 0 ? t('apply.form.lastDay') : t('apply.form.daysLeft', { count: daysLeft ?? 0 })}
              </span>
          ) : (
              <span className="text-sm text-text-muted">
                  {t('apply.form.closedOn', { date: day(intake.closes_on) })}
              </span>
          ));

    if (!draft && step === null) {
        return (
            <>
                <Head title={answers ? t('apply.status.answersTitle') : t('apply.status.title')} />
                {answers ? (
                    <div className="mx-auto grid max-w-page items-start gap-6 lg:grid-cols-[minmax(0,1fr)_360px]">
                        <section className="flex min-w-0 flex-col gap-5">
                            <AnswersHeader application={application} onBack={() => setAnswers(false)} />
                            <Review
                                application={application}
                                problems={[]}
                                editable={false}
                                draft={false}
                                onEdit={setStep}
                                onBack={() => setAnswers(false)}
                                onPay={() => undefined}
                                amend={{ lists, amendable }}
                            />
                        </section>
                        <aside className="flex flex-col gap-4 lg:sticky lg:top-6">
                            <AmendNote application={application} amendable={amendable} />
                        </aside>
                    </div>
                ) : (
                    <>
                        {letter && (
                            <section className="mb-6 flex flex-col gap-3" aria-label={t('apply.letter.title')}>
                                <h2 className="text-md font-semibold text-text">{t('apply.letter.title')}</h2>
                                <DecisionLetter letter={letter} institution={institution.name} />
                            </section>
                        )}
                        <StatusDashboard
                            application={application}
                            applicant={applicant}
                            amendable={amendable}
                            withdrawable={withdrawable}
                            reapply={reapply}
                            today={today}
                            onAnswers={(section) => setAnswers(true, section)}
                        />
                    </>
                )}
            </>
        );
    }

    return (
        <>
            <Head title={step ? stepName(step) : t('apply.form.title')} />
            {step && (
                <div className="-mx-4 -mt-6 mb-5 flex flex-col gap-2 border-b border-border bg-bg px-4 py-3 md:hidden">
                    <span className="text-sm">
                        {t('apply.form.stepOf', { step: index + 1, total: steps.length })} ·{' '}
                        <span className="font-semibold">{stepName(step)}</span>
                    </span>
                    <span className="flex gap-1" aria-hidden>
                        {steps.map((s, i) => (
                            <span
                                key={s}
                                className={cn('h-1 grow rounded-full', i <= index ? 'bg-cobalt-600' : 'bg-sand-200')}
                            />
                        ))}
                    </span>
                </div>
            )}

            <div className="grid items-start gap-8 lg:grid-cols-[220px_minmax(0,1fr)_280px]">
                <aside className="hidden flex-col gap-4 lg:sticky lg:top-6 lg:flex">
                    <div className="flex flex-col gap-1.5">
                        {application.number && <CodePill className="self-start">{application.number}</CodePill>}
                        <span className="text-md font-semibold">{firstChoice?.name ?? t('apply.form.noChoice')}</span>
                    </div>
                    <ol className="flex flex-col gap-1">
                        {steps.map((s, i) => {
                            const current = s === step;
                            const complete = s === 'submit' ? !draft : done(s);
                            const locked = s === 'submit' && !ready && draft;

                            return (
                                <li key={s}>
                                    <button
                                        type="button"
                                        disabled={locked}
                                        onClick={() => setStep(s)}
                                        aria-current={current ? 'step' : undefined}
                                        className={cn(
                                            'flex w-full items-start gap-3 rounded-lg px-3 py-2 text-left transition',
                                            current
                                                ? 'bg-cobalt-50 shadow-[inset_0_0_0_1px_var(--color-cobalt-200)]'
                                                : 'hover:bg-sand-100',
                                            locked && 'cursor-not-allowed opacity-60 hover:bg-transparent',
                                        )}
                                    >
                                        <StepMark index={i} current={current} complete={complete} locked={locked} />
                                        <span className="flex min-w-0 flex-col">
                                            <span className="text-base font-medium">{stepName(s)}</span>
                                            {(current || complete) && (
                                                <span
                                                    className={cn(
                                                        'text-xs',
                                                        complete && !current ? 'text-leaf-700' : 'text-cobalt-700',
                                                    )}
                                                >
                                                    {current && !complete
                                                        ? t('apply.form.status.inProgress')
                                                        : status(s)}
                                                </span>
                                            )}
                                        </span>
                                    </button>
                                </li>
                            );
                        })}
                    </ol>
                    {closing && <div className="border-t border-border pt-4">{closing}</div>}
                </aside>

                <section className="flex min-w-0 flex-col gap-5">
                    {flash.status === 'applicationSubmitted' && (
                        <Banner
                            tone="success"
                            icon={<Check className="size-4" />}
                            title={t('apply.form.submittedTitle')}
                        >
                            {t('apply.form.submittedLead')}
                        </Banner>
                    )}
                    {!draft && flash.status !== 'applicationSubmitted' && !(step === 'submit' && paid) && (
                        <Banner tone="info" icon={<Send className="size-4" />} title={t('apply.form.submittedTitle')}>
                            {t('apply.form.submittedLead')}
                        </Banner>
                    )}
                    {draft && !editable && !waiting && (
                        <Banner tone="danger" icon={<Lock className="size-4" />} title={t('apply.form.closedTitle')}>
                            {t('apply.form.closedLead', {
                                intake: intakeTitle({ ...intake, programmes: undefined }, locale),
                                date: intake.closes_on ? day(intake.closes_on) : '—',
                            })}
                        </Banner>
                    )}

                    {step === null ? (
                        <Overview
                            application={application}
                            stepName={stepName}
                            status={status}
                            done={done}
                            ready={ready}
                            draft={draft}
                            closing={closing}
                            onOpen={setStep}
                        />
                    ) : (
                        <>
                            <div className={cn('flex flex-col gap-1.5', feeView && 'hidden')}>
                                <span className="hidden text-sm text-text-muted md:block">
                                    {t('apply.form.stepOf', { step: index + 1, total: steps.length })}
                                </span>
                                <span className="flex items-center gap-2 text-sm text-text-muted lg:hidden">
                                    {application.number && <CodePill>{application.number}</CodePill>}
                                    {firstChoice?.name}
                                </span>
                                <h1 className="font-display text-xl font-semibold tracking-tight md:text-2xl">
                                    {step === 'submit' ? t('apply.form.review.title') : stepName(step)}
                                </h1>
                                <p className="text-base text-text-muted md:text-md">
                                    {step === 'personal' && t('apply.form.personal.lead')}
                                    {step === 'choices' && t('apply.form.choices.lead', { max: intake.max_choices })}
                                    {step === 'exam' && t('apply.form.exam.lead')}
                                    {step === 'documents' && t('apply.form.documents.lead')}
                                    {step === 'submit' && t('apply.form.review.lead')}
                                </p>
                            </div>
                            {step === 'personal' && <PersonalStep {...stepProps} onBack={() => setStep(null)} />}
                            {step === 'choices' && <ChoicesStep {...stepProps} />}
                            {step === 'exam' && <ExamStep {...stepProps} />}
                            {step === 'documents' && <DocumentsStep {...stepProps} />}
                            {step === 'submit' && waiting && (
                                <WaitingForPhone application={application} minutes={promptMinutes} />
                            )}
                            {step === 'submit' && paid && (
                                <FeeReceipt application={application} onTrack={() => setStep(null)} />
                            )}
                            {step === 'submit' && paying && !waiting && !paid && (
                                <PayFee
                                    application={application}
                                    phone={applicant.phone}
                                    onBack={() => setPaying(false)}
                                />
                            )}
                            {step === 'submit' && !feeView && (
                                <Review
                                    onPay={() => {
                                        setPaying(true);
                                        window.scrollTo({ top: 0 });
                                    }}
                                    application={application}
                                    problems={missing}
                                    editable={editable}
                                    draft={draft}
                                    onEdit={setStep}
                                    onBack={back}
                                />
                            )}
                        </>
                    )}
                </section>

                <aside className="flex flex-col gap-4 lg:sticky lg:top-6">
                    {step === 'submit' && (waiting || paying) && !paid ? (
                        <FeeSummary application={application} applicant={applicant.name} />
                    ) : step === 'submit' && paid ? (
                        <NextSteps application={application} />
                    ) : (
                        <Aside step={step} application={application} />
                    )}
                </aside>
            </div>
        </>
    );
}

function StepMark({
    index,
    current,
    complete,
    locked,
}: {
    index: number;
    current: boolean;
    complete: boolean;
    locked: boolean;
}) {
    return (
        <span
            aria-hidden
            className={cn(
                'mt-0.5 flex size-5 shrink-0 items-center justify-center rounded-full text-[11px] font-semibold',
                current && 'border-2 border-cobalt-600 bg-bg text-cobalt-700',
                !current && complete && 'bg-leaf-50 text-leaf-700',
                !current && !complete && 'border border-sand-300 text-text-muted',
            )}
        >
            {locked ? (
                <Lock className="size-2.5" />
            ) : !current && complete ? (
                <Check className="size-3" strokeWidth={3} />
            ) : (
                index + 1
            )}
        </span>
    );
}

function Overview({
    application,
    stepName,
    status,
    done,
    ready,
    draft,
    closing,
    onOpen,
}: {
    application: ApplicationRecord;
    stepName: (s: Step) => string;
    status: (s: Step) => string;
    done: (s: Step) => boolean;
    ready: boolean;
    draft: boolean;
    closing: ReactNode;
    onOpen: (s: Step) => void;
}) {
    const { t } = useTranslation();
    const firstOpen = steps.find((s) => s !== 'submit' && !done(s)) ?? 'submit';

    return (
        <>
            <div className="flex flex-col gap-2">
                <span className="flex items-center gap-2 lg:hidden">
                    {application.number && <CodePill>{application.number}</CodePill>}
                </span>
                <h1 className="font-display text-xl font-semibold tracking-tight md:text-2xl">
                    {t('apply.form.title')}
                </h1>
                <p className="text-base text-text-muted md:text-md">{t('apply.form.lead')}</p>
                {closing && draft && (
                    <div className="self-start rounded-lg border border-amber-500/30 bg-amber-50 px-3 py-2 lg:hidden">
                        {closing}
                    </div>
                )}
            </div>
            <ol className="overflow-hidden rounded-xl border border-border bg-bg">
                {steps.map((s, i) => {
                    const locked = s === 'submit' && !ready && draft;
                    const complete = s === 'submit' ? !draft : done(s);
                    const first = draft && s === firstOpen;

                    return (
                        <li key={s} className="border-b border-sand-100 last:border-b-0">
                            <button
                                type="button"
                                disabled={locked}
                                onClick={() => onOpen(s)}
                                className="flex w-full items-center gap-3 px-4 py-4 text-left transition hover:bg-sand-50 disabled:cursor-not-allowed disabled:hover:bg-transparent"
                            >
                                <span
                                    aria-hidden
                                    className={cn(
                                        'flex size-7 shrink-0 items-center justify-center rounded-full text-sm font-semibold',
                                        first && 'bg-cobalt-600 text-white',
                                        !first && complete && 'bg-leaf-50 text-leaf-700',
                                        !first && !complete && 'bg-sand-100 text-text-muted',
                                    )}
                                >
                                    {locked ? (
                                        <Lock className="size-3" />
                                    ) : complete && !first ? (
                                        <Check className="size-3.5" strokeWidth={3} />
                                    ) : (
                                        i + 1
                                    )}
                                </span>
                                <span className={cn('flex min-w-0 grow flex-col', locked && 'opacity-60')}>
                                    <span className="text-md font-semibold">{stepName(s)}</span>
                                    <span className={cn('text-sm', first ? 'text-cobalt-700' : 'text-text-muted')}>
                                        {status(s)}
                                    </span>
                                </span>
                                {!locked &&
                                    (first ? (
                                        <span className="surface-primary shadow-primary hidden h-9 items-center rounded-md px-4 text-base font-semibold text-white md:inline-flex">
                                            {t('apply.form.start')}
                                        </span>
                                    ) : (
                                        <ChevronRight className="size-4 text-text-subtle" aria-hidden />
                                    ))}
                            </button>
                        </li>
                    );
                })}
            </ol>
            {draft && (
                <Button
                    variant="primary"
                    size="lg"
                    className="md:hidden"
                    disabled={firstOpen === 'submit' && !ready}
                    onClick={() => onOpen(firstOpen)}
                >
                    {t('apply.form.continueWith', { step: stepName(firstOpen) })}
                </Button>
            )}
        </>
    );
}

function Review({
    application,
    problems,
    editable,
    draft,
    onEdit,
    onBack,
    onPay,
    amend,
}: {
    application: ApplicationRecord;
    problems: Problem[];
    editable: boolean;
    draft: boolean;
    onEdit: (s: Step) => void;
    onBack: () => void;
    onPay: () => void;
    amend?: { lists: Lists; amendable: boolean };
}) {
    const { t } = useTranslation();
    const { auth, errors } = usePage().props as unknown as {
        auth: { user: { name: string } | null };
        errors: Record<string, string>;
    };
    const day = useDay();
    const amount = useAmount();
    const [confirmed, setConfirmed] = useState(!draft);
    const [sending, setSending] = useState(false);
    const intake = application.intake;
    const exam = application.exam;
    const choices = [...(application.choices ?? [])].sort((a, b) => a.rank - b.rank);
    const uploaded = new Map((application.documents ?? []).map((d) => [d.key, d]));
    const edit = (s: Step) => (editable ? () => onEdit(s) : undefined);
    const label = (prefix: string, value: string | null) => (value ? t(`${prefix}.${value}` as TranslationKey) : '—');

    return (
        <>
            {problems.length > 0 && draft && (
                <section className="flex flex-col gap-2 rounded-xl border border-red-600/30 bg-red-50 px-4 py-3">
                    <h2 className="text-base font-semibold text-red-700">{t('apply.form.review.missingTitle')}</h2>
                    <ul className="flex flex-col gap-1.5 text-base">
                        {problems.map((problem) => (
                            <li key={problem.step + problem.field} className="flex items-start justify-between gap-4">
                                <span>{problem.message}</span>
                                <button
                                    type="button"
                                    onClick={() => onEdit(problem.step)}
                                    className="shrink-0 text-sm font-semibold text-cobalt-700 hover:underline"
                                >
                                    {t(`apply.form.steps.${problem.step}`)}
                                </button>
                            </li>
                        ))}
                    </ul>
                </section>
            )}
            {Object.values(errors)[0] && <ErrorLine>{Object.values(errors)[0]}</ErrorLine>}

            <Summary title={`1 · ${t('apply.form.steps.personal')}`} onEdit={edit('personal')}>
                <Fact label={t('apply.form.review.name')}>{auth.user?.name}</Fact>
                <Fact label={t('apply.form.review.born')}>
                    {[
                        application.date_of_birth && day(application.date_of_birth),
                        label('apply.form.sexes', application.sex),
                        application.nationality &&
                            t(`apply.form.nationalities.${application.nationality}` as TranslationKey),
                    ]
                        .filter(Boolean)
                        .join(' · ')}
                </Fact>
                <Fact label={t('apply.form.review.origin')}>
                    {[
                        application.town_of_origin,
                        application.region_of_origin && label('apply.form.regions', application.region_of_origin),
                        application.id_type &&
                            `${label('apply.form.idTypes', application.id_type)} ···· ${application.id_last4}`,
                    ]
                        .filter(Boolean)
                        .join(' · ') || '—'}
                </Fact>
                {!amend && <Fact label={t('apply.form.review.address')}>{application.address ?? '—'}</Fact>}
                {!amend && (
                    <Fact label={t('apply.form.review.emergency')}>
                        {application.emergency_name
                            ? `${application.emergency_name} (${label('apply.form.relationships', application.emergency_relationship).toLowerCase()}) · ${application.emergency_phone}`
                            : '—'}
                    </Fact>
                )}
            </Summary>
            {amend && <ContactCard application={application} lists={amend.lists} amendable={amend.amendable} />}

            <Summary title={`2 · ${t('apply.form.steps.choices')}`} onEdit={edit('choices')}>
                {choices.length === 0 && <Fact label="—">—</Fact>}
                {choices.map((choice) => (
                    <Fact key={choice.id} label={t('apply.form.review.choice', { rank: choice.rank })}>
                        <span className="inline-flex flex-wrap items-center justify-end gap-2">
                            {choice.programme.name}
                            <CodePill>{choice.programme.code}</CodePill>
                        </span>
                    </Fact>
                ))}
            </Summary>

            <Summary title={`3 · ${t('apply.form.steps.exam')}`} onEdit={edit('exam')}>
                {!exam && <Fact label="—">—</Fact>}
                {exam?.kind === 'gce' && (
                    <>
                        <Fact label={t('apply.form.exam.aLevel')}>
                            {t('apply.form.exam.sessionOf', { year: exam.advanced.session })} · {exam.advanced.centre} ·{' '}
                            {(exam.advanced.subjects ?? []).map((s) => `${s.subject} ${s.grade}`).join(', ')}
                        </Fact>
                        <Fact label={t('apply.form.exam.oLevel')}>
                            {t('apply.form.exam.sessionOf', { year: exam.ordinary.session })} · {exam.ordinary.centre} ·{' '}
                            {(exam.ordinary.subjects ?? []).map((s) => `${s.subject} ${s.grade}`).join(', ')}
                        </Fact>
                    </>
                )}
                {exam?.kind === 'bac' && (
                    <>
                        <Fact label={t('apply.form.exam.bac')}>
                            {t('apply.form.exam.sessionOf', { year: exam.advanced.session })} ·{' '}
                            {t('apply.form.exam.series')} {exam.advanced.series} · {exam.advanced.centre} ·{' '}
                            {exam.advanced.average}/20 · {label('apply.form.exam.mentions', exam.advanced.mention)}
                        </Fact>
                        <Fact label={t('apply.form.exam.probatoire')}>
                            {t('apply.form.exam.sessionOf', { year: exam.ordinary.session })} ·{' '}
                            {t('apply.form.exam.series')} {exam.ordinary.series} · {exam.ordinary.centre}
                        </Fact>
                    </>
                )}
            </Summary>

            {amend ? (
                <section id="answers-documents" className="flex scroll-mt-6 flex-col gap-2">
                    <h2 className="text-base font-semibold">{`4 · ${t('apply.form.steps.documents')}`}</h2>
                    <DocumentList application={application} editable={amend.amendable} replaceOnly />
                </section>
            ) : (
                <Summary title={`4 · ${t('apply.form.steps.documents')}`} onEdit={edit('documents')}>
                    <Fact
                        label={t('apply.form.review.uploaded', {
                            count: intake.documents.filter((d) => uploaded.has(d.key)).length,
                            total: intake.documents.length,
                        })}
                    >
                        {intake.documents
                            .filter((d) => uploaded.has(d.key))
                            .map((d) => d.label)
                            .join(', ') || '—'}
                    </Fact>
                </Summary>
            )}

            {draft && editable && (
                <>
                    <label className="flex items-start gap-3 rounded-xl border border-border bg-bg p-4 text-base">
                        <input
                            type="checkbox"
                            checked={confirmed}
                            onChange={(event) => setConfirmed(event.target.checked)}
                            className="mt-0.5 size-4 shrink-0 accent-cobalt-600"
                        />
                        {t('apply.form.review.confirm')}
                    </label>
                    <footer className="sticky bottom-0 -mx-4 flex items-center gap-3 border-t border-border bg-bg/95 px-4 py-3 backdrop-blur md:static md:mx-0 md:border-0 md:bg-transparent md:p-0 md:backdrop-blur-none">
                        <Button onClick={onBack}>{t('apply.form.back')}</Button>
                        <Button
                            variant="primary"
                            className="grow md:ml-auto md:grow-0"
                            loading={sending}
                            disabled={!confirmed || problems.length > 0}
                            onClick={() =>
                                intake.form_fee > 0
                                    ? onPay()
                                    : router.post(
                                          `/apply/applications/${application.id}/submission`,
                                          {},
                                          {
                                              preserveScroll: true,
                                              onStart: () => setSending(true),
                                              onFinish: () => setSending(false),
                                          },
                                      )
                            }
                        >
                            {intake.form_fee > 0
                                ? t('apply.form.review.pay', { amount: amount(intake.form_fee) })
                                : t('apply.form.review.submit')}
                        </Button>
                    </footer>
                </>
            )}
        </>
    );
}

function Summary({ title, onEdit, children }: { title: string; onEdit?: () => void; children: ReactNode }) {
    const { t } = useTranslation();

    return (
        <section className="rounded-xl border border-border bg-bg">
            <header className="flex items-center justify-between px-4 pt-3.5 pb-1">
                <h2 className="text-base font-semibold">{title}</h2>
                {onEdit && (
                    <button
                        type="button"
                        onClick={onEdit}
                        className="text-sm font-semibold text-cobalt-700 hover:underline"
                    >
                        {t('apply.form.review.edit')}
                    </button>
                )}
            </header>
            <dl className="flex flex-col px-4 pb-2">{children}</dl>
        </section>
    );
}

function Fact({ label, children }: { label: string; children: ReactNode }) {
    return (
        <div className="grid gap-1 border-b border-sand-100 py-2.5 text-base last:border-b-0 sm:grid-cols-[160px_minmax(0,1fr)] sm:gap-4">
            <dt className="text-sm text-text-muted">{label}</dt>
            <dd className="min-w-0">{children}</dd>
        </div>
    );
}

function Banner({
    tone,
    icon,
    title,
    children,
}: {
    tone: 'success' | 'info' | 'danger';
    icon: ReactNode;
    title: string;
    children: ReactNode;
}) {
    return (
        <div
            role="status"
            className={cn(
                'flex items-start gap-3 rounded-xl border px-4 py-3',
                tone === 'success' && 'border-leaf-500/30 bg-leaf-50 text-leaf-700',
                tone === 'info' && 'border-cobalt-200 bg-cobalt-50 text-cobalt-800',
                tone === 'danger' && 'border-red-600/30 bg-red-50 text-red-700',
            )}
        >
            <span className="mt-0.5 shrink-0" aria-hidden>
                {icon}
            </span>
            <span className="flex flex-col gap-0.5">
                <span className="text-base font-semibold">{title}</span>
                <span className="text-sm text-text">{children}</span>
            </span>
        </div>
    );
}

function Aside({ step, application }: { step: Step | null; application: ApplicationRecord }) {
    const { t, locale } = useTranslation();
    const day = useDay();
    const amount = useAmount();
    const intake = application.intake;
    const card = (title: string, children: ReactNode, tone?: 'info') => (
        <section
            className={cn(
                'flex flex-col gap-2 rounded-xl border p-4 text-sm',
                tone === 'info' ? 'border-cobalt-200 bg-cobalt-50' : 'border-border bg-bg',
            )}
        >
            <h2 className={cn('text-base font-semibold', tone === 'info' && 'text-cobalt-800')}>{title}</h2>
            {children}
        </section>
    );

    if (step === 'choices') {
        return card(
            t('apply.form.choices.howTitle'),
            <>
                <p>
                    {t('apply.form.choices.how1', {
                        max: intake.max_choices,
                        intake: intake.name,
                    })}
                </p>
                <p>{t('apply.form.choices.how2')}</p>
                <p>{t('apply.form.choices.how3')}</p>
            </>,
            'info',
        );
    }
    if (step === 'documents') {
        return card(
            t('apply.form.documents.tipsTitle'),
            <ul className="flex flex-col gap-1.5 text-text-muted">
                {(['tip1', 'tip2', 'tip3', 'tip4'] as const).map((tip) => (
                    <li key={tip}>· {t(`apply.form.documents.${tip}`)}</li>
                ))}
            </ul>,
        );
    }
    if (step === 'submit') {
        return (
            <>
                {card(
                    t('apply.form.review.feeTitle'),
                    intake.form_fee > 0 ? (
                        <>
                            <span className="font-display text-xl font-semibold">{amount(intake.form_fee)} XAF</span>
                            <p className="text-text-muted">{t('apply.form.review.feeLead')}</p>
                        </>
                    ) : (
                        <p className="text-text-muted">{t('apply.form.review.noFee')}</p>
                    ),
                )}
                {card(
                    t('apply.form.review.nextTitle'),
                    <ol className="flex flex-col gap-1.5 text-text-muted">
                        <li>1. {t('apply.form.review.next1')}</li>
                        <li>2. {t('apply.form.review.next2')}</li>
                        {intake.letters_by && (
                            <li>3. {t('apply.form.review.next3', { date: day(intake.letters_by) })}</li>
                        )}
                    </ol>,
                )}
            </>
        );
    }
    if (step !== null) return null;

    return card(
        t('apply.form.needTitle'),
        <>
            <ul className="flex flex-col gap-1.5">
                {intake.documents
                    .filter((d) => d.required)
                    .map((d) => (
                        <li key={d.key}>· {locale === 'fr' && d.label_fr ? d.label_fr : d.label}</li>
                    ))}
                {intake.form_fee > 0 && <li>· {t('apply.start.fee', { amount: amount(intake.form_fee) })}</li>}
            </ul>
            <p className="text-text-muted">{t('apply.home.needFiles')}</p>
        </>,
    );
}

Application.layout = ApplicantLayout;
