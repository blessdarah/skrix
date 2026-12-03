import { useForm } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { Button } from '@/components/Button';
import { Drawer } from '@/components/Drawer';
import { departmentSwatch } from '@/components/Catalogue';
import { Field, TextArea, TextInput } from '@/components/Field';
import { Select } from '@/components/Select';
import type { Status } from '@/components/StatusBadge';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

export type Cycle = 'licence' | 'master' | 'phd';

export interface Department {
    id: number;
    code: string;
    name: string;
    faculty?: { name: string };
}

export interface Option {
    id: number;
    programme_id: number;
    code: string;
    name: string;
    name_fr: string | null;
}

export interface Programme {
    id: number;
    department_id: number;
    code: string;
    name: string;
    name_fr: string | null;
    cycle: Cycle;
    duration_years: number;
    first_level: number;
    entry_requirements: string | null;
    entry_requirements_fr: string | null;
    department?: Department;
    options?: Option[];
}

export interface Summary {
    id: number;
    programme_id: number;
    programme_option_id: number | null;
    intake_year: number;
    status: Status;
}

function FormDrawer({
    title,
    processing,
    onSubmit,
    onClose,
    children,
}: {
    title: string;
    processing: boolean;
    onSubmit: () => void;
    onClose: () => void;
    children: ReactNode;
}) {
    const { t } = useTranslation();

    return (
        <Drawer
            open
            onClose={onClose}
            title={title}
            footer={
                <>
                    <Button onClick={onClose}>{t('common.cancel')}</Button>
                    <Button variant="primary" loading={processing} onClick={onSubmit}>
                        {t('common.save')}
                    </Button>
                </>
            }
        >
            {children}
        </Drawer>
    );
}

