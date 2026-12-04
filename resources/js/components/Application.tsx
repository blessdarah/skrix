import type { Payment } from '@/components/Payments';
import { router, usePage } from '@inertiajs/react';
import { ArrowDown, ArrowRight, ArrowUp, CircleAlert, FileText, Plus, Trash2, Upload, X } from 'lucide-react';
import { type ReactNode, useRef, useState } from 'react';

import { Button } from '@/components/Button';
import { CodePill } from '@/components/Catalogue';
import { useDay } from '@/components/Fees';
import { Field, TextInput } from '@/components/Field';
import { compressImage, formatBytes } from '@/components/FileUpload';
import type { CatalogueProgramme, Intake, IntakeDocument, IntakeProgramme } from '@/components/Intakes';
import { SegmentedTabs } from '@/components/SegmentedTabs';
import { Select } from '@/components/Select';
import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

export type Step = 'personal' | 'choices' | 'exam' | 'documents' | 'submit';
export const steps: Step[] = ['personal', 'choices', 'exam', 'documents', 'submit'];

export type Grade = {
    subject: string;
    grade: string;
};

export type Sitting = {
    session: string;
    centre: string;
    candidate: string;
    series: string;
    average: string;
    mention: string;
    subjects: Grade[] | null;
};

export type ExamResults = {
    kind: 'gce' | 'bac';
    advanced: Sitting;
    ordinary: Sitting;
};

export interface Application {
    id: number;
    number: string | null;
    status: string;
    date_of_birth: string | null;
    sex: string | null;
    nationality: string | null;
    region_of_origin: string | null;
    town_of_origin: string | null;
    id_type: string | null;
    id_last4: string | null;
    address: string | null;
    emergency_name: string | null;
    emergency_relationship: string | null;
    emergency_phone: string | null;
    exam: ExamResults | null;
    submitted_at: string | null;
    withdrawn_at?: string | null;
    withdraw_reason?: string | null;
    updated_at?: string;
    fee_payment?: Payment | null;
    intake: Omit<Intake, 'programmes'> & { programmes: OfferedProgramme[] };
    choices?: { id: number; rank: number; programme_id: number; programme: CatalogueProgramme }[];
    documents?: {
        id: number;
        key: string;
        status: string;
        note?: string | null;
        due_on?: string | null;
        stored_file: { id: number; original_name: string; size: number; mime_type: string };
    }[];
}

export type OfferedProgramme = Omit<IntakeProgramme, 'programme'> & {
    programme: CatalogueProgramme & { duration_years: number };
};

export interface Lists {
    sexes: string[];
    regions: string[];
    idTypes: string[];
    relationships: string[];
    bacSeries: string[];
    mentions: string[];
    aLevelGrades: string[];
    oLevelGrades: string[];
}

export const nationalities = [
    'Cameroonian',
    'Nigerian',
    'Chadian',
    'Gabonese',
    'Central African',
    'Congolese',
    'Equatorial Guinean',
    'Other',
] as const;

const aLevelSubjects = [
    'Mathematics',
    'Further Mathematics',
    'Physics',
    'Chemistry',
    'Biology',
    'Computer Science',
    'Geography',
    'Economics',
    'History',
    'Literature in English',
    'French',
    'Geology',
    'Religious Studies',
    'Philosophy',
    'Food Science',
    'ICT',
];

const oLevelSubjects = [
    'English Language',
    'French',
    'Mathematics',
    'Additional Mathematics',
    'Physics',
    'Chemistry',
    'Biology',
    'Human Biology',
    'Computer Science',
    'Geography',
    'History',
    'Economics',
    'Literature in English',
    'Religious Studies',
    'Commerce',
    'Food and Nutrition',
    'Citizenship',
    'ICT',
];

interface StepProps {
    application: Application;
    editable: boolean;
    lists: Lists;
    onBack?: () => void;
    onDone: () => void;
}

function useErrors() {
    return usePage().props.errors as Record<string, string>;
}

function useSave(onDone: () => void) {
    const [saving, setSaving] = useState(false);

    return {
        saving,
        visit: {
            preserveScroll: true,
            onStart: () => setSaving(true),
            onFinish: () => setSaving(false),
            onSuccess: onDone,
        },
    };
}

