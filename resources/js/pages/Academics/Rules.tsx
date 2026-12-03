import { Head, useForm, usePage } from '@inertiajs/react';
import { CircleCheck, Plus, X } from 'lucide-react';

import { Button } from '@/components/Button';
import { Field, TextInput } from '@/components/Field';
import { PageHeader } from '@/components/PageHeader';
import { AcademicsLayout } from '@/layouts/StaffLayout';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

interface Band {
    letter: string;
    min_mark: number;
    max_mark: number;
    points: string;
    passing: boolean;
}

interface Rules {
    ca_weight: number;
    exam_weight: number;
    pass_mark: number;
    compensation_enabled: boolean;
    compensation_min_mark: number;
    compensation_min_gpa: string;
    probation_cgpa: string;
    resit_cap_letter: string;
    attendance_threshold: number;
    min_credits: number;
    max_credits: number;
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

export default function RulesPage({ rules, bands, canEdit }: { rules: Rules; bands: Band[]; canEdit: boolean }) {
    const { t } = useTranslation();
    const status = usePage().flash.status;
    const form = useForm({
        ...rules,
        bands: bands.map(({ letter, min_mark, max_mark, points, passing }) => ({
            letter,
            min_mark,
            max_mark,
            points,
            passing,
        })),
    });
    const errors = form.errors as Record<string, string>;

    const number = (key: NumberKey, label: TranslationKey) => (
        <Field label={t(label)} error={errors[key]}>
            {(field) => (
                <TextInput
                    id={field.id}
                    invalid={field.invalid}
                    type="number"
                    disabled={!canEdit}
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
                    disabled={!canEdit}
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
    const setBand = (index: number, patch: Partial<Band>) =>
        form.setData(
            'bands',
            form.data.bands.map((band, i) => (i === index ? { ...band, ...patch } : band)),
        );

    return (
        <>
            <Head title={t('academics.rules')} />
            <div className="mx-auto flex max-w-page flex-col gap-6">
                <PageHeader
                    title={t('academics.rules')}
                    lead={t('academics.rulesLead')}
                    actions={
                        canEdit && (
                            <Button
                                variant="primary"
                                loading={form.processing}
                                onClick={() => form.put('/staff/academics/rules', { preserveScroll: true })}
                            >
                                {t('common.save')}
                            </Button>
                        )
                    }
                />

                {status === 'rulesSaved' && (
                    <p
                        role="status"
                        className="flex items-center gap-2 rounded-md bg-leaf-50 px-4 py-3 text-base text-leaf-700"
                    >
                        <CircleCheck className="size-4" aria-hidden />
                        {t('academics.rulesSaved')}
                    </p>
                )}
                {!canEdit && <p className="text-sm text-text-muted">{t('academics.readOnly')}</p>}

                <div className="grid gap-5 md:grid-cols-2">
                    <Card title={t('academics.assessment')}>
                        {number('ca_weight', 'academics.caWeight')}
                        {number('exam_weight', 'academics.examWeight')}
                        {number('pass_mark', 'academics.passMark')}
                    </Card>
                    <Card title={t('academics.compensation')}>
                        <label className="flex items-center gap-2 text-base text-text">
                            <input
                                type="checkbox"
                                className="size-4 accent-primary"
                                disabled={!canEdit}
                                checked={form.data.compensation_enabled}
                                onChange={(event) => form.setData('compensation_enabled', event.target.checked)}
                            />
                            {t('academics.compensationEnabled')}
                        </label>
                        {number('compensation_min_mark', 'academics.compensationMinMark')}
                        {text('compensation_min_gpa', 'academics.compensationMinGpa')}
                    </Card>
                    <Card title={t('academics.progression')}>
                        {text('probation_cgpa', 'academics.probationCgpa')}
                        {text('resit_cap_letter', 'academics.resitCap')}
                        {number('attendance_threshold', 'academics.attendance')}
                    </Card>
                    <Card title={t('academics.creditLoad')}>
                        {number('min_credits', 'academics.minCredits')}
                        {number('max_credits', 'academics.maxCredits')}
                    </Card>
                </div>

                <Card title={t('academics.gradeScale')}>
                    <div className="overflow-x-auto">
                        <table className="w-full text-base">
                            <thead>
                                <tr className="h-9 text-left text-xs font-semibold tracking-caps text-text-muted uppercase">
                                    <th className="pr-3">{t('academics.letter')}</th>
                                    <th className="pr-3">{t('academics.minMark')}</th>
                                    <th className="pr-3">{t('academics.maxMark')}</th>
                                    <th className="pr-3">{t('academics.points')}</th>
                                    <th className="pr-3">{t('academics.passing')}</th>
                                    <th />
                                </tr>
                            </thead>
                            <tbody>
                                {form.data.bands.map((band, index) => (
                                    <tr key={index} className="h-12 border-t border-border">
                                        <td className="pr-3">
                                            <TextInput
                                                aria-label={t('academics.letter')}
                                                mono
                                                className="w-20"
                                                disabled={!canEdit}
                                                value={band.letter}
                                                onChange={(event) =>
                                                    setBand(index, { letter: event.target.value.toUpperCase() })
                                                }
                                            />
                                        </td>
                                        {(['min_mark', 'max_mark'] as const).map((key) => (
                                            <td key={key} className="pr-3">
                                                <TextInput
                                                    aria-label={t(
                                                        key === 'min_mark' ? 'academics.minMark' : 'academics.maxMark',
                                                    )}
                                                    type="number"
                                                    className="w-24"
                                                    disabled={!canEdit}
                                                    value={band[key]}
                                                    onChange={(event) =>
                                                        setBand(index, { [key]: Number(event.target.value) })
                                                    }
                                                />
                                            </td>
                                        ))}
                                        <td className="pr-3">
                                            <TextInput
                                                aria-label={t('academics.points')}
                                                mono
                                                className="w-24"
                                                disabled={!canEdit}
                                                value={band.points}
                                                onChange={(event) => setBand(index, { points: event.target.value })}
                                            />
                                        </td>
                                        <td className="pr-3">
                                            <input
                                                type="checkbox"
                                                aria-label={t('academics.passing')}
                                                className="size-4 accent-primary"
                                                disabled={!canEdit}
                                                checked={band.passing}
                                                onChange={(event) => setBand(index, { passing: event.target.checked })}
                                            />
                                        </td>
                                        <td>
                                            {canEdit && (
                                                <button
                                                    type="button"
                                                    aria-label={`${t('academics.remove')} ${band.letter}`}
                                                    onClick={() =>
                                                        form.setData(
                                                            'bands',
                                                            form.data.bands.filter((_, i) => i !== index),
                                                        )
                                                    }
                                                    className="flex size-7 items-center justify-center rounded-md text-text-subtle hover:bg-sand-100"
                                                >
                                                    <X className="size-3.5" />
                                                </button>
                                            )}
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                    {errors.bands && <p className="text-sm text-danger">{errors.bands}</p>}
                    {canEdit && (
                        <Button
                            size="sm"
                            variant="ghost"
                            icon={<Plus className="size-3.5" />}
                            onClick={() =>
                                form.setData('bands', [
                                    ...form.data.bands,
                                    { letter: '', min_mark: 0, max_mark: 0, points: '0.00', passing: false },
                                ])
                            }
                        >
                            {t('academics.addBand')}
                        </Button>
                    )}
                </Card>
            </div>
        </>
    );
}

function Card({ title, children }: { title: string; children: React.ReactNode }) {
    return (
        <section className="flex flex-col gap-4 rounded-lg border border-border bg-bg p-5 shadow-raised">
            <h2 className="text-md font-semibold text-text">{title}</h2>
            {children}
        </section>
    );
}

RulesPage.layout = AcademicsLayout;
