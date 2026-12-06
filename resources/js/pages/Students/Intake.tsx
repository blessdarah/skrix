import { Head, router, useForm, usePage } from '@inertiajs/react';
import { CalendarDays, Check, CircleAlert, Clock, FileUser, Lock, Plus, Trash2 } from 'lucide-react';
import { type ReactNode, useState } from 'react';

import { Button } from '@/components/Button';
import { CodePill } from '@/components/Catalogue';
import { Modal } from '@/components/Drawer';
import { useAmount, useDay } from '@/components/Fees';
import { Field, TextArea, TextInput } from '@/components/Field';
import {
    type CatalogueProgramme,
    type Intake as IntakeRecord,
    type IntakeDocument,
    IntakeStatusBadge,
    intakesPath,
    intakeTitle,
    type Route,
} from '@/components/Intakes';
import { Breadcrumb } from '@/components/PageHeader';
import { Select } from '@/components/Select';
import { StudentsLayout } from '@/layouts/StaffLayout';
import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

type Step = 'dates' | 'programmes' | 'fee' | 'documents' | 'review';

const steps: Step[] = ['dates', 'programmes', 'fee', 'documents', 'review'];

interface Problem {
    step: Exclude<Step, 'review'>;
    field: string;
    message: string;
    warning: boolean;
}

interface Props {
    intake: IntakeRecord;
    catalogue: CatalogueProgramme[];
    window: { opens_at: string; closes_at: string } | null;
    problems: Problem[] | null;
    routes: Route[];
    today: string;
    canManage: boolean;
    deans: Record<string, string>;
    capAsks: Record<string, CapAsk>;
}

interface CapAsk {
    programme_id: number;
    requested_cap: number;
    status: 'pending' | 'returned';
    comment: string | null;
}

interface Choice {
    selected: boolean;
    places: string;
    route: Route;
    exam_on: string;
}

const dateFields = ['opens_on', 'closes_on', 'list_due_on', 'letters_by', 'accept_by'] as const;
type DateField = (typeof dateFields)[number];

const dateLabels: Record<DateField, TranslationKey> = {
    opens_on: 'intakes.opensOn',
    closes_on: 'intakes.closesOn',
    list_due_on: 'intakes.listDueOn',
    letters_by: 'intakes.lettersBy',
    accept_by: 'intakes.acceptBy',
};

const iso = (value: string | null) => (value ? value.slice(0, 10) : '');