export function StepFooter({
    onBack,
    saving,
    onSave,
    label,
    note,
}: {
    onBack?: () => void;
    saving?: boolean;
    onSave: () => void;
    label?: string;
    note?: string;
}) {
    const { t } = useTranslation();

    return (
        <footer className="sticky bottom-0 -mx-4 flex items-center gap-3 border-t border-border bg-bg/95 px-4 py-3 backdrop-blur md:static md:mx-0 md:border-0 md:bg-transparent md:p-0 md:backdrop-blur-none">
            {onBack && <Button onClick={onBack}>{t('apply.form.back')}</Button>}
            {note && <span className="ml-auto hidden text-sm text-text-muted md:block">{note}</span>}
            <Button
                variant="primary"
                loading={saving}
                onClick={onSave}
                className={cn('grow md:grow-0', !note && 'md:ml-auto')}
                icon={saving ? undefined : <ArrowRight className="size-4" />}
            >
                {label ?? t('apply.form.saveContinue')}
            </Button>
        </footer>
    );
}

export function Section({ title, lead, children }: { title: string; lead?: string; children: ReactNode }) {
    return (
        <section className="flex flex-col gap-4 rounded-xl border border-border bg-bg p-4 md:p-5">
            <div className="flex flex-col gap-1">
                <h2 className="text-xs font-semibold tracking-caps text-text-muted uppercase">{title}</h2>
                {lead && <p className="text-sm text-text-muted">{lead}</p>}
            </div>
            {children}
        </section>
    );
}

export function ErrorLine({ children }: { children: ReactNode }) {
    return (
        <p role="alert" className="flex items-start gap-2 rounded-md bg-red-50 px-4 py-3 text-base text-red-700">
            <CircleAlert className="mt-0.5 size-4 shrink-0" aria-hidden />
            {children}
        </p>
    );
}

