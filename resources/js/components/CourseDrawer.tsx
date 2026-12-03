import { useForm } from '@inertiajs/react';
import { Info, Plus, Search, X } from 'lucide-react';
import { useRef, useState } from 'react';

import { Button } from '@/components/Button';
import { departmentTone } from '@/components/Catalogue';
import { Drawer } from '@/components/Drawer';
import { Field, SelectInput, TextInput } from '@/components/Field';
import { cn } from '@/lib/cn';
import { useTranslation } from '@/lib/i18n';

export interface Department {
    id: number;
    code: string;
    name: string;
    faculty?: { name: string };
}

export interface Prerequisite {
    required_course_id: number;
    alternative: number;
}

export interface Course {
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

export interface CourseOption {
    id: number;
    code: string;
    title: string;
}

export interface CourseFormProps {
    departments: Department[];
    editable: number[];
    options: CourseOption[];
    people: Array<{ id: number; name: string }>;
}

type Hours = 'lecture_hours' | 'tutorial_hours' | 'practical_hours';

export function CourseDrawer({
    course,
    equivalents,
    departments,
    editable,
    options,
    people,
    onClose,
}: CourseFormProps & { course: Course | null; equivalents: number[]; onClose: () => void }) {
    const { t } = useTranslation();
    const readOnly = course !== null && !editable.includes(course.department_id);
    const choices =
        readOnly && course?.department ? [course.department] : departments.filter((d) => editable.includes(d.id));
    const form = useForm({
        department_id: course?.department_id ?? choices[0]?.id ?? 0,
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
    const department = departments.find((d) => d.id === form.data.department_id);
    const pickable = options.filter((option) => option.id !== course?.id);
    const errorCount = Object.keys(form.errors).length;

    const submit = () => {
        form.transform((data) => ({ ...data, title_fr: data.title_fr || null }));
        const params = { preserveScroll: true, onSuccess: onClose };
        if (course) form.put(`/staff/academics/courses/${course.id}`, params);
        else form.post('/staff/academics/courses', params);
    };

    const hours = (key: Hours, label: string) => (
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
            title={course ? course.code : t('academics.newCourse')}
            subtitle={course ? course.title : t('academics.newCourseSubtitle')}
            footerNote={errorCount > 0 ? t('academics.fixFields', { count: errorCount }) : undefined}
            footer={
                <>
                    <Button onClick={onClose}>{readOnly ? t('common.close') : t('common.cancel')}</Button>
                    {!readOnly && (
                        <Button variant="primary" loading={form.processing} onClick={submit}>
                            {course ? t('common.save') : t('academics.saveCourse')}
                        </Button>
                    )}
                </>
            }
        >
            <div className="grid grid-cols-[1fr_120px] items-start gap-3">
                <Field label={t('academics.courseCode')} error={form.errors.code}>
                    {(field) => (
                        <TextInput
                            id={field.id}
                            invalid={field.invalid}
                            mono
                            disabled={readOnly}
                            placeholder="CSC301"
                            value={form.data.code}
                            onChange={(event) => form.setData('code', event.target.value.toUpperCase())}
                        />
                    )}
                </Field>
                <Field label={t('academics.credits')} error={form.errors.credits}>
                    {(field) => (
                        <TextInput
                            id={field.id}
                            invalid={field.invalid}
                            type="number"
                            min={1}
                            disabled={readOnly}
                            value={form.data.credits}
                            onChange={(event) => form.setData('credits', Number(event.target.value))}
                        />
                    )}
                </Field>
            </div>

            <div className="flex flex-col gap-1.5">
                <span className="text-sm font-semibold text-text">{t('academics.courseTitle')}</span>
                <TextInput
                    aria-label={t('academics.title')}
                    invalid={Boolean(form.errors.title)}
                    leading={<span className="text-xs text-text-subtle">EN</span>}
                    disabled={readOnly}
                    value={form.data.title}
                    onChange={(event) => form.setData('title', event.target.value)}
                />
                <TextInput
                    aria-label={t('academics.titleFr')}
                    invalid={Boolean(form.errors.title_fr)}
                    leading={<span className="text-xs text-text-subtle">FR</span>}
                    disabled={readOnly}
                    value={form.data.title_fr}
                    onChange={(event) => form.setData('title_fr', event.target.value)}
                />
                {(form.errors.title || form.errors.title_fr) && (
                    <p className="text-xs text-danger">{form.errors.title ?? form.errors.title_fr}</p>
                )}
            </div>

            <Field
                label={t('academics.owningDepartment')}
                hint={readOnly ? undefined : t('academics.owningDepartmentHint')}
                error={form.errors.department_id}
            >
                {(field) => (
                    <div className="relative">
                        {department && (
                            <span
                                className={cn(
                                    'pointer-events-none absolute top-1/2 left-2.5 z-10 -translate-y-1/2 rounded-sm px-1.5 font-mono text-xs',
                                    departmentTone(department.id),
                                )}
                            >
                                {department.code}
                            </span>
                        )}
                        <SelectInput
                            id={field.id}
                            invalid={field.invalid}
                            disabled={readOnly}
                            style={department ? { paddingLeft: 64 } : undefined}
                            value={form.data.department_id}
                            onChange={(event) => form.setData('department_id', Number(event.target.value))}
                        >
                            {choices.map((d) => (
                                <option key={d.id} value={d.id}>
                                    {d.faculty ? `${d.name} · ${d.faculty.name}` : d.name}
                                </option>
                            ))}
                        </SelectInput>
                    </div>
                )}
            </Field>

            <div className="grid grid-cols-3 gap-3">
                {hours('lecture_hours', t('academics.lectureHours'))}
                {hours('tutorial_hours', t('academics.tutorialHours'))}
                {hours('practical_hours', t('academics.practicalHours'))}
            </div>

            <CourseTokens
                label={t('academics.prerequisites')}
                hint={t('academics.prerequisitesHint')}
                error={form.errors.prerequisites}
                options={pickable}
                disabled={readOnly}
                groups={form.data.prerequisites.map((p) => ({ id: p.course_id, group: p.alternative }))}
                allowAlternatives
                onChange={(next) =>
                    form.setData(
                        'prerequisites',
                        next.map((item) => ({ course_id: item.id, alternative: item.group })),
                    )
                }
            />

            <CourseTokens
                label={t('academics.equivalents')}
                hint={t('academics.equivalentsHint')}
                error={form.errors.equivalents}
                options={pickable}
                disabled={readOnly}
                groups={form.data.equivalents.map((id, index) => ({ id, group: index + 1 }))}
                onChange={(next) =>
                    form.setData(
                        'equivalents',
                        next.map((item) => item.id),
                    )
                }
            />

            <Field
                label={t('academics.coordinator')}
                aside={t('academics.optional')}
                error={form.errors.coordinator_id}
            >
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

            <label className="flex items-start gap-3 rounded-lg border border-cobalt-100 bg-cobalt-50 p-4">
                <span className="flex size-7 shrink-0 items-center justify-center rounded-full bg-cobalt-600 text-white">
                    <Info className="size-3.5" aria-hidden />
                </span>
                <span className="flex grow flex-col gap-0.5">
                    <span className="text-base font-semibold text-cobalt-800">{t('academics.shared')}</span>
                    <span className="text-sm text-text-muted">{t('academics.sharedHint')}</span>
                </span>
                <input
                    type="checkbox"
                    className="mt-1 size-4 accent-primary"
                    disabled={readOnly}
                    checked={form.data.shared}
                    onChange={(event) => form.setData('shared', event.target.checked)}
                />
            </label>
        </Drawer>
    );
}

interface Token {
    id: number;
    group: number;
}

/**
 * Picks courses as tokens. With alternatives, each token is a requirement
 * and "or" adds a course that can stand in for the others in it.
 */
function CourseTokens({
    label,
    hint,
    error,
    options,
    groups,
    disabled,
    allowAlternatives = false,
    onChange,
}: {
    label: string;
    hint: string;
    error?: string;
    options: CourseOption[];
    groups: Token[];
    disabled: boolean;
    allowAlternatives?: boolean;
    onChange: (next: Token[]) => void;
}) {
    const { t } = useTranslation();
    const [query, setQuery] = useState('');
    const [open, setOpen] = useState(false);
    const [target, setTarget] = useState<number | null>(null);
    const input = useRef<HTMLInputElement>(null);
    const byId = Object.fromEntries(options.map((option) => [option.id, option]));
    const chosen = new Set(groups.map((g) => g.id));
    const requirements = [...new Set(groups.map((g) => g.group))].sort((a, b) => a - b);
    const needle = query.trim().toLowerCase();
    const matches = options
        .filter((o) => !chosen.has(o.id))
        .filter((o) => !needle || o.code.toLowerCase().includes(needle) || o.title.toLowerCase().includes(needle))
        .slice(0, 8);

    const add = (id: number) => {
        onChange([...groups, { id, group: target ?? Math.max(0, ...requirements) + 1 }]);
        setQuery('');
        setTarget(null);
    };

    return (
        <div className="flex flex-col gap-1.5">
            <div className="flex items-baseline justify-between">
                <span className="text-sm font-semibold text-text">{label}</span>
                <span className="text-xs text-text-subtle">{t('academics.optional')}</span>
            </div>
            <div
                className={cn(
                    'relative flex flex-wrap items-center gap-1.5 rounded-md border bg-bg p-1.5 shadow-well',
                    error ? 'border-danger' : open ? 'border-primary' : 'border-sand-300',
                )}
            >
                {requirements.map((group) => (
                    <span
                        key={group}
                        className={cn(
                            'flex h-7 items-center gap-1.5 rounded-md bg-cobalt-50 pr-1 pl-2 text-sm text-cobalt-700',
                            target === group && 'ring-2 ring-cobalt-300',
                        )}
                    >
                        {groups
                            .filter((g) => g.group === group)
                            .map((g, index) => (
                                <span key={g.id} className="flex items-center gap-1">
                                    {index > 0 && (
                                        <span className="text-xs text-cobalt-600">{t('academics.orLabel')}</span>
                                    )}
                                    <span className="font-mono text-xs">{byId[g.id]?.code ?? '?'}</span>
                                    {groups.filter((x) => x.group === group).length === 1 && (
                                        <span className="max-w-[140px] truncate">{byId[g.id]?.title}</span>
                                    )}
                                </span>
                            ))}
                        {!disabled && allowAlternatives && (
                            <button
                                type="button"
                                onClick={() => {
                                    setTarget(group);
                                    input.current?.focus();
                                }}
                                aria-label={t('academics.addAlternative')}
                                title={t('academics.addAlternative')}
                                className="flex size-5 items-center justify-center rounded-sm hover:bg-cobalt-100"
                            >
                                <Plus className="size-3" />
                            </button>
                        )}
                        {!disabled && (
                            <button
                                type="button"
                                onClick={() => onChange(groups.filter((g) => g.group !== group))}
                                aria-label={t('academics.remove')}
                                className="flex size-5 items-center justify-center rounded-sm hover:bg-cobalt-100"
                            >
                                <X className="size-3" />
                            </button>
                        )}
                    </span>
                ))}
                {!disabled && (
                    <span className="flex min-w-[160px] grow items-center gap-1.5 px-1.5">
                        <Search className="size-3.5 text-text-subtle" aria-hidden />
                        <input
                            ref={input}
                            value={query}
                            onChange={(event) => setQuery(event.target.value)}
                            onFocus={() => setOpen(true)}
                            onBlur={() => setTimeout(() => setOpen(false), 150)}
                            placeholder={
                                target !== null ? t('academics.searchAlternative') : t('academics.searchCourses')
                            }
                            aria-label={label}
                            className="h-7 grow bg-transparent text-base outline-none placeholder:text-text-subtle"
                        />
                    </span>
                )}
                {open && matches.length > 0 && (
                    <ul className="absolute top-full right-0 left-0 z-10 mt-1 max-h-64 overflow-y-auto rounded-md bg-bg p-1 shadow-popover">
                        {matches.map((option) => (
                            <li key={option.id}>
                                <button
                                    type="button"
                                    onMouseDown={(event) => event.preventDefault()}
                                    onClick={() => add(option.id)}
                                    className="flex w-full items-center gap-2 rounded-sm px-2 py-1.5 text-left text-base hover:bg-sand-100"
                                >
                                    <span className="w-16 shrink-0 font-mono text-xs text-text-muted">
                                        {option.code}
                                    </span>
                                    <span className="truncate">{option.title}</span>
                                </button>
                            </li>
                        ))}
                    </ul>
                )}
            </div>
            <p className={cn('text-xs', error ? 'text-danger' : 'text-text-subtle')}>{error ?? hint}</p>
        </div>
    );
}