export default function Intake({
    intake,
    catalogue,
    window,
    problems,
    routes,
    today,
    canManage,
    deans,
    capAsks,
}: Props) {
    const { t, locale } = useTranslation();
    const amount = useAmount();
    const day = useDay();
    const page = usePage();
    const errors = page.props.errors as Record<string, string>;
    const draft = intake.status === 'draft';
    const editable = canManage && draft;
    const datesEditable = canManage && (draft || intake.status === 'open');
    const path = `/staff/students/intakes/${intake.id}`;
    const all = problems ?? [];

    const [step, setStep] = useState<Step>(editable ? 'dates' : 'review');
    const [sending, setSending] = useState(false);
    const [confirm, setConfirm] = useState<'discard' | 'close' | null>(null);
    const [capFor, setCapFor] = useState<CatalogueProgramme | null>(null);
    const capRequest = useForm({ programme_id: 0, requested_cap: '', reason: '' });
    const [form, setForm] = useState(() => ({
        name: intake.name,
        name_fr: intake.name_fr ?? '',
        ...(Object.fromEntries(dateFields.map((field) => [field, iso(intake[field])])) as Record<DateField, string>),
        max_choices: intake.max_choices,
        form_fee: String(intake.form_fee),
        acceptance_fee: String(intake.acceptance_fee),
        documents: intake.documents,
    }));
    const [choices, setChoices] = useState<Record<number, Choice>>(() =>
        Object.fromEntries(
            catalogue.map((programme) => {
                const chosen = intake.programmes?.find((p) => p.programme_id === programme.id);

                return [
                    programme.id,
                    {
                        selected: Boolean(chosen),
                        places: chosen ? String(chosen.places) : '',
                        route: chosen?.route ?? 'on_file',
                        exam_on: iso(chosen?.exam_on ?? null),
                    },
                ];
            }),
        ),
    );

    const set = <K extends keyof typeof form>(key: K, value: (typeof form)[K]) =>
        setForm((current) => ({ ...current, [key]: value }));
    const choose = (id: number, change: Partial<Choice>) =>
        setChoices((current) => ({ ...current, [id]: { ...current[id], ...change } }));

    const chosen = catalogue.filter((programme) => choices[programme.id]?.selected);
    const totalPlaces = chosen.reduce((sum, programme) => sum + (Number(choices[programme.id].places) || 0), 0);
    const required = form.documents.filter((d) => d.required).length;
    const blocking = all.filter((p) => !p.warning);
    const at = steps.indexOf(step);
    const deanOf = (programme: CatalogueProgramme) => {
        const faculty = programme.department?.faculty;
        const name = faculty ? deans[faculty.id] : undefined;

        return faculty && name ? t('intakes.deanOf', { name, code: faculty.code }) : t('intakes.theDean');
    };
    const overCap = (programme: CatalogueProgramme) => {
        const places = Number(choices[programme.id]?.places) || 0;

        return choices[programme.id]?.selected && programme.approved_cap !== null && places > programme.approved_cap;
    };
    const askCap = (programme: CatalogueProgramme) => {
        capRequest.clearErrors();
        capRequest.setData({
            programme_id: programme.id,
            requested_cap: choices[programme.id].places,
            reason: '',
        });
        setCapFor(programme);
    };

    const payload = () => ({
        ...form,
        name_fr: form.name_fr.trim() || null,
        ...Object.fromEntries(dateFields.map((field) => [field, form[field] || null])),
        form_fee: Number(form.form_fee) || 0,
        acceptance_fee: Number(form.acceptance_fee) || 0,
    });
    const visit = { preserveScroll: true, onStart: () => setSending(true), onFinish: () => setSending(false) };
    const save = (then?: Step) => {
        const next = { ...visit, onSuccess: () => then && setStep(then) };
        if (step === 'programmes' && editable) {
            router.put(
                `${path}/programmes`,
                {
                    programmes: chosen.map((programme) => ({
                        programme_id: programme.id,
                        places: Number(choices[programme.id].places) || 0,
                        route: choices[programme.id].route,
                        exam_on: choices[programme.id].exam_on || null,
                    })),
                },
                next,
            );
        } else if (step !== 'review' && (editable || (step === 'dates' && datesEditable))) {
            router.put(path, payload(), next);
        } else if (then) {
            setStep(then);
        }
    };
    const opensLater = Boolean(form.opens_on && form.opens_on > today.slice(0, 10));

    const summaries: Record<Step, string> = {
        dates:
            form.opens_on && form.closes_on
                ? `${day(form.opens_on, false)} – ${day(form.closes_on)}`
                : t('intakes.datesTitle'),
        programmes: t('intakes.total', { count: chosen.length, places: amount(totalPlaces) }),
        fee: `${amount(Number(form.form_fee) || 0)} XAF`,
        documents: t('intakes.docsSummary', { required, optional: form.documents.length - required }),
        review: t('intakes.reviewLead').split('.')[0],
    };

    return (
        <>
            <Head title={intakeTitle(intake, locale)} />
            <div className="mx-auto flex w-full max-w-page flex-col gap-5 pb-10">
                <Breadcrumb
                    icon={<FileUser className="size-3.5" />}
                    crumbs={[
                        { label: t('staff.studentsPanel.title') },
                        { label: t('intakes.crumb'), href: intakesPath },
                        { label: draft ? t('intakes.open') : intake.code },
                    ]}
                />
                <header className="flex flex-wrap items-start justify-between gap-4">
                    <div className="flex flex-col gap-2">
                        <h1 className="font-display text-2xl font-semibold tracking-tight">
                            {intakeTitle(intake, locale)}
                        </h1>
                        <span className="flex flex-wrap items-center gap-2">
                            <CodePill>{intake.code}</CodePill>
                            <IntakeStatusBadge intake={intake} today={today} />
                        </span>
                    </div>
                    <div className="flex items-center gap-2">
                        {editable && (
                            <Button variant="ghost" onClick={() => setConfirm('discard')}>
                                {t('intakes.discard')}
                            </Button>
                        )}
                        {canManage && intake.status === 'open' && (
                            <Button variant="danger" onClick={() => setConfirm('close')}>
                                {t('intakes.close')}
                            </Button>
                        )}
                    </div>
                </header>

                {page.flash.status === 'intakeOpened' && form.opens_on && (
                    <Notice>{t('intakes.opened', { date: day(form.opens_on) })}</Notice>
                )}
                {page.flash.status === 'intakeClosed' && <Notice>{t('intakes.closedNotice')}</Notice>}
                {page.flash.status === 'capRequested' && <Notice>{t('intakes.capRequestedFlash')}</Notice>}
                {!draft && (
                    <p className="flex items-center gap-2 rounded-md bg-sand-100 px-4 py-3 text-base text-text-muted">
                        <Lock className="size-4" aria-hidden />
                        {intake.status === 'open' ? t('intakes.lockedOpen') : t('intakes.lockedClosed')}
                    </p>
                )}

                <div className="grid items-start gap-5 lg:grid-cols-[240px_minmax(0,1fr)]">
                    <ol className="flex flex-col gap-1 rounded-xl border border-border bg-sand-50 p-1.5">
                        {steps.map((key, index) => {
                            const stepProblems = all.filter((p) => p.step === key);
                            const blocked = stepProblems.some((p) => !p.warning);
                            const warned = stepProblems.length > 0 && !blocked;
                            const current = key === step;
                            const done = !current && !blocked && !warned && (index < at || !draft);

                            return (
                                <li key={key}>
                                    <button
                                        type="button"
                                        onClick={() => (current ? undefined : save(key))}
                                        aria-current={current ? 'step' : undefined}
                                        className={cn(
                                            'flex w-full items-start gap-3 rounded-lg px-3 py-2.5 text-left transition',
                                            current ? 'bg-bg shadow-raised' : 'hover:bg-white/60',
                                        )}
                                    >
                                        <span
                                            aria-hidden
                                            className={cn(
                                                'mt-0.5 flex size-5 shrink-0 items-center justify-center rounded-full text-[11px] font-semibold',
                                                current && 'bg-cobalt-600 text-white',
                                                done && 'bg-leaf-500 text-white',
                                                blocked && !current && 'bg-red-600 text-white',
                                                warned && !current && 'bg-amber-500 text-white',
                                                !current &&
                                                    !done &&
                                                    !blocked &&
                                                    !warned &&
                                                    'border border-sand-300 text-text-muted',
                                            )}
                                        >
                                            {done ? (
                                                <Check className="size-3" strokeWidth={3} />
                                            ) : blocked || warned ? (
                                                '!'
                                            ) : (
                                                index + 1
                                            )}
                                        </span>
                                        <span className="flex min-w-0 flex-col">
                                            <span className="text-base font-semibold">{t(`intakes.steps.${key}`)}</span>
                                            <span
                                                className={cn(
                                                    'truncate text-sm',
                                                    blocked
                                                        ? 'text-red-700'
                                                        : warned
                                                          ? 'text-amber-700'
                                                          : 'text-text-muted',
                                                )}
                                            >
                                                {blocked
                                                    ? stepProblems.filter((p) => !p.warning).length === 1
                                                        ? t('intakes.oneProblem')
                                                        : t('intakes.problemCount', {
                                                              count: stepProblems.filter((p) => !p.warning).length,
                                                          })
                                                    : warned
                                                      ? stepProblems[0].message
                                                      : summaries[key]}
                                            </span>
                                        </span>
                                    </button>
                                </li>
                            );
                        })}
                    </ol>

                    <section className="flex min-w-0 flex-col gap-4">
                        <p className="text-sm font-semibold text-cobalt-700">
                            {t('intakes.stepOf', { step: at + 1, total: steps.length })}
                        </p>
                        {step !== 'review' &&
                            all
                                .filter((p) => p.step === step && !p.warning && !errors[p.field])
                                .map((p) => <ErrorLine key={p.field + p.message}>{p.message}</ErrorLine>)}

                        {step === 'dates' && (
                            <StepBody title={t('intakes.datesTitle')} lead={t('intakes.datesLead')}>
                                <div className="grid gap-4 rounded-xl border border-border bg-bg p-5 sm:grid-cols-2">
                                    {dateFields.map((field) => (
                                        <Field
                                            key={field}
                                            label={t(dateLabels[field])}
                                            aside={
                                                field === 'opens_on' || field === 'closes_on'
                                                    ? undefined
                                                    : t('intakes.optional')
                                            }
                                            error={errors[field]}
                                        >
                                            {(props) => (
                                                <TextInput
                                                    id={props.id}
                                                    type="date"
                                                    invalid={props.invalid}
                                                    disabled={!datesEditable || (field === 'opens_on' && !draft)}
                                                    value={form[field]}
                                                    onChange={(event) => set(field, event.target.value)}
                                                />
                                            )}
                                        </Field>
                                    ))}
                                    <Field label={t('intakes.maxChoices')} error={errors.max_choices}>
                                        {(props) => (
                                            <Select
                                                id={props.id}
                                                disabled={!editable}
                                                value={form.max_choices}
                                                onChange={(value) => set('max_choices', value)}
                                                options={[1, 2, 3, 4, 5].map((n) => ({ value: n, label: String(n) }))}
                                            />
                                        )}
                                    </Field>
                                </div>
                                <Callout
                                    icon={<CalendarDays className="size-4" />}
                                    action={
                                        <Button size="sm" href="/staff/academics/calendar">
                                            {t('intakes.openCalendar')}
                                        </Button>
                                    }
                                >
                                    {window
                                        ? t('intakes.window', {
                                              year: intake.academic_year?.name ?? '',
                                              from: day(window.opens_at, false),
                                              to: day(window.closes_at),
                                          })
                                        : t('intakes.noWindow', { year: intake.academic_year?.name ?? '' })}
                                </Callout>
                            </StepBody>
                        )}

                        {step === 'programmes' && (
                            <StepBody
                                title={t('intakes.programmesTitle')}
                                lead={t('intakes.programmesLead')}
                                aside={
                                    <span className="flex flex-col items-end">
                                        <span className="text-xs text-text-muted">{t('intakes.totalPlaces')}</span>
                                        <span className="font-display text-xl font-semibold tabular-nums">
                                            {amount(totalPlaces)}
                                        </span>
                                    </span>
                                }
                            >
                                {errors.programmes && <ErrorLine>{errors.programmes}</ErrorLine>}
                                <div className="overflow-hidden rounded-xl border border-border bg-bg">
                                    <div className="hidden grid-cols-[28px_minmax(0,1fr)_220px_96px_110px] gap-4 border-b border-border px-4 py-2.5 text-xs font-semibold tracking-caps text-text-muted uppercase md:grid">
                                        <span />
                                        <span>{t('intakes.programme')}</span>
                                        <span>{t('intakes.route')}</span>
                                        <span className="text-right">{t('intakes.approvedCap')}</span>
                                        <span className="text-right">{t('intakes.places')}</span>
                                    </div>
                                    <ul>
                                        {catalogue.map((programme, index) => {
                                            const choice = choices[programme.id];
                                            const position = chosen.findIndex((p) => p.id === programme.id);
                                            const above = overCap(programme);
                                            const ask = capAsks[programme.id];
                                            const error =
                                                (position >= 0
                                                    ? (errors[`programmes.${position}.places`] ??
                                                      errors[`programmes.${position}.route`] ??
                                                      errors[`programmes.${position}`])
                                                    : undefined) ??
                                                (above
                                                    ? t('intakes.overCap', {
                                                          places: amount(Number(choice.places)),
                                                          cap: amount(programme.approved_cap ?? 0),
                                                          who: deanOf(programme),
                                                      })
                                                    : undefined);

                                            return (
                                                <li
                                                    key={programme.id}
                                                    className={cn(
                                                        'grid grid-cols-[28px_minmax(0,1fr)] items-center gap-x-4 gap-y-2 border-b border-sand-100 px-4 py-3 last:border-b-0 md:grid-cols-[28px_minmax(0,1fr)_220px_96px_110px]',
                                                        error && 'shadow-[inset_3px_0_0_var(--color-red-600)]',
                                                        index % 2 === 1 && 'bg-sand-25/50',
                                                    )}
                                                >
                                                    <input
                                                        type="checkbox"
                                                        aria-label={programme.name}
                                                        disabled={!editable}
                                                        checked={choice.selected}
                                                        onChange={(event) =>
                                                            choose(programme.id, { selected: event.target.checked })
                                                        }
                                                        className="size-4 accent-cobalt-600"
                                                    />
                                                    <span className="flex min-w-0 flex-wrap items-center gap-2">
                                                        <span className="font-semibold">{programme.name}</span>
                                                        <CodePill>{programme.code}</CodePill>
                                                        {programme.department?.faculty && (
                                                            <span className="w-full text-sm text-text-muted">
                                                                {programme.department.faculty.name}
                                                            </span>
                                                        )}
                                                    </span>
                                                    {choice.selected ? (
                                                        <>
                                                            <span className="col-start-2 flex flex-col gap-1.5 md:col-start-auto">
                                                                <Select
                                                                    aria-label={t('intakes.route')}
                                                                    disabled={!editable}
                                                                    value={choice.route}
                                                                    onChange={(route) =>
                                                                        choose(programme.id, { route })
                                                                    }
                                                                    options={routes.map((route) => ({
                                                                        value: route,
                                                                        label: t(`intakes.routes.${route}`),
                                                                    }))}
                                                                />
                                                                {choice.route === 'concours' && (
                                                                    <TextInput
                                                                        type="date"
                                                                        aria-label={t('intakes.examOn')}
                                                                        disabled={!editable}
                                                                        value={choice.exam_on}
                                                                        onChange={(event) =>
                                                                            choose(programme.id, {
                                                                                exam_on: event.target.value,
                                                                            })
                                                                        }
                                                                    />
                                                                )}
                                                            </span>
                                                            <span className="col-start-2 text-sm text-text-muted tabular-nums md:col-start-auto md:text-right">
                                                                <span className="md:hidden">
                                                                    {t('intakes.approvedCap')}:{' '}
                                                                </span>
                                                                {programme.approved_cap === null
                                                                    ? '—'
                                                                    : amount(programme.approved_cap)}
                                                            </span>
                                                            <TextInput
                                                                aria-label={t('intakes.places')}
                                                                inputMode="numeric"
                                                                disabled={!editable}
                                                                invalid={Boolean(error)}
                                                                value={choice.places}
                                                                onChange={(event) =>
                                                                    choose(programme.id, {
                                                                        places: event.target.value.replace(/\D/g, ''),
                                                                    })
                                                                }
                                                                className="col-start-2 text-right md:col-start-auto [&_input]:text-right"
                                                            />
                                                        </>
                                                    ) : (
                                                        <span className="col-start-2 text-sm text-text-muted md:col-span-3 md:col-start-auto">
                                                            {t('intakes.notInIntake')}
                                                        </span>
                                                    )}
                                                    {error && (
                                                        <div className="col-span-full flex flex-wrap items-start justify-between gap-x-4 gap-y-1 pl-11">
                                                            <p className="flex items-start gap-1.5 text-sm text-red-700">
                                                                <CircleAlert
                                                                    className="mt-0.5 size-3.5 shrink-0"
                                                                    aria-hidden
                                                                />
                                                                {error}
                                                            </p>
                                                            {above && editable && ask?.status !== 'pending' && (
                                                                <button
                                                                    type="button"
                                                                    onClick={() => askCap(programme)}
                                                                    className="text-sm font-semibold text-primary hover:underline"
                                                                >
                                                                    {t('intakes.requestCap')}
                                                                </button>
                                                            )}
                                                        </div>
                                                    )}
                                                    {choice.selected && ask && (
                                                        <p className="col-span-full flex items-start gap-1.5 pl-11 text-sm text-text-muted">
                                                            <Clock className="mt-0.5 size-3.5 shrink-0" aria-hidden />
                                                            <span>
                                                                {ask.status === 'pending'
                                                                    ? t('intakes.capWaiting', {
                                                                          cap: amount(ask.requested_cap),
                                                                      })
                                                                    : t('intakes.capReturned', {
                                                                          cap: amount(ask.requested_cap),
                                                                      })}
                                                                {ask.status === 'returned' && ask.comment && (
                                                                    <> “{ask.comment}”</>
                                                                )}
                                                            </span>
                                                        </p>
                                                    )}
                                                </li>
                                            );
                                        })}
                                    </ul>
                                </div>
                            </StepBody>
                        )}

                        {step === 'fee' && (
                            <StepBody title={t('intakes.feeTitle')} lead={t('intakes.feeLead')}>
                                <div className="grid gap-4 rounded-xl border border-border bg-bg p-5 sm:grid-cols-2">
                                    {(['form_fee', 'acceptance_fee'] as const).map((field) => (
                                        <Field
                                            key={field}
                                            label={t(
                                                field === 'form_fee' ? 'intakes.formFee' : 'intakes.acceptanceFee',
                                            )}
                                            hint={t('intakes.perApplicant')}
                                            error={errors[field]}
                                        >
                                            {(props) => (
                                                <TextInput
                                                    id={props.id}
                                                    inputMode="numeric"
                                                    disabled={!editable}
                                                    invalid={props.invalid}
                                                    value={form[field]}
                                                    onChange={(event) =>
                                                        set(field, event.target.value.replace(/\D/g, ''))
                                                    }
                                                    leading={<span className="text-sm">XAF</span>}
                                                />
                                            )}
                                        </Field>
                                    ))}
                                </div>
                            </StepBody>
                        )}

                        {step === 'documents' && (
                            <StepBody title={t('intakes.documentsTitle')} lead={t('intakes.documentsLead')}>
                                {errors.documents && <ErrorLine>{errors.documents}</ErrorLine>}
                                <Documents
                                    documents={form.documents}
                                    editable={editable}
                                    onChange={(documents) => set('documents', documents)}
                                />
                            </StepBody>
                        )}

                        {step === 'review' && (
                            <StepBody title={t('intakes.reviewTitle')} lead={t('intakes.reviewLead')}>
                                {blocking.length > 0 ? (
                                    <ProblemList
                                        title={t('intakes.fixFirst')}
                                        problems={blocking}
                                        tone="red"
                                        onGo={setStep}
                                    />
                                ) : (
                                    draft && <Notice>{t('intakes.nothingToFix')}</Notice>
                                )}
                                {all.some((p) => p.warning) && (
                                    <ProblemList
                                        title={t('intakes.warnings')}
                                        problems={all.filter((p) => p.warning)}
                                        tone="amber"
                                        onGo={setStep}
                                    />
                                )}
                                <div className="grid gap-4 md:grid-cols-2">
                                    <Card
                                        title={t('intakes.steps.dates')}
                                        onEdit={editable ? () => setStep('dates') : undefined}
                                    >
                                        {dateFields.map((field) => (
                                            <Fact key={field} label={t(dateLabels[field])}>
                                                {form[field] ? day(form[field]) : '—'}
                                            </Fact>
                                        ))}
                                    </Card>
                                    <Card
                                        title={t('intakes.steps.fee')}
                                        onEdit={editable ? () => setStep('fee') : undefined}
                                    >
                                        <Fact label={t('intakes.formFee')}>
                                            {amount(Number(form.form_fee) || 0)} XAF
                                        </Fact>
                                        <Fact label={t('intakes.acceptanceFee')}>
                                            {amount(Number(form.acceptance_fee) || 0)} XAF
                                        </Fact>
                                        <Fact label={t('intakes.maxChoices')}>{form.max_choices}</Fact>
                                    </Card>
                                    <Card
                                        title={t('intakes.steps.programmes')}
                                        onEdit={editable ? () => setStep('programmes') : undefined}
                                    >
                                        {chosen.length === 0 && <Fact label={t('intakes.none')}>—</Fact>}
                                        {chosen.map((programme) => (
                                            <Fact key={programme.id} label={programme.name}>
                                                {t(`intakes.routes.${choices[programme.id].route}`)} ·{' '}
                                                {amount(Number(choices[programme.id].places) || 0)}
                                            </Fact>
                                        ))}
                                    </Card>
                                    <Card
                                        title={t('intakes.steps.documents')}
                                        onEdit={editable ? () => setStep('documents') : undefined}
                                    >
                                        {form.documents.map((document) => (
                                            <Fact key={document.key || document.label} label={document.label}>
                                                {document.required ? t('intakes.required') : t('intakes.optionalDoc')}
                                            </Fact>
                                        ))}
                                    </Card>
                                </div>
                            </StepBody>
                        )}

                        {(editable || (datesEditable && step === 'dates')) && (
                            <footer className="flex flex-wrap items-center justify-end gap-3 pt-2">
                                {step === 'review' ? (
                                    <>
                                        <p className="mr-auto flex min-w-60 flex-1 items-start gap-2 text-sm text-text-muted">
                                            <Lock className="mt-0.5 size-3.5 shrink-0" aria-hidden />
                                            {t('intakes.openNote')}
                                        </p>
                                        <Button onClick={() => setStep('documents')}>{t('intakes.back')}</Button>
                                        <Button
                                            variant="primary"
                                            disabled={blocking.length > 0}
                                            loading={sending}
                                            onClick={() => router.post(`${path}/opening`, {}, visit)}
                                        >
                                            {opensLater
                                                ? t('intakes.openOn', { date: day(form.opens_on) })
                                                : t('intakes.openNow')}
                                        </Button>
                                    </>
                                ) : draft ? (
                                    <>
                                        {at > 0 && (
                                            <Button onClick={() => save(steps[at - 1])}>{t('intakes.back')}</Button>
                                        )}
                                        <Button variant="primary" loading={sending} onClick={() => save(steps[at + 1])}>
                                            {t('intakes.continue')}
                                        </Button>
                                    </>
                                ) : (
                                    <Button variant="primary" loading={sending} onClick={() => save()}>
                                        {t('intakes.save')}
                                    </Button>
                                )}
                            </footer>
                        )}
                    </section>
                </div>
            </div>

            <Modal
                open={confirm !== null}
                onClose={() => setConfirm(null)}
                title={confirm === 'close' ? t('intakes.closeTitle') : t('intakes.discardTitle')}
                actions={
                    <>
                        <Button onClick={() => setConfirm(null)}>{t('common.cancel')}</Button>
                        <Button
                            variant="danger"
                            loading={sending}
                            onClick={() =>
                                confirm === 'close'
                                    ? router.post(
                                          `${path}/closure`,
                                          {},
                                          { ...visit, onSuccess: () => setConfirm(null) },
                                      )
                                    : router.delete(path, visit)
                            }
                        >
                            {confirm === 'close' ? t('intakes.close') : t('intakes.discard')}
                        </Button>
                    </>
                }
            >
                {confirm === 'close'
                    ? t('intakes.closeLead')
                    : t('intakes.discardLead', { name: intakeTitle(intake, locale) })}
            </Modal>

            <Modal
                open={capFor !== null}
                onClose={() => setCapFor(null)}
                width={460}
                title={t('intakes.capTitle', { code: capFor?.code ?? '' })}
                subtitle={capFor?.name}
                actions={
                    <>
                        <Button onClick={() => setCapFor(null)}>{t('common.cancel')}</Button>
                        <Button
                            variant="primary"
                            loading={capRequest.processing}
                            onClick={() => {
                                capRequest.transform((data) => ({
                                    ...data,
                                    requested_cap: Number(data.requested_cap) || 0,
                                    reason: data.reason.trim() || null,
                                }));
                                capRequest.post(`${path}/cap-requests`, {
                                    preserveScroll: true,
                                    onSuccess: () => setCapFor(null),
                                });
                            }}
                        >
                            {t('intakes.capSend')}
                        </Button>
                    </>
                }
            >
                {capFor && (
                    <div className="flex flex-col gap-4 text-text">
                        <p className="text-text-muted">{t('intakes.capLead', { who: deanOf(capFor) })}</p>
                        <div className="grid grid-cols-2 gap-3">
                            <div className="flex flex-col gap-1 rounded-lg border border-border bg-bg px-3.5 py-3">
                                <span className="text-xs font-semibold tracking-caps text-text-muted uppercase">
                                    {t('intakes.capNow')}
                                </span>
                                <span className="text-lg font-semibold tabular-nums">
                                    {capFor.approved_cap === null ? t('intakes.capNone') : amount(capFor.approved_cap)}
                                </span>
                            </div>
                            <Field label={t('intakes.capWanted')} error={capRequest.errors.requested_cap}>
                                {(f) => (
                                    <TextInput
                                        id={f.id}
                                        invalid={f.invalid}
                                        inputMode="numeric"
                                        value={capRequest.data.requested_cap}
                                        onChange={(event) =>
                                            capRequest.setData('requested_cap', event.target.value.replace(/\D/g, ''))
                                        }
                                    />
                                )}
                            </Field>
                        </div>
                        <Field label={t('intakes.capReason')} error={capRequest.errors.reason}>
                            {(f) => (
                                <TextArea
                                    id={f.id}
                                    invalid={f.invalid}
                                    maxLength={1000}
                                    value={capRequest.data.reason}
                                    onChange={(event) => capRequest.setData('reason', event.target.value)}
                                />
                            )}
                        </Field>
                        {capRequest.errors.programme_id && (
                            <p className="text-sm text-danger">{capRequest.errors.programme_id}</p>
                        )}
                    </div>
                )}
            </Modal>
        </>
    );
}

