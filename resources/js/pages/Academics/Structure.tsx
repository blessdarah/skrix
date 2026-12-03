import { Head, useForm } from '@inertiajs/react';
import { Building2, Pencil, Plus, UserRound } from 'lucide-react';
import { useState } from 'react';

import { Avatar } from '@/components/Avatar';
import { Button } from '@/components/Button';
import { Drawer, Presence } from '@/components/Drawer';
import { EmptyState } from '@/components/EmptyState';
import { Field, SelectInput, TextInput } from '@/components/Field';
import { PageHeader } from '@/components/PageHeader';
import { ToneBadge } from '@/components/StatusBadge';
import { AcademicsLayout } from '@/layouts/StaffLayout';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

type Kind = 'faculty' | 'school' | 'institute';

interface Department {
    id: number;
    faculty_id: number;
    code: string;
    name: string;
    name_fr: string | null;
}

interface Faculty {
    id: number;
    kind: Kind;
    code: string;
    name: string;
    name_fr: string | null;
    campus_id: number | null;
    affiliated_with: string | null;
    campus?: { code: string; name: string };
    departments?: Department[];
}

interface Person {
    id: number;
    name: string;
}

interface Props {
    faculties: Faculty[];
    deans: Record<string, Person>;
    heads: Record<string, Person>;
    campuses: Array<{ id: number; code: string; name: string }>;
    people: Person[];
    canEdit: boolean;
}

type Editing =
    | { type: 'faculty'; faculty: Faculty | null }
    | { type: 'department'; department: Department | null; facultyId: number }
    | { type: 'appointment'; role: 'dean' | 'head_of_department'; unitId: number; unitName: string };

