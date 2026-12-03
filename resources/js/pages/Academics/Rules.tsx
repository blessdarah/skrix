import { Head, usePage } from '@inertiajs/react';
import { BarChart3, Check, CircleCheck, Info, RefreshCw, Scale, Settings, TrendingUp } from 'lucide-react';
import { type ReactNode, useState } from 'react';

import { type Band, bandTone, type Rules, type RulesProps, useRulesForm } from '@/components/AcademicRules';
import { Button } from '@/components/Button';
import { Drawer, Presence } from '@/components/Drawer';
import { Field, TextInput } from '@/components/Field';
import { Breadcrumb } from '@/components/PageHeader';
import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';
import { AcademicsLayout } from '@/layouts/StaffLayout';

type Section = 'grades' | 'weights' | 'pass' | 'standing' | 'resits';

export default function RulesPage({ rules, bands, canEdit }: RulesProps) {
    const { t } = useTranslation();
    const status = usePage().flash.status;
    const [editing, setEditing] = useState<Exclude<Section, 'grades'> | null>(null);
    const [active, setActive] = useState<Section>('grades');
    const sorted = [...bands].sort((a, b) => b.min_mark - a.min_mark);
    const passBand = sorted.find((b) => rules.pass_mark >= b.min_mark && rules.pass_mark <= b.max_mark);
    const compensable = sorted.filter(
        (b) => !b.passing && rules.compensation_enabled && b.min_mark >= rules.compensation_min_mark,
    );

    const sections: Array<{ key: Section; label: TranslationKey; count?: number }> = [
        { key: 'grades', label: 'academics.gradeScale', count: bands.length },
        { key: 'weights', label: 'academics.assessmentWeights' },
        { key: 'pass', label: 'academics.passAndCompensation' },
        { key: 'standing', label: 'academics.gpaAndStanding' },
        { key: 'resits', label: 'academics.resits' },
    ];
    const go = (section: Section) => {
        setActive(section);
        document.getElementById(`rules-${section}`)?.scrollIntoView({ behavior: 'smooth', block: 'start' });
    };

    return (
        <>
            <Head title={t('academics.academicRules')} />
            <div className="mx-auto flex max-w-page flex-col gap-5">
                <header className="flex flex-col gap-3">
                    <Breadcrumb
                        icon={<Settings className="size-3.5" />}
                        crumbs={[
                            { label: t('staff.academicsPanel.title'), href: '/staff/academics/structure' },
                            { label: t('staff.academicsPanel.settings') },
                            { label: t('academics.academicRules') },
                        ]}
                    />
                    <div className="flex flex-col gap-1.5">
                        <h1 className="font-display text-xl font-semibold tracking-tight">
                            {t('academics.academicRules')}
                        </h1>
                        <div className="flex items-center gap-2">
                            <span className="inline-flex h-6 items-center gap-1.5 rounded-full bg-leaf-50 px-2.5 text-sm font-medium text-leaf-700">
                                <span className="size-1.5 rounded-full bg-leaf-500" aria-hidden />
                                {t('academics.inForceNow')}
                            </span>
                            <span className="text-sm text-text-muted">{t('academics.rulesLead')}</span>
                        </div>
                    </div>
                </header>

                {status === 'rulesSaved' && (
                    <p
                        role="status"
                        className="flex items-center gap-2 rounded-md bg-leaf-50 px-4 py-3 text-base text-leaf-700"
                    >
                        <CircleCheck className="size-4" aria-hidden />
                        {t('academics.rulesSaved')}
                    </p>
                )}
                {!canEdit && (
                    <div className="flex items-start gap-3 rounded-xl border border-cobalt-100 bg-cobalt-50 px-4 py-3">
                        <span className="flex size-7 shrink-0 items-center justify-center rounded-full bg-cobalt-600 text-white">
                            <Info className="size-3.5" aria-hidden />
                        </span>
                        <div className="flex flex-col">
                            <span className="text-base font-semibold text-cobalt-800">{t('academics.viewOnly')}</span>
                            <span className="text-sm text-text-muted">{t('academics.readOnly')}</span>
                        </div>
                    </div>
                )}

                <div className="grid gap-6 lg:grid-cols-[208px_minmax(0,1fr)]">
                    <nav
                        aria-label={t('academics.sections')}
                        className="flex flex-col gap-1 self-start lg:sticky lg:top-6"
                    >
                        <span className="mb-1 px-2.5 text-[11px] font-semibold tracking-caps text-text-subtle uppercase">
                            {t('academics.sections')}
                        </span>
                        {sections.map((section) => (
                            <button
                                key={section.key}
                                type="button"
                                onClick={() => go(section.key)}
                                aria-current={active === section.key ? 'true' : undefined}
                                className={cn(
                                    'flex h-9 items-center justify-between rounded-md px-2.5 text-left text-base',
                                    active === section.key
                                        ? 'bg-cobalt-50 font-semibold text-cobalt-800 shadow-[inset_3px_0_0_var(--color-cobalt-600)]'
                                        : 'text-text hover:bg-white',
                                )}
                            >
                                {t(section.label)}
                                {section.count !== undefined && (
                                    <span className="flex h-5 min-w-5 items-center justify-center rounded-full bg-white px-1.5 text-xs font-semibold">
                                        {section.count}
                                    </span>
                                )}
                            </button>
                        ))}
                        <p className="mt-3 border-t border-border px-2.5 pt-3 text-xs text-text-subtle">
                            {t('academics.rulesOwner')}
                        </p>
                    </nav>

                    <div className="flex flex-col gap-4">
                        <RuleCard
                            id="grades"
                            icon={<BarChart3 className="size-4" />}
                            tone="bg-cat-blue-bg text-cat-blue-text"
                            title={t('academics.gradeScale')}
                            description={t('academics.gradeScaleLead', { count: bands.length })}
                            action={
                                canEdit && (
                                    <Button size="sm" href="/staff/academics/rules/grade-scale">
                                        {t('academics.edit')}
                                    </Button>
                                )
                            }
                        >
                            <div className="flex flex-wrap gap-1.5">
                                {sorted.map((band) => (
                                    <GradeTile key={band.letter} band={band} rules={rules} />
                                ))}
                            </div>
                        </RuleCard>

                        <RuleCard
                            id="weights"
                            icon={<Scale className="size-4" />}
                            tone="bg-cat-lilac-bg text-cat-lilac-text"
                            title={t('academics.assessmentWeights')}
                            description={t('academics.assessmentWeightsLead')}
                            action={canEdit && <EditButton onClick={() => setEditing('weights')} />}
                        >
                            <div className="flex items-center gap-4">
                                <div className="flex h-2.5 grow overflow-hidden rounded-full bg-sand-100">
                                    <span className="bg-cat-lilac-text" style={{ width: `${rules.ca_weight}%` }} />
                                    <span className="bg-cobalt-600" style={{ width: `${rules.exam_weight}%` }} />
                                </div>
                                <span className="flex items-center gap-1.5 text-sm">
                                    <span className="size-2 rounded-[2px] bg-cat-lilac-text" aria-hidden />
                                    {t('academics.caShort', { weight: rules.ca_weight })}
                                </span>
                                <span className="flex items-center gap-1.5 text-sm">
                                    <span className="size-2 rounded-[2px] bg-cobalt-600" aria-hidden />
                                    {t('academics.examShort', { weight: rules.exam_weight })}
                                </span>
                            </div>
                        </RuleCard>

                        <RuleCard
                            id="pass"
                            icon={<Check className="size-4" />}
                            tone="bg-cat-sage-bg text-cat-sage-text"
                            title={t('academics.passAndCompensation')}
                            description={t('academics.passAndCompensationLead')}
                            action={canEdit && <EditButton onClick={() => setEditing('pass')} />}
                        >
                            <div className="grid gap-2 sm:grid-cols-3">
                                <Fact
                                    label={t('academics.passMark')}
                                    value={
                                        passBand
                                            ? t('academics.markWithGrade', {
                                                  mark: rules.pass_mark,
                                                  letter: passBand.letter,
                                              })
                                            : rules.pass_mark
                                    }
                                />
                                <Fact
                                    label={t('academics.compensableGrades')}
                                    value={
                                        compensable.length > 0
                                            ? `${compensable.map((b) => b.letter).join(', ')} (${Math.min(...compensable.map((b) => b.min_mark))}–${Math.max(...compensable.map((b) => b.max_mark))})`
                                            : t('academics.none')
                                    }
                                />
                                <Fact
                                    label={t('academics.condition')}
                                    value={
                                        rules.compensation_enabled
                                            ? t('academics.compensationCondition', { gpa: rules.compensation_min_gpa })
                                            : t('academics.compensationOff')
                                    }
                                />
                            </div>
                        </RuleCard>

                        <div className="grid gap-4 xl:grid-cols-2">
                            <RuleCard
                                id="standing"
                                icon={<TrendingUp className="size-4" />}
                                tone="bg-cat-peach-bg text-cat-peach-text"
                                title={t('academics.gpaAndStanding')}
                                action={canEdit && <EditButton onClick={() => setEditing('standing')} />}
                            >
                                <Rows
                                    rows={[
                                        [t('academics.gpa'), t('academics.gpaRule')],
                                        [
                                            t('academics.probation'),
                                            t('academics.probationRule', { cgpa: rules.probation_cgpa }),
                                        ],
                                        [t('academics.attendance'), `${rules.attendance_threshold}%`],
                                        [
                                            t('academics.creditLoad'),
                                            t('academics.ruleCredits', {
                                                min: rules.min_credits,
                                                max: rules.max_credits,
                                            }),
                                        ],
                                    ]}
                                />
                            </RuleCard>
                            <RuleCard
                                id="resits"
                                icon={<RefreshCw className="size-4" />}
                                tone="bg-cat-teal-bg text-cat-teal-text"
                                title={t('academics.resits')}
                                action={canEdit && <EditButton onClick={() => setEditing('resits')} />}
                            >
                                <Rows
                                    rows={[
                                        [
                                            t('academics.whoCanResit'),
                                            sorted
                                                .filter((b) => !b.passing)
                                                .map((b) => b.letter)
                                                .join(', ') || t('academics.none'),
                                        ],
                                        [
                                            t('academics.highestAfterResit'),
                                            t('academics.cappedAt', { letter: rules.resit_cap_letter }),
                                        ],
                                    ]}
                                />
                            </RuleCard>
                        </div>
                    </div>
                </div>
            </div>

            <Presence when={editing}>
                {(section) => (
                    <RulesDrawer section={section} rules={rules} bands={bands} onClose={() => setEditing(null)} />
                )}
            </Presence>
        </>
    );
}