export function PersonalStep({ application, editable, lists, onBack, onDone }: StepProps) {
    const { t } = useTranslation();
    const { auth } = usePage().props;
    const errors = useErrors();
    const { saving, visit } = useSave(onDone);
    const [form, setForm] = useState({
        date_of_birth: application.date_of_birth?.slice(0, 10) ?? '',
        sex: application.sex ?? '',
        nationality: application.nationality ?? 'Cameroonian',
        region_of_origin: application.region_of_origin ?? '',
        town_of_origin: application.town_of_origin ?? '',
        id_type: application.id_type ?? 'national_id',
        id_last4: application.id_last4 ?? '',
        address: application.address ?? '',
        emergency_name: application.emergency_name ?? '',
        emergency_relationship: application.emergency_relationship ?? '',
        emergency_phone: application.emergency_phone ?? '',
    });
    const set = (key: keyof typeof form, value: string) => setForm((current) => ({ ...current, [key]: value }));
    const save = () =>
        router.put(
            `/apply/applications/${application.id}/personal`,
            { ...form, date_of_birth: form.date_of_birth || null },
            visit,
        );
    const options = (values: string[], prefix: string) =>
        values.map((value) => ({ value, label: t(`${prefix}.${value}` as TranslationKey) }));

    return (
        <>
            <Section title={t('apply.form.personal.about')}>
                <Field label={t('apply.form.personal.fullName')} hint={t('apply.form.personal.fullNameHint')}>
                    {(props) => <TextInput id={props.id} value={auth.user?.name ?? ''} disabled readOnly />}
                </Field>
                <div className="grid gap-4 sm:grid-cols-2">
                    <Field label={t('apply.form.personal.dob')} error={errors.date_of_birth}>
                        {(props) => (
                            <TextInput
                                id={props.id}
                                type="date"
                                disabled={!editable}
                                invalid={props.invalid}
                                value={form.date_of_birth}
                                onChange={(event) => set('date_of_birth', event.target.value)}
                            />
                        )}
                    </Field>
                    <Field label={t('apply.form.personal.sex')} error={errors.sex}>
                        {() => (
                            <SegmentedTabs
                                label={t('apply.form.personal.sex')}
                                active={form.sex}
                                onChange={(sex) => editable && set('sex', sex)}
                                segments={lists.sexes.map((sex) => ({
                                    key: sex,
                                    label: t(`apply.form.sexes.${sex}` as TranslationKey),
                                }))}
                            />
                        )}
                    </Field>
                </div>
                <Field
                    label={t('apply.form.personal.nationality')}
                    hint={t('apply.form.personal.nationalityHint')}
                    error={errors.nationality}
                >
                    {(props) => (
                        <Select
                            id={props.id}
                            disabled={!editable}
                            value={form.nationality}
                            onChange={(value) => set('nationality', value)}
                            options={nationalities.map((value) => ({
                                value,
                                label: t(`apply.form.nationalities.${value}` as TranslationKey),
                            }))}
                        />
                    )}
                </Field>
                <div className="grid gap-4 sm:grid-cols-2">
                    {form.nationality === 'Cameroonian' && (
                        <Field label={t('apply.form.personal.region')} error={errors.region_of_origin}>
                            {(props) => (
                                <Select
                                    id={props.id}
                                    disabled={!editable}
                                    invalid={props.invalid}
                                    value={form.region_of_origin || null}
                                    onChange={(value) => set('region_of_origin', value ?? '')}
                                    options={options(lists.regions, 'apply.form.regions')}
                                />
                            )}
                        </Field>
                    )}
                    <Field label={t('apply.form.personal.town')} error={errors.town_of_origin}>
                        {(props) => (
                            <TextInput
                                id={props.id}
                                maxLength={80}
                                disabled={!editable}
                                value={form.town_of_origin}
                                onChange={(event) => set('town_of_origin', event.target.value)}
                            />
                        )}
                    </Field>
                </div>
            </Section>

            <Section title={t('apply.form.personal.identity')}>
                <div className="grid gap-4 sm:grid-cols-2">
                    <Field label={t('apply.form.personal.idType')} error={errors.id_type}>
                        {(props) => (
                            <Select
                                id={props.id}
                                disabled={!editable}
                                value={form.id_type}
                                onChange={(value) => set('id_type', value)}
                                options={options(lists.idTypes, 'apply.form.idTypes')}
                            />
                        )}
                    </Field>
                    <Field
                        label={t('apply.form.personal.idLast4')}
                        hint={t('apply.form.personal.idLast4Hint')}
                        error={errors.id_last4}
                    >
                        {(props) => (
                            <TextInput
                                id={props.id}
                                inputMode="numeric"
                                mono
                                maxLength={4}
                                disabled={!editable}
                                invalid={props.invalid}
                                leading={<span className="font-mono text-sm tracking-widest">•••• ••••</span>}
                                value={form.id_last4}
                                onChange={(event) => set('id_last4', event.target.value.replace(/\D/g, ''))}
                            />
                        )}
                    </Field>
                </div>
            </Section>

            <Section title={t('apply.form.personal.contact')}>
                <Field label={t('apply.form.personal.phone')} hint={t('apply.form.personal.phoneHint')}>
                    {(props) => <TextInput id={props.id} value={auth.user?.phone ?? ''} disabled readOnly />}
                </Field>
                <Field
                    label={t('apply.form.personal.address')}
                    hint={t('apply.form.personal.addressHint')}
                    error={errors.address}
                >
                    {(props) => (
                        <TextInput
                            id={props.id}
                            maxLength={160}
                            disabled={!editable}
                            invalid={props.invalid}
                            value={form.address}
                            onChange={(event) => set('address', event.target.value)}
                        />
                    )}
                </Field>
            </Section>

            <Section title={t('apply.form.personal.emergency')} lead={t('apply.form.personal.emergencyLead')}>
                <Field label={t('apply.form.personal.emergencyName')} error={errors.emergency_name}>
                    {(props) => (
                        <TextInput
                            id={props.id}
                            maxLength={120}
                            disabled={!editable}
                            invalid={props.invalid}
                            value={form.emergency_name}
                            onChange={(event) => set('emergency_name', event.target.value)}
                        />
                    )}
                </Field>
                <div className="grid gap-4 sm:grid-cols-2">
                    <Field label={t('apply.form.personal.relationship')} error={errors.emergency_relationship}>
                        {(props) => (
                            <Select
                                id={props.id}
                                disabled={!editable}
                                invalid={props.invalid}
                                value={form.emergency_relationship || null}
                                onChange={(value) => set('emergency_relationship', value ?? '')}
                                options={options(lists.relationships, 'apply.form.relationships')}
                            />
                        )}
                    </Field>
                    <Field label={t('apply.form.personal.emergencyPhone')} error={errors.emergency_phone}>
                        {(props) => (
                            <TextInput
                                id={props.id}
                                type="tel"
                                inputMode="tel"
                                disabled={!editable}
                                invalid={props.invalid}
                                leading={<span className="text-sm">+237</span>}
                                value={form.emergency_phone.replace(/^\+237/, '')}
                                onChange={(event) => set('emergency_phone', event.target.value)}
                            />
                        )}
                    </Field>
                </div>
            </Section>

            {editable && <StepFooter onBack={onBack} saving={saving} onSave={save} />}
        </>
    );
}

