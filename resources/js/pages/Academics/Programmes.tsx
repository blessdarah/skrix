import { Head, Link, useForm } from '@inertiajs/react';
import { GraduationCap, Pencil, Plus } from 'lucide-react';
import { useState } from 'react';

import { Button } from '@/components/Button';
import { Drawer } from '@/components/Drawer';
import { EmptyState } from '@/components/EmptyState';
import { Field, SelectInput, TextArea, TextInput } from '@/components/Field';
import { PageHeader } from '@/components/PageHeader';
import { type Status, StatusBadge, ToneBadge } from '@/components/StatusBadge';
import { AcademicsLayout } from '@/layouts/StaffLayout';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

type Cycle = 'licence' | 'master' | 'phd';

interface Department {
    id: number;
    code: string;
    name: string;
}

interface Option {
    id: number;
    programme_id: number;
    code: string;
    name: string;
    name_fr: string | null;
}

interface Programme {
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

interface Summary {
    id: number;
    programme_id: number;
    programme_option_id: number | null;
    intake_year: number;
    status: Status;
}

interface Props {
    programmes: Programme[];
    curricula: Summary[];
    departments: Department[];
    editable: number[];
    cycles: Cycle[];
}

type Editing =
    | { type: 'programme'; programme: Programme | null }
    | { type: 'option'; programme: Programme; option: Option | null }
    | { type: 'curriculum'; programme: Programme };

export default function Programmes({ programmes, curricula, departments, editable, cycles }: Props) {
    const { t, locale } = useTranslation();
    const [editing, setEditing] = useState<Editing | null>(null);
    const named = (unit: { name: string; name_fr: string | null }) =>
        locale === 'fr' && unit.name_fr ? unit.name_fr : unit.name;
    const close = () => setEditing(null);

    return (
        <>
            <Head title={t('academics.programmes')} />
            <div className="mx-auto flex max-w-page flex-col gap-6">
                <PageHeader
                    title={t('academics.programmes')}
                    lead={t('academics.programmesLead')}
                    actions={
                        editable.length > 0 && (
                            <Button
                                variant="primary"
                                icon={<Plus className="size-4" />}
                                onClick={() => setEditing({ type: 'programme', programme: null })}
                            >
                                {t('academics.addProgramme')}
                            </Button>
                        )
                    }
                />

                {programmes.length === 0 ? (
                    <EmptyState icon={<GraduationCap className="size-6" />} title={t('academics.noProgrammes')} />
                ) : (
                    programmes.map((programme) => {
                        const canEdit = editable.includes(programme.department_id);
                        const intakes = curricula.filter((c) => c.programme_id === programme.id);
                        const optionName = (id: number | null) =>
                            id === null
                                ? t('academics.allOptions')
                                : ((programme.options ?? []).find((o) => o.id === id)?.code ?? '');

                        return (
                            <section
                                key={programme.id}
                                aria-label={named(programme)}
                                className="rounded-lg border border-border bg-bg shadow-raised"
                            >
                                <header className="flex flex-wrap items-center gap-4 border-b border-border p-5">
                                    <span className="rounded-md bg-sand-100 px-2.5 py-2 font-mono text-sm font-semibold text-text">
                                        {programme.code}
                                    </span>
                                    <div className="flex min-w-0 grow flex-col gap-1">
                                        <h2 className="text-md font-semibold text-text">{named(programme)}</h2>
                                        <div className="flex flex-wrap items-center gap-2 text-sm text-text-muted">
                                            <ToneBadge tone="neutral">
                                                {t(`academics.cycles.${programme.cycle}` as TranslationKey)}
                                            </ToneBadge>
                                            <span>{programme.department?.name}</span>
                                            <span>
                                                {t('academics.levels')}{' '}
                                                {Array.from(
                                                    { length: programme.duration_years },
                                                    (_, i) => programme.first_level + 100 * i,
                                                ).join(', ')}
                                            </span>
                                        </div>
                                    </div>
                                    {canEdit && (
                                        <Button
                                            size="sm"
                                            variant="ghost"
                                            icon={<Pencil className="size-3.5" />}
                                            onClick={() => setEditing({ type: 'programme', programme })}
                                        >
                                            {t('academics.editProgramme')}
                                        </Button>
                                    )}
                                </header>

                                <div className="grid gap-6 p-5 md:grid-cols-2">
                                    <div className="flex flex-col gap-2">
                                        <h3 className="text-sm font-semibold tracking-caps text-text-muted uppercase">
                                            {t('academics.options')}
                                        </h3>
                                        {(programme.options ?? []).length === 0 && (
                                            <p className="text-sm text-text-subtle">{t('academics.noOptions')}</p>
                                        )}
                                        <ul className="flex flex-col gap-1">
                                            {(programme.options ?? []).map((option) => (
                                                <li key={option.id} className="flex items-center gap-2 text-base">
                                                    <span className="font-mono text-sm font-semibold">
                                                        {option.code}
                                                    </span>
                                                    <span>{named(option)}</span>
                                                    {canEdit && (
                                                        <button
                                                            type="button"
                                                            aria-label={t('academics.editOption')}
                                                            onClick={() =>
                                                                setEditing({ type: 'option', programme, option })
                                                            }
                                                            className="flex size-6 items-center justify-center rounded-md text-text-subtle hover:bg-sand-100"
                                                        >
                                                            <Pencil className="size-3" />
                                                        </button>
                                                    )}
                                                </li>
                                            ))}
                                        </ul>
                                        {canEdit && (
                                            <Button
                                                size="sm"
                                                variant="ghost"
                                                icon={<Plus className="size-3.5" />}
                                                onClick={() => setEditing({ type: 'option', programme, option: null })}
                                            >
                                                {t('academics.addOption')}
                                            </Button>
                                        )}
                                    </div>

                                    <div className="flex flex-col gap-2">
                                        <h3 className="text-sm font-semibold tracking-caps text-text-muted uppercase">
                                            {t('academics.curricula')}
                                        </h3>
                                        {intakes.length === 0 && (
                                            <p className="text-sm text-text-subtle">{t('academics.noCurricula')}</p>
                                        )}
                                        <ul className="flex flex-col divide-y divide-border rounded-md border border-border">
                                            {intakes.map((curriculum) => (
                                                <li key={curriculum.id}>
                                                    <Link
                                                        href={`/staff/academics/curricula/${curriculum.id}`}
                                                        className="flex items-center gap-3 px-3 py-2.5 hover:bg-sand-50"
                                                    >
                                                        <span className="font-semibold text-text">
                                                            {t('academics.intake', { year: curriculum.intake_year })}
                                                        </span>
                                                        <span className="text-sm text-text-muted">
                                                            {optionName(curriculum.programme_option_id)}
                                                        </span>
                                                        <span className="ml-auto">
                                                            <StatusBadge status={curriculum.status} />
                                                        </span>
                                                    </Link>
                                                </li>
                                            ))}
                                        </ul>
                                        {canEdit && (
                                            <Button
                                                size="sm"
                                                variant="ghost"
                                                icon={<Plus className="size-3.5" />}
                                                onClick={() => setEditing({ type: 'curriculum', programme })}
                                            >
                                                {t('academics.addCurriculum')}
                                            </Button>
                                        )}
                                    </div>
                                </div>
                            </section>
                        );
                    })
                )}
            </div>

            {editing?.type === 'programme' && (
                <ProgrammeDrawer
                    programme={editing.programme}
                    departments={departments.filter((d) => editable.includes(d.id))}
                    cycles={cycles}
                    onClose={close}
                />
            )}
            {editing?.type === 'option' && (
                <OptionDrawer programme={editing.programme} option={editing.option} onClose={close} />
            )}
            {editing?.type === 'curriculum' && (
                <CurriculumDrawer
                    programme={editing.programme}
                    existing={curricula.filter((c) => c.programme_id === editing.programme.id)}
                    onClose={close}
                />
            )}
        </>
    );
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
    children: React.ReactNode;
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

function ProgrammeDrawer({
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
                    <SelectInput
                        id={field.id}
                        invalid={field.invalid}
                        value={form.data.department_id}
                        onChange={(event) => form.setData('department_id', Number(event.target.value))}
                    >
                        {departments.map((d) => (
                            <option key={d.id} value={d.id}>
                                {d.code} · {d.name}
                            </option>
                        ))}
                    </SelectInput>
                )}
            </Field>
            {text('code', t('academics.code'))}
            {text('name', t('academics.name'))}
            {text('name_fr', t('academics.nameFr'))}
            <Field label={t('academics.cycle')} error={form.errors.cycle}>
                {(field) => (
                    <SelectInput
                        id={field.id}
                        invalid={field.invalid}
                        value={form.data.cycle}
                        onChange={(event) => form.setData('cycle', event.target.value as Cycle)}
                    >
                        {cycles.map((cycle) => (
                            <option key={cycle} value={cycle}>
                                {t(`academics.cycles.${cycle}` as TranslationKey)}
                            </option>
                        ))}
                    </SelectInput>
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

function OptionDrawer({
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

function CurriculumDrawer({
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
                    <SelectInput
                        id={field.id}
                        invalid={field.invalid}
                        value={form.data.programme_option_id ?? ''}
                        onChange={(event) => form.setData('programme_option_id', Number(event.target.value) || null)}
                    >
                        <option value="">{t('academics.allOptions')}</option>
                        {(programme.options ?? []).map((option) => (
                            <option key={option.id} value={option.id}>
                                {option.code} · {option.name}
                            </option>
                        ))}
                    </SelectInput>
                )}
            </Field>
            <Field label={t('academics.copyFrom')} error={form.errors.copy_from_id}>
                {(field) => (
                    <SelectInput
                        id={field.id}
                        invalid={field.invalid}
                        value={form.data.copy_from_id ?? ''}
                        onChange={(event) => form.setData('copy_from_id', Number(event.target.value) || null)}
                    >
                        <option value="">{t('academics.startEmpty')}</option>
                        {existing.map((c) => (
                            <option key={c.id} value={c.id}>
                                {t('academics.intake', { year: c.intake_year })} · {optionLabel(c.programme_option_id)}
                            </option>
                        ))}
                    </SelectInput>
                )}
            </Field>
        </FormDrawer>
    );
}

Programmes.layout = AcademicsLayout;