export default function Structure({ faculties, deans, heads, campuses, people, canEdit }: Props) {
    const { t, locale } = useTranslation();
    const [editing, setEditing] = useState<Editing | null>(null);
    const named = (unit: { name: string; name_fr: string | null }) =>
        locale === 'fr' && unit.name_fr ? unit.name_fr : unit.name;
    const close = () => setEditing(null);

    return (
        <>
            <Head title={t('academics.structure')} />
            <div className="mx-auto flex max-w-page flex-col gap-6">
                <PageHeader
                    title={t('academics.structure')}
                    lead={t('academics.structureLead')}
                    actions={
                        canEdit && (
                            <Button
                                variant="primary"
                                icon={<Plus className="size-4" />}
                                onClick={() => setEditing({ type: 'faculty', faculty: null })}
                            >
                                {t('academics.addFaculty')}
                            </Button>
                        )
                    }
                />

                {faculties.length === 0 ? (
                    <EmptyState icon={<Building2 className="size-6" />} title={t('academics.noFaculties')} />
                ) : (
                    <div className="flex flex-col gap-5">
                        {faculties.map((faculty) => (
                            <section
                                key={faculty.id}
                                className="rounded-lg border border-border bg-bg shadow-raised"
                                aria-label={named(faculty)}
                            >
                                <header className="flex flex-wrap items-center gap-4 border-b border-border p-5">
                                    <span className="flex size-10 items-center justify-center rounded-md bg-sand-100 font-mono text-sm font-semibold text-text">
                                        {faculty.code}
                                    </span>
                                    <div className="flex min-w-0 grow flex-col gap-1">
                                        <h2 className="text-md font-semibold text-text">{named(faculty)}</h2>
                                        <div className="flex flex-wrap items-center gap-2 text-sm text-text-muted">
                                            <ToneBadge tone="neutral">
                                                {t(`academics.kinds.${faculty.kind}` as TranslationKey)}
                                            </ToneBadge>
                                            {faculty.campus && <span>{faculty.campus.name}</span>}
                                            {faculty.affiliated_with && (
                                                <span>
                                                    {t('academics.affiliatedWith')} {faculty.affiliated_with}
                                                </span>
                                            )}
                                        </div>
                                    </div>
                                    <Leader
                                        label={t('academics.dean')}
                                        person={deans[faculty.id]}
                                        onAppoint={
                                            canEdit
                                                ? () =>
                                                      setEditing({
                                                          type: 'appointment',
                                                          role: 'dean',
                                                          unitId: faculty.id,
                                                          unitName: named(faculty),
                                                      })
                                                : undefined
                                        }
                                    />
                                    {canEdit && (
                                        <Button
                                            size="sm"
                                            variant="ghost"
                                            icon={<Pencil className="size-3.5" />}
                                            onClick={() => setEditing({ type: 'faculty', faculty })}
                                        >
                                            {t('academics.editFaculty')}
                                        </Button>
                                    )}
                                </header>

                                <ul className="grid gap-3 p-5 sm:grid-cols-2 xl:grid-cols-3">
                                    {(faculty.departments ?? []).map((department) => (
                                        <li
                                            key={department.id}
                                            className="flex flex-col gap-3 rounded-md border border-border bg-surface p-4"
                                        >
                                            <div className="flex items-start justify-between gap-2">
                                                <div>
                                                    <span className="font-mono text-xs font-semibold text-text-muted">
                                                        {department.code}
                                                    </span>
                                                    <h3 className="text-base font-semibold text-text">
                                                        {named(department)}
                                                    </h3>
                                                </div>
                                                {canEdit && (
                                                    <button
                                                        type="button"
                                                        aria-label={t('academics.editDepartment')}
                                                        onClick={() =>
                                                            setEditing({
                                                                type: 'department',
                                                                department,
                                                                facultyId: faculty.id,
                                                            })
                                                        }
                                                        className="flex size-7 items-center justify-center rounded-md text-text-subtle hover:bg-sand-100"
                                                    >
                                                        <Pencil className="size-3.5" />
                                                    </button>
                                                )}
                                            </div>
                                            <Leader
                                                label={t('academics.head')}
                                                person={heads[department.id]}
                                                onAppoint={
                                                    canEdit
                                                        ? () =>
                                                              setEditing({
                                                                  type: 'appointment',
                                                                  role: 'head_of_department',
                                                                  unitId: department.id,
                                                                  unitName: named(department),
                                                              })
                                                        : undefined
                                                }
                                            />
                                        </li>
                                    ))}
                                    {canEdit && (
                                        <li>
                                            <button
                                                type="button"
                                                onClick={() =>
                                                    setEditing({
                                                        type: 'department',
                                                        department: null,
                                                        facultyId: faculty.id,
                                                    })
                                                }
                                                className="flex h-full min-h-24 w-full items-center justify-center gap-2 rounded-md border border-dashed border-sand-400 text-sm font-semibold text-primary hover:bg-primary-tint"
                                            >
                                                <Plus className="size-4" aria-hidden />
                                                {t('academics.addDepartment')}
                                            </button>
                                        </li>
                                    )}
                                    {!canEdit && (faculty.departments ?? []).length === 0 && (
                                        <li className="text-sm text-text-muted">{t('academics.noDepartments')}</li>
                                    )}
                                </ul>
                            </section>
                        ))}
                    </div>
                )}
            </div>

            <Presence when={editing?.type === 'faculty' && editing}>
                {(editing) => <FacultyDrawer faculty={editing.faculty} campuses={campuses} onClose={close} />}
            </Presence>
            <Presence when={editing?.type === 'department' && editing}>
                {(editing) => (
                    <DepartmentDrawer
                        department={editing.department}
                        facultyId={editing.facultyId}
                        faculties={faculties}
                        onClose={close}
                    />
                )}
            </Presence>
            <Presence when={editing?.type === 'appointment' && editing}>
                {(editing) => <AppointmentDrawer {...editing} people={people} onClose={close} />}
            </Presence>
        </>
    );
}