export function ChoicesStep({ application, editable, onBack, onDone }: StepProps) {
    const { t } = useTranslation();
    const day = useDay();
    const errors = useErrors();
    const { saving, visit } = useSave(onDone);
    const intake = application.intake;
    const offered = intake.programmes ?? [];
    const [chosen, setChosen] = useState<number[]>(() =>
        [...(application.choices ?? [])].sort((a, b) => a.rank - b.rank).map((c) => c.programme_id),
    );
    const byProgramme = new Map(offered.map((p) => [p.programme_id, p]));
    const concours = chosen.filter((id) => byProgramme.get(id)?.route === 'concours').length;
    const mixed = concours > 0 && concours < chosen.length;
    const move = (index: number, by: number) =>
        setChosen((current) => {
            const next = [...current];
            [next[index], next[index + by]] = [next[index + by], next[index]];
            return next;
        });
    const save = () => router.put(`/apply/applications/${application.id}/choices`, { choices: chosen }, visit);
    const listError = errors.choices ?? Object.entries(errors).find(([key]) => key.startsWith('choices.'))?.[1];

    return (
        <>
            {listError && <ErrorLine>{listError}</ErrorLine>}
            <section className="flex flex-col gap-3 rounded-xl border border-border bg-bg p-4 md:p-5">
                <div className="flex items-center justify-between">
                    <h2 className="text-base font-semibold">{t('apply.form.choices.yours')}</h2>
                    <span className="text-sm text-text-muted">
                        {t('apply.form.choices.count', { count: chosen.length, max: intake.max_choices })}
                    </span>
                </div>
                <ol className="flex flex-col gap-2">
                    {chosen.map((id, index) => {
                        const offer = byProgramme.get(id);
                        if (!offer) return null;
                        const name = offer.programme.name;
                        const conflict = mixed && offer.route === 'concours';

                        return (
                            <li
                                key={id}
                                className={cn(
                                    'flex items-start gap-3 rounded-lg border p-3',
                                    conflict ? 'border-red-600/40 bg-red-50/40' : 'border-border',
                                )}
                            >
                                <span
                                    className={cn(
                                        'flex size-7 shrink-0 items-center justify-center rounded-full text-sm font-semibold',
                                        index === 0 ? 'bg-cobalt-600 text-white' : 'bg-sand-100 text-text',
                                    )}
                                >
                                    {index + 1}
                                </span>
                                <div className="flex min-w-0 grow flex-col gap-1">
                                    <span className="flex flex-wrap items-center gap-2">
                                        <span className="font-semibold">{name}</span>
                                        <CodePill>{offer.programme.code}</CodePill>
                                    </span>
                                    <span className="text-sm text-text-muted">
                                        {[
                                            offer.programme.department?.faculty?.name,
                                            t('apply.form.choices.years', { count: offer.programme.duration_years }),
                                            offer.route === 'concours' && offer.exam_on
                                                ? `${t('apply.form.choices.concours')} · ${t('apply.form.choices.examOn', { date: day(offer.exam_on) })}`
                                                : t(`apply.form.choices.routes.${offer.route}`),
                                            t('apply.form.choices.places', { count: offer.places }),
                                        ]
                                            .filter(Boolean)
                                            .join(' · ')}
                                    </span>
                                    {conflict && (
                                        <span className="flex items-start gap-1.5 text-sm text-red-700">
                                            <CircleAlert className="mt-0.5 size-3.5 shrink-0" aria-hidden />
                                            {t('apply.form.choices.conflict')}
                                        </span>
                                    )}
                                </div>
                                {editable && (
                                    <span className="flex shrink-0 items-center">
                                        <IconAction
                                            label={t('apply.form.choices.moveUp', { name })}
                                            disabled={index === 0}
                                            onClick={() => move(index, -1)}
                                        >
                                            <ArrowUp className="size-4" />
                                        </IconAction>
                                        <IconAction
                                            label={t('apply.form.choices.moveDown', { name })}
                                            disabled={index === chosen.length - 1}
                                            onClick={() => move(index, 1)}
                                        >
                                            <ArrowDown className="size-4" />
                                        </IconAction>
                                        <IconAction
                                            label={t('apply.form.choices.remove', { name })}
                                            onClick={() => setChosen(chosen.filter((c) => c !== id))}
                                        >
                                            <X className="size-4" />
                                        </IconAction>
                                    </span>
                                )}
                            </li>
                        );
                    })}
                </ol>
                {editable &&
                    offered.length > chosen.length &&
                    (chosen.length < intake.max_choices ? (
                        <div className="flex flex-col gap-2 rounded-lg border border-dashed border-sand-300 p-3">
                            <span className="text-sm font-semibold">
                                {t('apply.form.choices.addOptional', { rank: chosen.length + 1 })}{' '}
                                {chosen.length > 0 && (
                                    <span className="font-normal text-text-subtle">
                                        {t('apply.form.choices.optional')}
                                    </span>
                                )}
                            </span>
                            <Select
                                aria-label={t('apply.form.choices.add')}
                                placeholder={t('apply.form.choices.search')}
                                searchable
                                searchPlaceholder={t('apply.form.choices.search')}
                                value={null as number | null}
                                onChange={(id) => id !== null && setChosen([...chosen, id])}
                                options={offered
                                    .filter((p) => !chosen.includes(p.programme_id))
                                    .map((p) => ({
                                        value: p.programme_id as number | null,
                                        label: p.programme.name,
                                        keywords: p.programme.code,
                                        hint: p.programme.code,
                                        description: t(`apply.form.choices.routes.${p.route}`),
                                    }))}
                            />
                        </div>
                    ) : (
                        <p className="text-sm text-text-muted">
                            {t('apply.form.choices.full', { max: intake.max_choices })}
                        </p>
                    ))}
            </section>
            {editable && <StepFooter onBack={onBack} saving={saving} onSave={save} />}
        </>
    );
}