function StepBody({
    title,
    lead,
    aside,
    children,
}: {
    title: string;
    lead: string;
    aside?: ReactNode;
    children: ReactNode;
}) {
    return (
        <>
            <div className="flex items-start justify-between gap-4">
                <div className="flex flex-col gap-1">
                    <h2 className="text-lg font-semibold">{title}</h2>
                    <p className="text-base text-text-muted">{lead}</p>
                </div>
                {aside}
            </div>
            {children}
        </>
    );
}

function Documents({
    documents,
    editable,
    onChange,
}: {
    documents: IntakeDocument[];
    editable: boolean;
    onChange: (documents: IntakeDocument[]) => void;
}) {
    const { t } = useTranslation();
    const update = (index: number, change: Partial<IntakeDocument>) =>
        onChange(documents.map((document, i) => (i === index ? { ...document, ...change } : document)));

    return (
        <div className="overflow-hidden rounded-xl border border-border bg-bg">
            <div className="hidden grid-cols-[minmax(0,1fr)_minmax(0,1fr)_120px_36px] gap-3 border-b border-border px-4 py-2.5 text-xs font-semibold tracking-caps text-text-muted uppercase md:grid">
                <span>{t('intakes.labelEn')}</span>
                <span>{t('intakes.labelFr')}</span>
                <span>{t('intakes.required')}</span>
                <span />
            </div>
            <ul>
                {documents.map((document, index) => (
                    <li
                        key={index}
                        className="grid grid-cols-1 items-center gap-3 border-b border-sand-100 px-4 py-3 md:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_120px_36px]"
                    >
                        <TextInput
                            aria-label={t('intakes.labelEn')}
                            disabled={!editable}
                            maxLength={120}
                            value={document.label}
                            onChange={(event) => update(index, { label: event.target.value })}
                        />
                        <TextInput
                            aria-label={t('intakes.labelFr')}
                            disabled={!editable}
                            maxLength={120}
                            invalid={!document.label_fr.trim()}
                            value={document.label_fr}
                            onChange={(event) => update(index, { label_fr: event.target.value })}
                        />
                        <label className="flex items-center gap-2 text-base">
                            <input
                                type="checkbox"
                                disabled={!editable}
                                checked={document.required}
                                onChange={(event) => update(index, { required: event.target.checked })}
                                className="size-4 accent-cobalt-600"
                            />
                            {t('intakes.required')}
                        </label>
                        {editable && (
                            <button
                                type="button"
                                aria-label={t('intakes.remove')}
                                onClick={() => onChange(documents.filter((_, i) => i !== index))}
                                className="flex size-9 items-center justify-center rounded-md text-text-muted hover:bg-red-50 hover:text-red-700"
                            >
                                <Trash2 className="size-4" />
                            </button>
                        )}
                    </li>
                ))}
            </ul>
            {editable && (
                <div className="px-4 py-3">
                    <Button
                        size="sm"
                        variant="ghost"
                        icon={<Plus className="size-4" />}
                        onClick={() => onChange([...documents, { key: '', label: '', label_fr: '', required: true }])}
                    >
                        {t('intakes.addDocument')}
                    </Button>
                </div>
            )}
        </div>
    );
}