function Leader({ label, person, onAppoint }: { label: string; person?: Person; onAppoint?: () => void }) {
    const { t } = useTranslation();

    return (
        <div className="flex items-center gap-2.5">
            {person ? (
                <Avatar name={person.name} size={30} />
            ) : (
                <span className="flex size-[30px] items-center justify-center rounded-full border border-dashed border-sand-400 text-text-subtle">
                    <UserRound className="size-3.5" aria-hidden />
                </span>
            )}
            <div className="flex min-w-0 flex-col">
                <span className="text-xs text-text-muted">{label}</span>
                <span className={person ? 'text-sm font-semibold text-text' : 'text-sm text-text-subtle'}>
                    {person?.name ?? t('academics.vacant')}
                </span>
            </div>
            {onAppoint && (
                <Button size="sm" variant="ghost" onClick={onAppoint}>
                    {t('academics.appoint')}
                </Button>
            )}
        </div>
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

function FacultyDrawer({
    faculty,
    campuses,
    onClose,
}: {
    faculty: Faculty | null;
    campuses: Props['campuses'];
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const form = useForm({
        kind: faculty?.kind ?? ('faculty' as Kind),
        code: faculty?.code ?? '',
        name: faculty?.name ?? '',
        name_fr: faculty?.name_fr ?? '',
        campus_id: faculty?.campus_id ?? null,
        affiliated_with: faculty?.affiliated_with ?? '',
    });
    const submit = () => {
        form.transform((data) => ({
            ...data,
            name_fr: data.name_fr || null,
            affiliated_with: data.affiliated_with || null,
        }));
        const options = { preserveScroll: true, onSuccess: onClose };
        if (faculty) form.put(`/staff/academics/faculties/${faculty.id}`, options);
        else form.post('/staff/academics/faculties', options);
    };

    return (
        <FormDrawer
            title={faculty ? t('academics.editFaculty') : t('academics.addFaculty')}
            processing={form.processing}
            onSubmit={submit}
            onClose={onClose}
        >
            <Field label={t('academics.kind')} error={form.errors.kind}>
                {(field) => (
                    <SelectInput
                        id={field.id}
                        invalid={field.invalid}
                        value={form.data.kind}
                        onChange={(event) => form.setData('kind', event.target.value as Kind)}
                    >
                        {(['faculty', 'school', 'institute'] as const).map((kind) => (
                            <option key={kind} value={kind}>
                                {t(`academics.kinds.${kind}`)}
                            </option>
                        ))}
                    </SelectInput>
                )}
            </Field>
            <Field label={t('academics.code')} error={form.errors.code}>
                {(field) => (
                    <TextInput
                        id={field.id}
                        invalid={field.invalid}
                        mono
                        value={form.data.code}
                        onChange={(event) => form.setData('code', event.target.value.toUpperCase())}
                    />
                )}
            </Field>
            <Field label={t('academics.name')} error={form.errors.name}>
                {(field) => (
                    <TextInput
                        id={field.id}
                        invalid={field.invalid}
                        value={form.data.name}
                        onChange={(event) => form.setData('name', event.target.value)}
                    />
                )}
            </Field>
            <Field label={t('academics.nameFr')} error={form.errors.name_fr}>
                {(field) => (
                    <TextInput
                        id={field.id}
                        invalid={field.invalid}
                        value={form.data.name_fr}
                        onChange={(event) => form.setData('name_fr', event.target.value)}
                    />
                )}
            </Field>
            <Field label={t('academics.campus')} error={form.errors.campus_id}>
                {(field) => (
                    <SelectInput
                        id={field.id}
                        invalid={field.invalid}
                        value={form.data.campus_id ?? ''}
                        onChange={(event) => form.setData('campus_id', Number(event.target.value) || null)}
                    >
                        <option value="">{t('academics.none')}</option>
                        {campuses.map((campus) => (
                            <option key={campus.id} value={campus.id}>
                                {campus.code} · {campus.name}
                            </option>
                        ))}
                    </SelectInput>
                )}
            </Field>
            {form.data.kind === 'institute' && (
                <Field label={t('academics.affiliatedWith')} error={form.errors.affiliated_with}>
                    {(field) => (
                        <TextInput
                            id={field.id}
                            invalid={field.invalid}
                            value={form.data.affiliated_with}
                            onChange={(event) => form.setData('affiliated_with', event.target.value)}
                        />
                    )}
                </Field>
            )}
        </FormDrawer>
    );
}

function DepartmentDrawer({
    department,
    facultyId,
    faculties,
    onClose,
}: {
    department: Department | null;
    facultyId: number;
    faculties: Faculty[];
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const form = useForm({
        faculty_id: department?.faculty_id ?? facultyId,
        code: department?.code ?? '',
        name: department?.name ?? '',
        name_fr: department?.name_fr ?? '',
    });
    const submit = () => {
        form.transform((data) => ({ ...data, name_fr: data.name_fr || null }));
        const options = { preserveScroll: true, onSuccess: onClose };
        if (department) form.put(`/staff/academics/departments/${department.id}`, options);
        else form.post('/staff/academics/departments', options);
    };

    return (
        <FormDrawer
            title={department ? t('academics.editDepartment') : t('academics.addDepartment')}
            processing={form.processing}
            onSubmit={submit}
            onClose={onClose}
        >
            <Field label={t('academics.faculty')} error={form.errors.faculty_id}>
                {(field) => (
                    <SelectInput
                        id={field.id}
                        invalid={field.invalid}
                        value={form.data.faculty_id}
                        onChange={(event) => form.setData('faculty_id', Number(event.target.value))}
                    >
                        {faculties.map((faculty) => (
                            <option key={faculty.id} value={faculty.id}>
                                {faculty.code} · {faculty.name}
                            </option>
                        ))}
                    </SelectInput>
                )}
            </Field>
            <Field label={t('academics.code')} error={form.errors.code}>
                {(field) => (
                    <TextInput
                        id={field.id}
                        invalid={field.invalid}
                        mono
                        value={form.data.code}
                        onChange={(event) => form.setData('code', event.target.value.toUpperCase())}
                    />
                )}
            </Field>
            <Field label={t('academics.name')} error={form.errors.name}>
                {(field) => (
                    <TextInput
                        id={field.id}
                        invalid={field.invalid}
                        value={form.data.name}
                        onChange={(event) => form.setData('name', event.target.value)}
                    />
                )}
            </Field>
            <Field label={t('academics.nameFr')} error={form.errors.name_fr}>
                {(field) => (
                    <TextInput
                        id={field.id}
                        invalid={field.invalid}
                        value={form.data.name_fr}
                        onChange={(event) => form.setData('name_fr', event.target.value)}
                    />
                )}
            </Field>
        </FormDrawer>
    );
}

function AppointmentDrawer({
    role,
    unitId,
    unitName,
    people,
    onClose,
}: {
    role: 'dean' | 'head_of_department';
    unitId: number;
    unitName: string;
    people: Person[];
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const form = useForm({ role, unit_id: unitId, user_id: people[0]?.id ?? 0 });

    return (
        <FormDrawer
            title={`${role === 'dean' ? t('academics.appointDean') : t('academics.appointHead')} · ${unitName}`}
            processing={form.processing}
            onSubmit={() => form.post('/staff/academics/appointments', { preserveScroll: true, onSuccess: onClose })}
            onClose={onClose}
        >
            <Field label={t('academics.person')} hint={t('academics.appointHint')} error={form.errors.user_id}>
                {(field) => (
                    <SelectInput
                        id={field.id}
                        aria-describedby={field.describedBy}
                        invalid={field.invalid}
                        value={form.data.user_id}
                        onChange={(event) => form.setData('user_id', Number(event.target.value))}
                    >
                        {people.map((person) => (
                            <option key={person.id} value={person.id}>
                                {person.name}
                            </option>
                        ))}
                    </SelectInput>
                )}
            </Field>
            {form.errors.unit_id && <p className="text-xs text-danger">{form.errors.unit_id}</p>}
        </FormDrawer>
    );
}

Structure.layout = AcademicsLayout;