function IconAction({
    label,
    disabled,
    onClick,
    children,
}: {
    label: string;
    disabled?: boolean;
    onClick: () => void;
    children: ReactNode;
}) {
    return (
        <button
            type="button"
            aria-label={label}
            title={label}
            disabled={disabled}
            onClick={onClick}
            className="flex size-8 items-center justify-center rounded-md text-text-muted hover:bg-sand-100 hover:text-text disabled:opacity-30"
        >
            {children}
        </button>
    );
}

const emptySitting = (): Sitting => ({
    session: '',
    centre: '',
    candidate: '',
    series: '',
    average: '',
    mention: '',
    subjects: [{ subject: '', grade: '' }],
});

export function ExamStep({ application, editable, lists, onBack, onDone }: StepProps) {
    const { t } = useTranslation();
    const { today } = usePage().props as unknown as { today: string };
    const errors = useErrors();
    const { saving, visit } = useSave(onDone);
    const [exam, setExam] = useState<ExamResults>(
        () =>
            application.exam ?? {
                kind: 'gce',
                advanced: emptySitting(),
                ordinary: emptySitting(),
            },
    );
    const thisYear = Number(today.slice(0, 4));
    const sessions = Array.from({ length: 8 }, (_, i) => String(thisYear - i)).map((year) => ({
        value: year,
        label: t('apply.form.exam.sessionOf', { year }),
    }));
    const setSitting = (level: 'advanced' | 'ordinary', change: Partial<Sitting>) =>
        setExam((current) => ({ ...current, [level]: { ...current[level], ...change } }));
    const save = () => router.put(`/apply/applications/${application.id}/exam`, { ...exam }, visit);
    const bac = exam.kind === 'bac';

    const common = (level: 'advanced' | 'ordinary') => (
        <div className="grid gap-4 sm:grid-cols-2">
            <Field label={t('apply.form.exam.session')} error={errors[`${level}.session`]}>
                {(props) => (
                    <Select
                        id={props.id}
                        disabled={!editable}
                        invalid={props.invalid}
                        value={exam[level].session || null}
                        onChange={(session) => setSitting(level, { session: session ?? '' })}
                        options={sessions}
                    />
                )}
            </Field>
            <Field label={t('apply.form.exam.centre')} error={errors[`${level}.centre`]}>
                {(props) => (
                    <TextInput
                        id={props.id}
                        maxLength={60}
                        disabled={!editable}
                        invalid={props.invalid}
                        value={exam[level].centre}
                        onChange={(event) => setSitting(level, { centre: event.target.value })}
                    />
                )}
            </Field>
        </div>
    );
    const candidate = (
        <Field
            label={t('apply.form.exam.candidate')}
            hint={t('apply.form.exam.candidateHint')}
            error={errors['advanced.candidate']}
        >
            {(props) => (
                <TextInput
                    id={props.id}
                    inputMode="numeric"
                    mono
                    maxLength={4}
                    disabled={!editable}
                    invalid={props.invalid}
                    leading={<span className="font-mono text-sm tracking-widest">•••••</span>}
                    value={exam.advanced.candidate}
                    onChange={(event) => setSitting('advanced', { candidate: event.target.value.replace(/\D/g, '') })}
                />
            )}
        </Field>
    );
    const series = (level: 'advanced' | 'ordinary') => (
        <Field label={t('apply.form.exam.series')} error={errors[`${level}.series`]}>
            {(props) => (
                <Select
                    id={props.id}
                    disabled={!editable}
                    invalid={props.invalid}
                    value={exam[level].series || null}
                    onChange={(value) => setSitting(level, { series: value ?? '' })}
                    options={lists.bacSeries.map((value) => ({ value, label: value }))}
                />
            )}
        </Field>
    );

    return (
        <>
            <div className="flex flex-col gap-2">
                <span className="text-sm font-semibold">{t('apply.form.exam.yours')}</span>
                <SegmentedTabs
                    label={t('apply.form.exam.yours')}
                    active={exam.kind}
                    onChange={(kind) => editable && setExam((current) => ({ ...current, kind: kind as 'gce' | 'bac' }))}
                    segments={[
                        { key: 'gce', label: t('apply.form.exam.gce') },
                        { key: 'bac', label: t('apply.form.exam.bac') },
                    ]}
                />
            </div>
            {errors.kind && <ErrorLine>{errors.kind}</ErrorLine>}

            {bac ? (
                <>
                    <Section title={t('apply.form.exam.bacTitle')}>
                        {common('advanced')}
                        {series('advanced')}
                        {candidate}
                        <div className="grid gap-4 sm:grid-cols-2">
                            <Field label={t('apply.form.exam.average')} error={errors['advanced.average']}>
                                {(props) => (
                                    <TextInput
                                        id={props.id}
                                        inputMode="decimal"
                                        maxLength={5}
                                        disabled={!editable}
                                        invalid={props.invalid}
                                        value={exam.advanced.average}
                                        onChange={(event) =>
                                            setSitting('advanced', {
                                                average: event.target.value.replace(/[^\d.,]/g, ''),
                                            })
                                        }
                                    />
                                )}
                            </Field>
                            <Field label={t('apply.form.exam.mention')} error={errors['advanced.mention']}>
                                {(props) => (
                                    <Select
                                        id={props.id}
                                        disabled={!editable}
                                        invalid={props.invalid}
                                        value={exam.advanced.mention || null}
                                        onChange={(value) => setSitting('advanced', { mention: value ?? '' })}
                                        options={lists.mentions.map((value) => ({
                                            value,
                                            label: t(`apply.form.exam.mentions.${value}` as TranslationKey),
                                        }))}
                                    />
                                )}
                            </Field>
                        </div>
                    </Section>
                    <Section title={t('apply.form.exam.probatoire')}>
                        {common('ordinary')}
                        {series('ordinary')}
                    </Section>
                </>
            ) : (
                <>
                    <Section title={t('apply.form.exam.aLevel')}>
                        {common('advanced')}
                        {candidate}
                        <Subjects
                            level="advanced"
                            subjects={exam.advanced.subjects ?? []}
                            names={aLevelSubjects}
                            grades={lists.aLevelGrades}
                            passing={['A', 'B', 'C', 'D', 'E']}
                            editable={editable}
                            onChange={(subjects) => setSitting('advanced', { subjects })}
                        />
                    </Section>
                    <Section title={t('apply.form.exam.oLevel')}>
                        {common('ordinary')}
                        <Subjects
                            level="ordinary"
                            subjects={exam.ordinary.subjects ?? []}
                            names={oLevelSubjects}
                            grades={lists.oLevelGrades}
                            passing={['A', 'B', 'C']}
                            editable={editable}
                            onChange={(subjects) => setSitting('ordinary', { subjects })}
                        />
                    </Section>
                </>
            )}
            {editable && <StepFooter onBack={onBack} saving={saving} onSave={save} />}
        </>
    );
}

