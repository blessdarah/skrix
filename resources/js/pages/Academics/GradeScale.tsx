import { Head, router, usePage } from '@inertiajs/react';
import { CircleAlert, CircleCheck, Info, Plus, Settings, Trash2 } from 'lucide-react';
import { useState } from 'react';

import { bandFor, bandTone, coverage, type RulesProps, useRulesForm } from '@/components/AcademicRules';
import { Button } from '@/components/Button';
import { TextInput } from '@/components/Field';
import { Breadcrumb } from '@/components/PageHeader';
import { cn } from '@/lib/cn';
import { useTranslation } from '@/lib/i18n';
import { AcademicsLayout } from '@/layouts/StaffLayout';

export default function GradeScale({ rules, bands }: RulesProps) {
    const { t } = useTranslation();
    const status = usePage().flash.status;
    const form = useRulesForm(
        rules,
        [...bands].sort((a, b) => b.min_mark - a.min_mark),
    );
    const errors = form.errors as Record<string, string>;
    const [trial, setTrial] = useState('54.5');
    const scale = form.data.bands;
    const check = coverage(scale);
    const healthy = check.gaps.length === 0 && check.overlaps.length === 0 && !check.inverted;
    const rounded = Math.round(Number(trial));
    const trialBand = Number.isFinite(rounded) ? bandFor(scale, rounded) : undefined;
    const edges = [0, form.data.pass_mark - 1, form.data.pass_mark, 100];

    const update = (
        index: number,
        key: 'letter' | 'min_mark' | 'max_mark' | 'points' | 'passing',
        value: string | number | boolean,
    ) =>
        form.setData(
            'bands',
            scale.map((band, i) => (i === index ? { ...band, [key]: value } : band)),
        );

    return (
        <>
            <Head title={t('academics.gradeScale')} />
            <div className="mx-auto flex max-w-page flex-col gap-5">
                <header className="flex flex-col gap-3">
                    <Breadcrumb
                        icon={<Settings className="size-3.5" />}
                        crumbs={[
                            { label: t('staff.academicsPanel.title'), href: '/staff/academics/structure' },
                            { label: t('academics.academicRules'), href: '/staff/academics/rules' },
                            { label: t('academics.gradeScale') },
                        ]}
                    />
                    <div className="flex flex-wrap items-center justify-between gap-4">
                        <div className="flex flex-col gap-1">
                            <h1 className="font-display text-xl font-semibold tracking-tight">
                                {t('academics.gradeScale')}
                            </h1>
                            {form.isDirty && (
                                <span className="text-sm text-amber-700">{t('academics.unsavedChanges')}</span>
                            )}
                        </div>
                        <div className="flex gap-2">
                            <Button size="lg" disabled={!form.isDirty} onClick={() => form.reset()}>
                                {t('academics.discardChanges')}
                            </Button>
                            <Button
                                size="lg"
                                variant="primary"
                                loading={form.processing}
                                disabled={!healthy}
                                onClick={() => form.put('/staff/academics/rules', { preserveScroll: true })}
                            >
                                {t('academics.saveScale')}
                            </Button>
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

                <div className="grid gap-5 lg:grid-cols-[minmax(0,1fr)_340px]">
                    <section className="flex flex-col overflow-hidden rounded-xl border border-border bg-bg">
                        <div className="flex items-start justify-between gap-4 px-5 pt-4 pb-3">
                            <div>
                                <h2 className="text-md font-semibold">{t('academics.grades')}</h2>
                                <p className="text-sm text-text-muted">{t('academics.gradesLead')}</p>
                            </div>
                            <Button
                                size="sm"
                                icon={<Plus className="size-3.5" />}
                                onClick={() =>
                                    form.setData('bands', [
                                        ...scale,
                                        { letter: '', min_mark: 0, max_mark: 0, points: '0.00', passing: false },
                                    ])
                                }
                            >
                                {t('academics.addGrade')}
                            </Button>
                        </div>
                        <table className="w-full text-base">
                            <thead>
                                <tr className="h-10 border-y border-border bg-sand-25 text-left text-xs font-semibold tracking-caps text-text-muted uppercase">
                                    <th className="px-5">{t('academics.letter')}</th>
                                    <th className="px-2">{t('academics.minMark')}</th>
                                    <th className="px-2">{t('academics.maxMark')}</th>
                                    <th className="px-2">{t('academics.points')}</th>
                                    <th className="px-2">{t('academics.passing')}</th>
                                    <th className="w-12" />
                                </tr>
                            </thead>
                            <tbody>
                                {scale.map((band, index) => (
                                    <tr key={index} className="h-14 border-t border-sand-100 first:border-t-0">
                                        <td className="px-5">
                                            <TextInput
                                                aria-label={t('academics.letter')}
                                                mono
                                                className="w-20"
                                                invalid={Boolean(errors[`bands.${index}.letter`])}
                                                value={band.letter}
                                                onChange={(event) =>
                                                    update(index, 'letter', event.target.value.toUpperCase())
                                                }
                                            />
                                        </td>
                                        {(['min_mark', 'max_mark'] as const).map((key) => (
                                            <td key={key} className="px-2">
                                                <TextInput
                                                    aria-label={t(
                                                        key === 'min_mark' ? 'academics.minMark' : 'academics.maxMark',
                                                    )}
                                                    type="number"
                                                    className="w-24"
                                                    invalid={check.inverted && band.min_mark > band.max_mark}
                                                    value={band[key]}
                                                    onChange={(event) => update(index, key, Number(event.target.value))}
                                                />
                                            </td>
                                        ))}
                                        <td className="px-2">
                                            <TextInput
                                                aria-label={t('academics.points')}
                                                className="w-24"
                                                value={band.points}
                                                onChange={(event) => update(index, 'points', event.target.value)}
                                            />
                                        </td>
                                        <td className="px-2">
                                            <input
                                                type="checkbox"
                                                aria-label={t('academics.passing')}
                                                className="size-4 accent-primary"
                                                checked={band.passing}
                                                onChange={(event) => update(index, 'passing', event.target.checked)}
                                            />
                                        </td>
                                        <td className="pr-3">
                                            <button
                                                type="button"
                                                aria-label={t('academics.remove')}
                                                onClick={() =>
                                                    form.setData(
                                                        'bands',
                                                        scale.filter((_, i) => i !== index),
                                                    )
                                                }
                                                className="flex size-8 items-center justify-center rounded-md text-text-subtle hover:bg-sand-100"
                                            >
                                                <Trash2 className="size-4" />
                                            </button>
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                        <div
                            className={cn(
                                'mt-auto flex items-center gap-2 border-t border-border px-5 py-3 text-sm',
                                healthy ? 'text-leaf-700' : 'text-red-700',
                            )}
                        >
                            {healthy ? (
                                <CircleCheck className="size-4" aria-hidden />
                            ) : (
                                <CircleAlert className="size-4" aria-hidden />
                            )}
                            {healthy
                                ? t('academics.scaleCovered', { count: scale.length })
                                : check.inverted
                                  ? t('academics.scaleInverted')
                                  : check.gaps.length > 0
                                    ? t('academics.scaleGap', { marks: summarise(check.gaps) })
                                    : t('academics.scaleOverlap', { marks: summarise(check.overlaps) })}
                        </div>
                        {errors.bands && (
                            <p className="border-t border-border px-5 py-3 text-sm text-danger">{errors.bands}</p>
                        )}
                    </section>

                    <aside className="flex flex-col gap-4 self-start">
                        <section className="flex flex-col gap-3 rounded-xl border border-border bg-bg p-5">
                            <h2 className="text-md font-semibold">{t('academics.livePreview')}</h2>
                            <label className="flex flex-col gap-1.5">
                                <span className="text-sm font-semibold">{t('academics.tryMark')}</span>
                                <TextInput
                                    type="number"
                                    step="0.5"
                                    value={trial}
                                    onChange={(event) => setTrial(event.target.value)}
                                />
                            </label>
                            <div className="flex items-center gap-2 rounded-md bg-sand-50 px-3 py-2.5 text-base">
                                <span className="tabular-nums">{trial || '—'}</span>
                                <span className="text-text-subtle">→</span>
                                <span className="tabular-nums">{Number.isFinite(rounded) ? rounded : '—'}</span>
                                <span className="text-text-subtle">→</span>
                                {trialBand ? (
                                    <span
                                        className={cn(
                                            'rounded-md px-2 py-0.5 font-semibold',
                                            bandTone(trialBand, form.data),
                                        )}
                                    >
                                        {trialBand.letter}
                                    </span>
                                ) : (
                                    <span className="text-red-700">{t('academics.noGrade')}</span>
                                )}
                            </div>
                            <p className="text-sm text-text-muted">{t('academics.roundingNote')}</p>
                            <div className="flex flex-col gap-1.5">
                                <span className="text-xs font-semibold tracking-caps text-text-muted uppercase">
                                    {t('academics.edgeCases')}
                                </span>
                                {edges.map((mark) => {
                                    const band = bandFor(scale, mark);
                                    return (
                                        <div key={mark} className="flex justify-between text-sm">
                                            <span className="tabular-nums">{mark}</span>
                                            <span className="font-semibold">
                                                {band
                                                    ? `${band.letter} · ${band.passing ? t('academics.pass') : t('academics.fail')}`
                                                    : '—'}
                                            </span>
                                        </div>
                                    );
                                })}
                            </div>
                        </section>
                        <div className="flex items-start gap-3 rounded-xl border border-cobalt-100 bg-cobalt-50 p-4 text-sm text-text-muted">
                            <Info className="mt-0.5 size-4 shrink-0 text-cobalt-600" aria-hidden />
                            {t('academics.scaleInfo')}
                        </div>
                        <Button onClick={() => router.visit('/staff/academics/rules')}>
                            {t('academics.backToRules')}
                        </Button>
                    </aside>
                </div>
            </div>
        </>
    );
}

/** Lists marks as ranges, such as "40–44, 61". */
function summarise(marks: number[]) {
    const ranges: string[] = [];
    let start = marks[0];
    for (let i = 1; i <= marks.length; i++) {
        if (marks[i] !== marks[i - 1] + 1) {
            ranges.push(start === marks[i - 1] ? String(start) : `${start}–${marks[i - 1]}`);
            start = marks[i];
        }
    }

    return ranges.slice(0, 3).join(', ');
}

GradeScale.layout = AcademicsLayout;
