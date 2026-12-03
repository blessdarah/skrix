import { Head, router, useForm, usePage } from '@inertiajs/react';
import { CircleCheck, Plus, Upload, X } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';

import { Button } from '@/components/Button';
import { Drawer } from '@/components/Drawer';
import { Field, SelectInput, TextInput } from '@/components/Field';
import { ImportDialog, type ImportReport } from '@/components/ImportDialog';
import { PageHeader } from '@/components/PageHeader';
import { RecordsTable } from '@/components/RecordsTable';
import { ToneBadge } from '@/components/StatusBadge';
import { AcademicsLayout } from '@/layouts/StaffLayout';
import { useTranslation } from '@/lib/i18n';

interface Department {
    id: number;
    code: string;
    name: string;
}

interface Prerequisite {
    required_course_id: number;
    alternative: number;
}

interface Course {
    id: number;
    department_id: number;
    code: string;
    title: string;
    title_fr: string | null;
    credits: number;
    lecture_hours: number;
    tutorial_hours: number;
    practical_hours: number;
    coordinator_id: number | null;
    shared: boolean;
    department?: Department;
    coordinator?: { name: string };
    prerequisites?: Prerequisite[];
}

interface Option {
    id: number;
    code: string;
    title: string;
}

interface Props {
    courses: {
        data: Course[];
        current_page: number;
        per_page: number;
        total: number;
        from: number | null;
        to: number | null;
    };
    equivalents: Record<string, number[]>;
    filters: { search: string; department_id: number };
    departments: Department[];
    editable: number[];
    options: Option[];
    people: Array<{ id: number; name: string }>;
}

function visit(params: Record<string, string | number | undefined>) {
    const query = Object.fromEntries(Object.entries(params).filter(([, value]) => value !== '' && value !== 0));
    router.get('/staff/academics/courses', query, { preserveState: true, preserveScroll: true, replace: true });
}

function xsrfToken() {
    const cookie = document.cookie.split('; ').find((part) => part.startsWith('XSRF-TOKEN='));

    return cookie ? decodeURIComponent(cookie.split('=')[1]) : '';
}

async function checkImport(file: File): Promise<ImportReport> {
    const body = new FormData();
    body.append('file', file);
    const response = await fetch('/staff/academics/course-import-checks', {
        method: 'POST',
        body,
        headers: { Accept: 'application/json', 'X-XSRF-TOKEN': xsrfToken() },
    });
    const payload = await response.json();
    if (!response.ok) {
        const message = payload?.errors?.file ?? payload?.message ?? response.statusText;
        return { ready: 0, errors: [{ row: 1, problem: Array.isArray(message) ? message[0] : String(message) }] };
    }

    return payload as ImportReport;
}

function commitImport(file: File) {
    return new Promise<void>((resolve, reject) =>
        router.post(
            '/staff/academics/course-imports',
            { file },
            { forceFormData: true, preserveScroll: true, onSuccess: () => resolve(), onError: () => reject() },
        ),
    );
}