function Subjects({
    level,
    subjects,
    names,
    grades,
    passing,
    editable,
    onChange,
}: {
    level: 'advanced' | 'ordinary';
    subjects: Grade[];
    names: string[];
    grades: string[];
    passing: string[];
    editable: boolean;
    onChange: (subjects: Grade[]) => void;
}) {
    const { t } = useTranslation();
    const errors = useErrors();
    const update = (index: number, change: Partial<Grade>) =>
        onChange(subjects.map((s, i) => (i === index ? { ...s, ...change } : s)));
    const passes = subjects.filter((s) => passing.includes(s.grade)).length;
    const listError = errors[`${level}.subjects`];

    return (
        <div className="flex flex-col gap-2">
            <div className="flex items-baseline justify-between">
                <span className="text-sm font-semibold">{t('apply.form.exam.subjects')}</span>
                <span className="text-xs text-text-subtle">{t('apply.form.exam.passes', { count: passes })}</span>
            </div>
            {subjects.map((subject, index) => {
                const error = errors[`${level}.subjects.${index}`];

                return (
                    <div key={index} className="flex flex-col gap-1">
                        <div className="grid grid-cols-[minmax(0,1fr)_88px_32px] items-center gap-2">
                            <Select
                                aria-label={t('apply.form.exam.subject')}
                                disabled={!editable}
                                invalid={Boolean(error)}
                                value={subject.subject || null}
                                onChange={(value) => update(index, { subject: value ?? '' })}
                                options={[...new Set([...names, ...(subject.subject ? [subject.subject] : [])])]
                                    .filter(
                                        (name) => name === subject.subject || !subjects.some((s) => s.subject === name),
                                    )
                                    .map((name) => ({ value: name, label: name }))}
                            />
                            <Select
                                aria-label={t('apply.form.exam.grade')}
                                disabled={!editable}
                                invalid={Boolean(error)}
                                value={subject.grade || null}
                                onChange={(value) => update(index, { grade: value ?? '' })}
                                options={grades.map((grade) => ({ value: grade, label: grade }))}
                            />
                            {editable && subjects.length > 1 ? (
                                <IconAction
                                    label={t('apply.form.exam.removeSubject')}
                                    onClick={() => onChange(subjects.filter((_, i) => i !== index))}
                                >
                                    <Trash2 className="size-4" />
                                </IconAction>
                            ) : (
                                <span />
                            )}
                        </div>
                        {error && <p className="text-xs text-danger">{error}</p>}
                    </div>
                );
            })}
            {listError && <p className="text-xs text-danger">{listError}</p>}
            {editable && (
                <Button
                    size="sm"
                    variant="ghost"
                    className="self-start"
                    icon={<Plus className="size-4" />}
                    onClick={() => onChange([...subjects, { subject: '', grade: '' }])}
                >
                    {t('apply.form.exam.addSubject')}
                </Button>
            )}
        </div>
    );
}