export function ProgrammeDrawer({
    programme,
    departments,
    cycles,
    onClose,
}: {
    programme: Programme | null;
    departments: Department[];
    cycles: Cycle[];
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const form = useForm({
        department_id: programme?.department_id ?? departments[0]?.id ?? 0,
        code: programme?.code ?? '',
        name: programme?.name ?? '',
        name_fr: programme?.name_fr ?? '',
        cycle: programme?.cycle ?? ('licence' as Cycle),
        duration_years: programme?.duration_years ?? 3,
        first_level: programme?.first_level ?? 100,
        entry_requirements: programme?.entry_requirements ?? '',
        entry_requirements_fr: programme?.entry_requirements_fr ?? '',
    });
    const submit = () => {
        form.transform((data) => ({
            ...data,
            name_fr: data.name_fr || null,
            entry_requirements: data.entry_requirements || null,
            entry_requirements_fr: data.entry_requirements_fr || null,
        }));
        const options = { preserveScroll: true, onSuccess: onClose };
        if (programme) form.put(`/staff/academics/programmes/${programme.id}`, options);
        else form.post('/staff/academics/programmes', options);
    };
    const text = (key: 'code' | 'name' | 'name_fr', label: string) => (
        <Field label={label} error={form.errors[key]}>
            {(field) => (
                <TextInput
                    id={field.id}
                    invalid={field.invalid}
                    mono={key === 'code'}
                    value={form.data[key]}
                    onChange={(event) =>
                        form.setData(key, key === 'code' ? event.target.value.toUpperCase() : event.target.value)
                    }
                />
            )}
        </Field>
    );

    return (
        <FormDrawer
            title={programme ? t('academics.editProgramme') : t('academics.addProgramme')}
            processing={form.processing}
            onSubmit={submit}
            onClose={onClose}
        >
            <Field label={t('academics.department')} error={form.errors.department_id}>
                {(field) => (
                    <Select
                        id={field.id}
                        invalid={field.invalid}
                        value={form.data.department_id}
                        onChange={(id) => form.setData('department_id', id)}
                        heading={t('academics.departments')}
                        options={departments.map((d) => ({
                            value: d.id,
                            label: d.name,
                            hint: d.code,
                            keywords: d.code,
                            swatch: departmentSwatch(d.id),
                        }))}
                    />
                )}
            </Field>
            {text('code', t('academics.code'))}
            {text('name', t('academics.name'))}
            {text('name_fr', t('academics.nameFr'))}
            <Field label={t('academics.cycle')} error={form.errors.cycle}>
                {(field) => (
                    <Select<Cycle>
                        id={field.id}
                        invalid={field.invalid}
                        value={form.data.cycle}
                        onChange={(cycle) => form.setData('cycle', cycle)}
                        options={cycles.map((cycle) => ({
                            value: cycle,
                            label: t(`academics.cycles.${cycle}` as TranslationKey),
                        }))}
                    />
                )}
            </Field>
            <div className="grid grid-cols-2 gap-3">
                <Field label={t('academics.durationYears')} error={form.errors.duration_years}>
                    {(field) => (
                        <TextInput
                            id={field.id}
                            invalid={field.invalid}
                            type="number"
                            min={1}
                            max={8}
                            value={form.data.duration_years}
                            onChange={(event) => form.setData('duration_years', Number(event.target.value))}
                        />
                    )}
                </Field>
                <Field label={t('academics.firstLevel')} error={form.errors.first_level}>
                    {(field) => (
                        <TextInput
                            id={field.id}
                            invalid={field.invalid}
                            type="number"
                            step={100}
                            min={100}
                            value={form.data.first_level}
                            onChange={(event) => form.setData('first_level', Number(event.target.value))}
                        />
                    )}
                </Field>
            </div>
            <Field label={t('academics.entryRequirements')} error={form.errors.entry_requirements}>
                {(field) => (
                    <TextArea
                        id={field.id}
                        invalid={field.invalid}
                        value={form.data.entry_requirements}
                        onChange={(event) => form.setData('entry_requirements', event.target.value)}
                    />
                )}
            </Field>
            <Field label={t('academics.entryRequirementsFr')} error={form.errors.entry_requirements_fr}>
                {(field) => (
                    <TextArea
                        id={field.id}
                        invalid={field.invalid}
                        value={form.data.entry_requirements_fr}
                        onChange={(event) => form.setData('entry_requirements_fr', event.target.value)}
                    />
                )}
            </Field>
        </FormDrawer>
    );
}

export function OptionDrawer({
    programme,
    option,
    onClose,
}: {
    programme: Programme;
    option: Option | null;
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const form = useForm({ code: option?.code ?? '', name: option?.name ?? '', name_fr: option?.name_fr ?? '' });
    const submit = () => {
        form.transform((data) => ({ ...data, name_fr: data.name_fr || null }));
        const options = { preserveScroll: true, onSuccess: onClose };
        if (option) form.put(`/staff/academics/options/${option.id}`, options);
        else form.post(`/staff/academics/programmes/${programme.id}/options`, options);
    };

    return (
        <FormDrawer
            title={`${option ? t('academics.editOption') : t('academics.addOption')} · ${programme.code}`}
            processing={form.processing}
            onSubmit={submit}
            onClose={onClose}
        >
            {(['code', 'name', 'name_fr'] as const).map((key) => (
                <Field
                    key={key}
                    label={t(
                        key === 'code' ? 'academics.code' : key === 'name' ? 'academics.name' : 'academics.nameFr',
                    )}
                    error={form.errors[key]}
                >
                    {(field) => (
                        <TextInput
                            id={field.id}
                            invalid={field.invalid}
                            mono={key === 'code'}
                            value={form.data[key]}
                            onChange={(event) =>
                                form.setData(
                                    key,
                                    key === 'code' ? event.target.value.toUpperCase() : event.target.value,
                                )
                            }
                        />
                    )}
                </Field>
            ))}
        </FormDrawer>
    );
}

export function CurriculumDrawer({
    programme,
    existing,
    onClose,
}: {
    programme: Programme;
    existing: Summary[];
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const latest = existing.reduce((year, c) => Math.max(year, c.intake_year), new Date().getFullYear());
    const form = useForm({
        intake_year: existing.length > 0 ? latest + 1 : latest,
        programme_option_id: null as number | null,
        copy_from_id: (existing.at(-1)?.id ?? null) as number | null,
    });
    const optionLabel = (id: number | null) =>
        id === null ? t('academics.allOptions') : ((programme.options ?? []).find((o) => o.id === id)?.code ?? '');

    return (
        <FormDrawer
            title={`${t('academics.addCurriculum')} · ${programme.code}`}
            processing={form.processing}
            onSubmit={() => form.post(`/staff/academics/programmes/${programme.id}/curricula`)}
            onClose={onClose}
        >
            <Field label={t('academics.intakeYear')} error={form.errors.intake_year}>
                {(field) => (
                    <TextInput
                        id={field.id}
                        invalid={field.invalid}
                        type="number"
                        value={form.data.intake_year}
                        onChange={(event) => form.setData('intake_year', Number(event.target.value))}
                    />
                )}
            </Field>
            <Field label={t('academics.option')} error={form.errors.programme_option_id}>
                {(field) => (
                    <Select<number | null>
                        id={field.id}
                        invalid={field.invalid}
                        value={form.data.programme_option_id}
                        onChange={(id) => form.setData('programme_option_id', id)}
                        options={[
                            { value: null, label: t('academics.allOptions') },
                            ...(programme.options ?? []).map((option) => ({
                                value: option.id,
                                label: option.name,
                                hint: option.code,
                                keywords: option.code,
                            })),
                        ]}
                    />
                )}
            </Field>
            <Field label={t('academics.copyFrom')} error={form.errors.copy_from_id}>
                {(field) => (
                    <Select<number | null>
                        id={field.id}
                        invalid={field.invalid}
                        value={form.data.copy_from_id}
                        onChange={(id) => form.setData('copy_from_id', id)}
                        options={[
                            { value: null, label: t('academics.startEmpty') },
                            ...existing.map((c) => ({
                                value: c.id,
                                label: `${t('academics.intake', { year: c.intake_year })} · ${optionLabel(c.programme_option_id)}`,
                            })),
                        ]}
                    />
                )}
            </Field>
        </FormDrawer>
    );
}