function RuleCard({
    id,
    icon,
    tone,
    title,
    description,
    action,
    children,
}: {
    id: Section;
    icon: ReactNode;
    tone: string;
    title: string;
    description?: string;
    action?: ReactNode;
    children: ReactNode;
}) {
    return (
        <section
            id={`rules-${id}`}
            className="flex scroll-mt-6 flex-col gap-3.5 rounded-xl border border-border bg-bg px-5 pt-4 pb-[18px]"
        >
            <div className="flex items-start gap-3">
                <span className={cn('flex size-8 shrink-0 items-center justify-center rounded-md', tone)}>{icon}</span>
                <div className="flex min-w-0 grow flex-col">
                    <h2 className="text-md font-semibold">{title}</h2>
                    {description && <p className="text-sm text-text-muted">{description}</p>}
                </div>
                {action}
            </div>
            {children}
        </section>
    );
}

function EditButton({ onClick }: { onClick: () => void }) {
    const { t } = useTranslation();

    return (
        <Button size="sm" onClick={onClick}>
            {t('academics.edit')}
        </Button>
    );
}

function GradeTile({ band, rules }: { band: Band; rules: Rules }) {
    return (
        <div className={cn('flex min-w-[76px] grow flex-col rounded-md px-2.5 py-2', bandTone(band, rules))}>
            <span className="text-base font-semibold">
                {band.letter} <span className="text-xs font-normal opacity-70">{Number(band.points).toFixed(1)}</span>
            </span>
            <span className="text-[11px] opacity-70">
                {band.min_mark}–{band.max_mark}
            </span>
        </div>
    );
}