export function DocumentsStep({ application, editable, onBack, onDone }: StepProps) {
    const { t } = useTranslation();
    const errors = useErrors();
    const asked = application.intake.documents;
    const uploaded = new Map((application.documents ?? []).map((d) => [d.key, d]));
    const required = asked.filter((d) => d.required);
    const ready = required.filter((d) => uploaded.has(d.key)).length;

    return (
        <>
            <div className="flex flex-col gap-2">
                <span className="text-sm font-semibold">
                    {t('apply.form.documents.ready', { count: ready, total: required.length })}
                </span>
                <div className="flex gap-1" aria-hidden>
                    {required.map((d) => (
                        <span
                            key={d.key}
                            className={cn(
                                'h-1.5 grow rounded-full',
                                uploaded.has(d.key) ? 'bg-leaf-500' : 'bg-sand-200',
                            )}
                        />
                    ))}
                </div>
            </div>
            {errors.key && <ErrorLine>{errors.key}</ErrorLine>}
            <DocumentList application={application} editable={editable} />
            <p className="text-sm text-text-muted">{t('apply.form.documents.private')}</p>
            {editable && <StepFooter onBack={onBack} onSave={onDone} note={t('apply.form.documents.later')} />}
        </>
    );
}

/** One row per document the intake asks for. After submitting, files can only be replaced. */
export function DocumentList({
    application,
    editable,
    replaceOnly = false,
}: {
    application: Application;
    editable: boolean;
    replaceOnly?: boolean;
}) {
    const { locale } = useTranslation();
    const uploaded = new Map((application.documents ?? []).map((d) => [d.key, d]));

    return (
        <ul className="overflow-hidden rounded-xl border border-border bg-bg">
            {application.intake.documents.map((document) => (
                <DocumentRow
                    key={document.key}
                    applicationId={application.id}
                    document={document}
                    label={locale === 'fr' && document.label_fr ? document.label_fr : document.label}
                    file={uploaded.get(document.key)}
                    editable={editable}
                    replaceOnly={replaceOnly}
                />
            ))}
        </ul>
    );
}