export default function Courses({ courses, equivalents, filters, departments, editable, options, people }: Props) {
    const { t, locale } = useTranslation();
    const imported = usePage().flash.imported as number | undefined;
    const [search, setSearch] = useState(filters.search);
    const [editing, setEditing] = useState<Course | 'new' | null>(null);
    const [importing, setImporting] = useState(false);
    const first = useRef(true);
    const codes = Object.fromEntries(options.map((option) => [option.id, option.code]));
    const department = departments.find((d) => d.id === filters.department_id);

    useEffect(() => {
        if (first.current) {
            first.current = false;
            return;
        }
        const timer = setTimeout(() => visit({ search, department_id: filters.department_id }), 300);
        return () => clearTimeout(timer);
    }, [search, filters.department_id]);

    const titled = (course: Course) => (locale === 'fr' && course.title_fr ? course.title_fr : course.title);
    const prerequisites = (course: Course) => {
        const groups = new Map<number, string[]>();
        for (const p of course.prerequisites ?? []) {
            groups.set(p.alternative, [...(groups.get(p.alternative) ?? []), codes[p.required_course_id] ?? '?']);
        }

        return [...groups.values()]
            .map((group) => (group.length > 1 ? `(${group.join(` ${t('academics.orLabel')} `)})` : group[0]))
            .join(` ${t('academics.andLabel')} `);
    };

    return (
        <>
            <Head title={t('academics.courses')} />
            <div className="mx-auto flex max-w-page flex-col gap-6">
                <PageHeader
                    title={t('academics.courses')}
                    lead={t('academics.coursesLead')}
                    actions={
                        editable.length > 0 && (
                            <>
                                <Button icon={<Upload className="size-4" />} onClick={() => setImporting(true)}>
                                    {t('academics.importCourses')}
                                </Button>
                                <Button
                                    variant="primary"
                                    icon={<Plus className="size-4" />}
                                    onClick={() => setEditing('new')}
                                >
                                    {t('academics.addCourse')}
                                </Button>
                            </>
                        )
                    }
                />

                {imported !== undefined && (
                    <p
                        role="status"
                        className="flex items-center gap-2 rounded-md bg-leaf-50 px-4 py-3 text-base text-leaf-700"
                    >
                        <CircleCheck className="size-4" aria-hidden />
                        {t('academics.imported', { count: imported })}
                    </p>
                )}

                <div className="flex items-center gap-3">
                    <label className="text-sm text-text-muted" htmlFor="department-filter">
                        {t('academics.department')}
                    </label>
                    <SelectInput
                        id="department-filter"
                        className="w-64"
                        value={filters.department_id || ''}
                        onChange={(event) => visit({ search, department_id: Number(event.target.value) })}
                    >
                        <option value="">{t('academics.allDepartments')}</option>
                        {departments.map((d) => (
                            <option key={d.id} value={d.id}>
                                {d.code} · {d.name}
                            </option>
                        ))}
                    </SelectInput>
                </div>

                <RecordsTable
                    rows={courses.data}
                    rowKey={(course) => course.id}
                    search={{ value: search, onChange: setSearch }}
                    filters={
                        department
                            ? [{ key: 'department', label: t('academics.department'), value: department.code }]
                            : []
                    }
                    onRemoveFilter={() => visit({ search })}
                    onClearFilters={() => {
                        setSearch('');
                        visit({});
                    }}
                    onRowClick={(course) => setEditing(course)}
                    pagination={{
                        from: courses.from ?? 0,
                        to: courses.to ?? 0,
                        total: courses.total,
                        perPage: courses.per_page,
                        onPrevious: () =>
                            visit({ search, department_id: filters.department_id, page: courses.current_page - 1 }),
                        onNext: () =>
                            visit({ search, department_id: filters.department_id, page: courses.current_page + 1 }),
                    }}
                    columns={[
                        {
                            key: 'code',
                            header: t('academics.code'),
                            width: '120px',
                            cell: (c) => <span className="font-mono font-semibold">{c.code}</span>,
                        },
                        {
                            key: 'title',
                            header: t('academics.title'),
                            cell: (c) => (
                                <div className="flex items-center gap-2">
                                    <span>{titled(c)}</span>
                                    {c.shared && <ToneBadge tone="info">{t('academics.shared')}</ToneBadge>}
                                </div>
                            ),
                        },
                        { key: 'department', header: t('academics.department'), cell: (c) => c.department?.code },
                        { key: 'credits', header: t('academics.credits'), align: 'end', cell: (c) => c.credits },
                        {
                            key: 'hours',
                            header: t('academics.hours'),
                            align: 'end',
                            cell: (c) => (
                                <span className="whitespace-nowrap">{`${c.lecture_hours} / ${c.tutorial_hours} / ${c.practical_hours}`}</span>
                            ),
                        },
                        {
                            key: 'prerequisites',
                            header: t('academics.prerequisites'),
                            cell: (c) => (
                                <span className="font-mono text-sm text-text-muted">{prerequisites(c) || '—'}</span>
                            ),
                        },
                        {
                            key: 'coordinator',
                            header: t('academics.coordinator'),
                            cell: (c) => c.coordinator?.name ?? '—',
                        },
                    ]}
                />
            </div>

            {editing && (
                <CourseDrawer
                    course={editing === 'new' ? null : editing}
                    equivalents={editing === 'new' ? [] : (equivalents[editing.id] ?? [])}
                    departments={departments.filter((d) => editable.includes(d.id))}
                    readOnly={editing !== 'new' && !editable.includes(editing.department_id)}
                    options={options}
                    people={people}
                    onClose={() => setEditing(null)}
                />
            )}

            <ImportDialog
                open={importing}
                onClose={() => setImporting(false)}
                title={t('academics.importCoursesTitle')}
                check={checkImport}
                commit={commitImport}
            />
        </>
    );
}