function Card({ title, onEdit, children }: { title: string; onEdit?: () => void; children: ReactNode }) {
    const { t } = useTranslation();

    return (
        <section className="rounded-xl border border-border bg-bg">
            <header className="flex items-center justify-between border-b border-border px-4 py-3">
                <h3 className="text-md font-semibold">{title}</h3>
                {onEdit && (
                    <button
                        type="button"
                        onClick={onEdit}
                        className="text-sm font-semibold text-cobalt-700 hover:underline"
                    >
                        {t('intakes.edit')}
                    </button>
                )}
            </header>
            <dl className="flex flex-col px-4 py-1">{children}</dl>
        </section>
    );
}

function Fact({ label, children }: { label: string; children: ReactNode }) {
    return (
        <div className="flex justify-between gap-4 border-b border-sand-100 py-2.5 text-base last:border-b-0">
            <dt className="min-w-0 truncate">{label}</dt>
            <dd className="shrink-0 text-right text-text-muted">{children}</dd>
        </div>
    );
}

function ProblemList({
    title,
    problems,
    tone,
    onGo,
}: {
    title: string;
    problems: Problem[];
    tone: 'red' | 'amber';
    onGo: (step: Step) => void;
}) {
    const { t } = useTranslation();

    return (
        <section
            className={cn(
                'flex flex-col gap-2 rounded-xl border px-4 py-3',
                tone === 'red' ? 'border-red-600/30 bg-red-50' : 'border-amber-500/30 bg-amber-50',
            )}
        >
            <h3 className={cn('text-base font-semibold', tone === 'red' ? 'text-red-700' : 'text-amber-700')}>
                {title}
            </h3>
            <ul className="flex flex-col gap-1.5 text-base">
                {problems.map((problem, index) => (
                    <li key={index} className="flex items-start justify-between gap-4">
                        <span>{problem.message}</span>
                        <button
                            type="button"
                            onClick={() => onGo(problem.step)}
                            className="shrink-0 text-sm font-semibold text-cobalt-700 hover:underline"
                        >
                            {t(`intakes.steps.${problem.step}`)}
                        </button>
                    </li>
                ))}
            </ul>
        </section>
    );
}

function Callout({ icon, action, children }: { icon: ReactNode; action?: ReactNode; children: ReactNode }) {
    return (
        <div className="flex items-center gap-3 rounded-xl border border-cobalt-200 bg-cobalt-50 px-4 py-3 text-base">
            <span
                className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-cobalt-600 text-white"
                aria-hidden
            >
                {icon}
            </span>
            <span className="grow">{children}</span>
            {action}
        </div>
    );
}

function Notice({ children }: { children: ReactNode }) {
    return (
        <p role="status" className="flex items-center gap-2 rounded-md bg-leaf-50 px-4 py-3 text-base text-leaf-700">
            <Check className="size-4" aria-hidden />
            {children}
        </p>
    );
}

function ErrorLine({ children }: { children: ReactNode }) {
    return (
        <p role="alert" className="rounded-md bg-red-50 px-4 py-3 text-base text-red-700">
            {children}
        </p>
    );
}

Intake.layout = StudentsLayout;