function DocumentRow({
    applicationId,
    document,
    label,
    file,
    editable,
    replaceOnly,
}: {
    applicationId: number;
    document: IntakeDocument;
    label: string;
    file?: NonNullable<Application['documents']>[number];
    editable: boolean;
    replaceOnly: boolean;
}) {
    const { t } = useTranslation();
    const input = useRef<HTMLInputElement>(null);
    const [progress, setProgress] = useState<number | null>(null);
    const [problem, setProblem] = useState<string | null>(null);
    const errors = useErrors();
    const error = problem ?? (errors.file && progress === null ? undefined : undefined);

    const choose = async (chosen: File | undefined) => {
        if (!chosen) return;
        setProblem(null);
        let prepared = chosen;
        if (chosen.type.startsWith('image/') && chosen.size > 2_000_000) {
            prepared = await compressImage(chosen);
        }
        if (prepared.size > 2_000_000) {
            setProblem(t('upload.tooLarge', { size: formatBytes(prepared.size), limit: formatBytes(2_000_000) }));
            return;
        }
        router.post(
            `/apply/applications/${applicationId}/documents`,
            { key: document.key, file: prepared },
            {
                forceFormData: true,
                preserveScroll: true,
                onStart: () => setProgress(0),
                onProgress: (event) => setProgress(event?.percentage ?? 0),
                onError: (errs) => setProblem(errs.file ?? errs.key ?? null),
                onFinish: () => setProgress(null),
            },
        );
    };

    return (
        <li
            className={cn(
                'flex items-center gap-3 border-b border-sand-100 px-4 py-3 last:border-b-0',
                error && 'bg-red-50/50',
            )}
        >
            <span
                className={cn(
                    'flex size-10 shrink-0 items-center justify-center rounded-md',
                    file ? 'bg-sand-100 text-text-muted' : 'bg-cobalt-50 text-cobalt-700',
                )}
                aria-hidden
            >
                {file ? <FileText className="size-4" /> : <Upload className="size-4" />}
            </span>
            <div className="flex min-w-0 grow flex-col gap-0.5">
                <span className="flex flex-wrap items-center gap-2">
                    <span className="font-semibold">{label}</span>
                    {file ? (
                        <span className="rounded-full bg-leaf-50 px-2 py-0.5 text-xs font-semibold text-leaf-700">
                            {t('apply.form.documents.uploaded')}
                        </span>
                    ) : document.required ? (
                        <span className="rounded-full bg-sand-100 px-2 py-0.5 text-xs font-semibold text-text-muted">
                            {t('apply.form.documents.missing')}
                        </span>
                    ) : (
                        <span className="text-xs text-text-subtle">{t('apply.form.documents.optional')}</span>
                    )}
                </span>
                {progress !== null ? (
                    <span className="flex items-center gap-2 text-sm text-text-muted">
                        <span className="h-1.5 w-32 overflow-hidden rounded-full bg-sand-200">
                            <span className="block h-full bg-cobalt-600" style={{ width: `${progress}%` }} />
                        </span>
                        {t('apply.form.documents.uploading')}
                    </span>
                ) : file ? (
                    <a
                        href={`/files/${file.stored_file.id}`}
                        target="_blank"
                        rel="noreferrer"
                        aria-label={t('apply.form.documents.view', { name: label })}
                        className="truncate text-sm text-text-muted hover:underline"
                    >
                        {file.stored_file.original_name} · {formatBytes(file.stored_file.size)}
                    </a>
                ) : null}
                {error && <span className="text-sm text-red-700">{error}</span>}
            </div>
            {editable && progress === null && (
                <span className="flex shrink-0 items-center gap-1">
                    {file && !replaceOnly && (
                        <IconAction
                            label={t('apply.form.documents.remove')}
                            onClick={() =>
                                router.delete(`/apply/applications/${applicationId}/documents/${file.id}`, {
                                    preserveScroll: true,
                                })
                            }
                        >
                            <Trash2 className="size-4" />
                        </IconAction>
                    )}
                    <Button size="sm" onClick={() => input.current?.click()}>
                        {file ? t('apply.form.documents.replace') : t('apply.form.documents.upload')}
                    </Button>
                </span>
            )}
            <input
                ref={input}
                type="file"
                hidden
                accept="application/pdf,image/jpeg,image/png"
                onChange={(event) => {
                    void choose(event.target.files?.[0]);
                    event.target.value = '';
                }}
            />
        </li>
    );
}