function Fact({ label, value }: { label: string; value: ReactNode }) {
    return (
        <div className="flex flex-col gap-0.5 rounded-md border border-border px-3 py-2.5">
            <span className="text-sm text-text-muted">{label}</span>
            <span className="text-base font-semibold">{value}</span>
        </div>
    );
}

function Rows({ rows }: { rows: Array<[string, ReactNode]> }) {
    return (
        <dl className="flex flex-col">
            {rows.map(([label, value]) => (
                <div key={label} className="flex justify-between gap-4 border-t border-sand-100 py-2 first:border-t-0">
                    <dt className="text-sm text-text-muted">{label}</dt>
                    <dd className="text-right text-sm font-semibold">{value}</dd>
                </div>
            ))}
        </dl>
    );
}

type NumberKey =
    | 'ca_weight'
    | 'exam_weight'
    | 'pass_mark'
    | 'compensation_min_mark'
    | 'attendance_threshold'
    | 'min_credits'
    | 'max_credits';
type TextKey = 'compensation_min_gpa' | 'probation_cgpa' | 'resit_cap_letter';

function RulesDrawer({
    section,
    rules,
    bands,
    onClose,
}: {
    section: Exclude<Section, 'grades'>;
    rules: Rules;
    bands: Band[];
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const form = useRulesForm(rules, bands);
    const errors = form.errors as Record<string, string>;
    const titles: Record<typeof section, TranslationKey> = {
        weights: 'academics.assessmentWeights',
        pass: 'academics.passAndCompensation',
        standing: 'academics.gpaAndStanding',
        resits: 'academics.resits',
    };

    const number = (key: NumberKey, label: TranslationKey) => (
        <Field label={t(label)} error={errors[key]}>
            {(field) => (
                <TextInput
                    id={field.id}
                    invalid={field.invalid}
                    type="number"
                    value={form.data[key]}
                    onChange={(event) => form.setData(key, Number(event.target.value))}
                />
            )}
        </Field>
    );
    const text = (key: TextKey, label: TranslationKey) => (
        <Field label={t(label)} error={errors[key]}>
            {(field) => (
                <TextInput
                    id={field.id}
                    invalid={field.invalid}
                    mono
                    value={form.data[key]}
                    onChange={(event) =>
                        form.setData(
                            key,
                            key === 'resit_cap_letter' ? event.target.value.toUpperCase() : event.target.value,
                        )
                    }
                />
            )}
        </Field>
    );

    return (
        <Drawer
            open
            onClose={onClose}
            title={t(titles[section])}
            subtitle={t('academics.appliesUniversityWide')}
            footerNote={
                Object.keys(errors).length > 0
                    ? t('academics.fixFields', { count: Object.keys(errors).length })
                    : undefined
            }
            footer={
                <>
                    <Button onClick={onClose}>{t('common.cancel')}</Button>
                    <Button
                        variant="primary"
                        loading={form.processing}
                        onClick={() => form.put('/staff/academics/rules', { preserveScroll: true, onSuccess: onClose })}
                    >
                        {t('common.save')}
                    </Button>
                </>
            }
        >
            {section === 'weights' && (
                <>
                    <div className="grid grid-cols-2 gap-3">
                        {number('ca_weight', 'academics.caWeight')}
                        {number('exam_weight', 'academics.examWeight')}
                    </div>
                    <p className="text-sm text-text-muted">{t('academics.weightsHint')}</p>
                </>
            )}
            {section === 'pass' && (
                <>
                    {number('pass_mark', 'academics.passMark')}
                    <label className="flex items-center gap-2 text-base">
                        <input
                            type="checkbox"
                            className="size-4 accent-primary"
                            checked={form.data.compensation_enabled}
                            onChange={(event) => form.setData('compensation_enabled', event.target.checked)}
                        />
                        {t('academics.compensationEnabled')}
                    </label>
                    <div className="grid grid-cols-2 gap-3">
                        {number('compensation_min_mark', 'academics.compensationMinMark')}
                        {text('compensation_min_gpa', 'academics.compensationMinGpa')}
                    </div>
                </>
            )}
            {section === 'standing' && (
                <>
                    {text('probation_cgpa', 'academics.probationCgpa')}
                    {number('attendance_threshold', 'academics.attendance')}
                    <div className="grid grid-cols-2 gap-3">
                        {number('min_credits', 'academics.minCredits')}
                        {number('max_credits', 'academics.maxCredits')}
                    </div>
                </>
            )}
            {section === 'resits' && text('resit_cap_letter', 'academics.resitCap')}
            {errors.bands && <p className="text-sm text-danger">{errors.bands}</p>}
        </Drawer>
    );
}

RulesPage.layout = AcademicsLayout;