function CourseDrawer({
    course,
    equivalents,
    departments,
    readOnly,
    options,
    people,
    onClose,
}: {
    course: Course | null;
    equivalents: number[];
    departments: Department[];
    readOnly: boolean;
    options: Option[];
    people: Props['people'];
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const form = useForm({
        department_id: course?.department_id ?? departments[0]?.id ?? 0,
        code: course?.code ?? '',
        title: course?.title ?? '',
        title_fr: course?.title_fr ?? '',
        credits: course?.credits ?? 6,
        lecture_hours: course?.lecture_hours ?? 0,
        tutorial_hours: course?.tutorial_hours ?? 0,
        practical_hours: course?.practical_hours ?? 0,
        coordinator_id: course?.coordinator_id ?? null,
        shared: course?.shared ?? false,
        prerequisites: (course?.prerequisites ?? []).map((p) => ({
            course_id: p.required_course_id,
            alternative: p.alternative,
        })),
        equivalents,
    });
    const choices = options.filter((option) => option.id !== course?.id);
    const groups = [...new Set(form.data.prerequisites.map((p) => p.alternative))].sort((a, b) => a - b);
    const nextGroup = Math.max(0, ...groups) + 1;

    const submit = () => {
        form.transform((data) => ({
            ...data,
            title_fr: data.title_fr || null,
            prerequisites: data.prerequisites.filter((p) => p.course_id > 0),
            equivalents: data.equivalents.filter((id) => id > 0),
        }));
        const params = { preserveScroll: true, onSuccess: onClose };
        if (course) form.put(`/staff/academics/courses/${course.id}`, params);
        else form.post('/staff/academics/courses', params);
    };

    const number = (key: 'credits' | 'lecture_hours' | 'tutorial_hours' | 'practical_hours', label: string) => (
        <Field label={label} error={form.errors[key]}>
            {(field) => (
                <TextInput
                    id={field.id}
                    invalid={field.invalid}
                    type="number"
                    min={0}
                    disabled={readOnly}
                    value={form.data[key]}
                    onChange={(event) => form.setData(key, Number(event.target.value))}
                />
            )}
        </Field>
    );

    return (
        <Drawer
            open
            onClose={onClose}
            width={520}
            title={course ? `${course.code} · ${course.title}` : t('academics.addCourse')}
            footer={
                <>
                    <Button onClick={onClose}>{t('common.cancel')}</Button>
                    {!readOnly && (
                        <Button variant="primary" loading={form.processing} onClick={submit}>
                            {t('common.save')}
                        </Button>
                    )}
                </>
            }
        >
            <Field label={t('academics.department')} error={form.errors.department_id}>
                {(field) => (
                    <SelectInput
                        id={field.id}
                        invalid={field.invalid}
                        disabled={readOnly}
                        value={form.data.department_id}
                        onChange={(event) => form.setData('department_id', Number(event.target.value))}
                    >
                        {(readOnly && course?.department ? [course.department] : departments).map((d) => (
                            <option key={d.id} value={d.id}>
                                {d.code} · {d.name}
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
                        disabled={readOnly}
                        value={form.data.code}
                        onChange={(event) => form.setData('code', event.target.value.toUpperCase())}
                    />
                )}
            </Field>
            <Field label={t('academics.title')} error={form.errors.title}>
                {(field) => (
                    <TextInput
                        id={field.id}
                        invalid={field.invalid}
                        disabled={readOnly}
                        value={form.data.title}
                        onChange={(event) => form.setData('title', event.target.value)}
                    />
                )}
            </Field>
            <Field label={t('academics.titleFr')} error={form.errors.title_fr}>
                {(field) => (
                    <TextInput
                        id={field.id}
                        invalid={field.invalid}
                        disabled={readOnly}
                        value={form.data.title_fr}
                        onChange={(event) => form.setData('title_fr', event.target.value)}
                    />
                )}
            </Field>
            <div className="grid grid-cols-2 gap-3">
                {number('credits', t('academics.credits'))}
                {number('lecture_hours', t('academics.lectureHours'))}
                {number('tutorial_hours', t('academics.tutorialHours'))}
                {number('practical_hours', t('academics.practicalHours'))}
            </div>
            <Field label={t('academics.coordinator')} error={form.errors.coordinator_id}>
                {(field) => (
                    <SelectInput
                        id={field.id}
                        invalid={field.invalid}
                        disabled={readOnly}
                        value={form.data.coordinator_id ?? ''}
                        onChange={(event) => form.setData('coordinator_id', Number(event.target.value) || null)}
                    >
                        <option value="">{t('academics.none')}</option>
                        {(readOnly && course?.coordinator
                            ? [{ id: course.coordinator_id ?? 0, name: course.coordinator.name }]
                            : people
                        ).map((person) => (
                            <option key={person.id} value={person.id}>
                                {person.name}
                            </option>
                        ))}
                    </SelectInput>
                )}
            </Field>
            <label className="flex items-center gap-2 text-base text-text">
                <input
                    type="checkbox"
                    className="size-4 accent-primary"
                    disabled={readOnly}
                    checked={form.data.shared}
                    onChange={(event) => form.setData('shared', event.target.checked)}
                />
                {t('academics.shared')}
            </label>

            <section className="flex flex-col gap-2">
                <h3 className="text-base font-semibold text-text">{t('academics.prerequisites')}</h3>
                <p className="text-sm text-text-muted">{t('academics.prerequisitesHint')}</p>
                {groups.map((group, index) => (
                    <div key={group} className="flex flex-col gap-2 rounded-md border border-border p-3">
                        <span className="text-xs font-semibold tracking-caps text-text-muted uppercase">
                            {t('academics.group', { number: index + 1 })}
                        </span>
                        {form.data.prerequisites.map((p, i) =>
                            p.alternative !== group ? null : (
                                <CoursePicker
                                    key={i}
                                    value={p.course_id}
                                    options={choices}
                                    disabled={readOnly}
                                    onChange={(id) =>
                                        form.setData(
                                            'prerequisites',
                                            form.data.prerequisites.map((item, j) =>
                                                j === i ? { ...item, course_id: id } : item,
                                            ),
                                        )
                                    }
                                    onRemove={() =>
                                        form.setData(
                                            'prerequisites',
                                            form.data.prerequisites.filter((_, j) => j !== i),
                                        )
                                    }
                                />
                            ),
                        )}
                        {!readOnly && (
                            <Button
                                size="sm"
                                variant="ghost"
                                icon={<Plus className="size-3.5" />}
                                onClick={() =>
                                    form.setData('prerequisites', [
                                        ...form.data.prerequisites,
                                        { course_id: 0, alternative: group },
                                    ])
                                }
                            >
                                {t('academics.orLabel')}…
                            </Button>
                        )}
                    </div>
                ))}
                {!readOnly && (
                    <Button
                        size="sm"
                        icon={<Plus className="size-3.5" />}
                        onClick={() =>
                            form.setData('prerequisites', [
                                ...form.data.prerequisites,
                                { course_id: 0, alternative: nextGroup },
                            ])
                        }
                    >
                        {t('academics.addGroup')}
                    </Button>
                )}
                {form.errors.prerequisites && <p className="text-xs text-danger">{form.errors.prerequisites}</p>}
            </section>

            <section className="flex flex-col gap-2">
                <h3 className="text-base font-semibold text-text">{t('academics.equivalents')}</h3>
                <p className="text-sm text-text-muted">{t('academics.equivalentsHint')}</p>
                {form.data.equivalents.map((id, i) => (
                    <CoursePicker
                        key={i}
                        value={id}
                        options={choices}
                        disabled={readOnly}
                        onChange={(next) =>
                            form.setData(
                                'equivalents',
                                form.data.equivalents.map((item, j) => (j === i ? next : item)),
                            )
                        }
                        onRemove={() =>
                            form.setData(
                                'equivalents',
                                form.data.equivalents.filter((_, j) => j !== i),
                            )
                        }
                    />
                ))}
                {!readOnly && (
                    <Button
                        size="sm"
                        icon={<Plus className="size-3.5" />}
                        onClick={() => form.setData('equivalents', [...form.data.equivalents, 0])}
                    >
                        {t('academics.addPrerequisite')}
                    </Button>
                )}
                {form.errors.equivalents && <p className="text-xs text-danger">{form.errors.equivalents}</p>}
            </section>
        </Drawer>
    );
}

function CoursePicker({
    value,
    options,
    disabled,
    onChange,
    onRemove,
}: {
    value: number;
    options: Option[];
    disabled: boolean;
    onChange: (id: number) => void;
    onRemove: () => void;
}) {
    const { t } = useTranslation();

    return (
        <div className="flex items-center gap-2">
            <SelectInput
                className="grow"
                aria-label={t('academics.choose')}
                disabled={disabled}
                value={value || ''}
                onChange={(event) => onChange(Number(event.target.value))}
            >
                <option value="">{t('academics.choose')}</option>
                {options.map((option) => (
                    <option key={option.id} value={option.id}>
                        {option.code} · {option.title}
                    </option>
                ))}
            </SelectInput>
            {!disabled && (
                <button
                    type="button"
                    aria-label={t('academics.remove')}
                    onClick={onRemove}
                    className="flex size-8 items-center justify-center rounded-md text-text-subtle hover:bg-sand-100"
                >
                    <X className="size-4" />
                </button>
            )}
        </div>
    );
}

Courses.layout = AcademicsLayout;
