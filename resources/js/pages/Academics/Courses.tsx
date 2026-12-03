import { Head, Link, router, usePage } from '@inertiajs/react';
import { BookOpen, CircleCheck, Pencil, Plus, Upload } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';

import { Button } from '@/components/Button';
import { CodePill, DepartmentBadge } from '@/components/Catalogue';
import { type Course, CourseDrawer, type CourseFormProps } from '@/components/CourseDrawer';
import { Glance } from '@/components/Glance';
import { PageHeader } from '@/components/PageHeader';
import { RecordsTable } from '@/components/RecordsTable';
import { Presence } from '@/components/Drawer';
import { useTranslation } from '@/lib/i18n';
import { AcademicsLayout } from '@/layouts/StaffLayout';

interface Props extends CourseFormProps {
    courses: {
        data: Course[];
        current_page: number;
        per_page: number;
        total: number;
        from: number | null;
        to: number | null;
    };
    equivalents: Record<string, number[]>;
    usedIn: Record<string, number>;
    glance: { total: number; shared: number; unused: number; credits: number };
    filters: { search: string; department_id: number };
}

function visit(params: Record<string, string | number | undefined>) {
    const query = Object.fromEntries(Object.entries(params).filter(([, value]) => value !== '' && value !== 0));
    router.get('/staff/academics/courses', query, { preserveState: true, preserveScroll: true, replace: true });
}

export default function Courses({ courses, equivalents, usedIn, glance, filters, ...formProps }: Props) {
    const { t } = useTranslation();
    const { url, flash } = usePage();
    const imported = flash.imported as number | undefined;
    const { departments, editable } = formProps;
    const [search, setSearch] = useState(filters.search);
    const [editing, setEditing] = useState<Course | 'new' | null>(
        new URLSearchParams(url.split('?')[1]).has('new') && editable.length > 0 ? 'new' : null,
    );
    const first = useRef(true);
    const department = departments.find((d) => d.id === filters.department_id);

    useEffect(() => {
        if (first.current) {
            first.current = false;
            return;
        }
        const timer = setTimeout(() => visit({ search, department_id: filters.department_id }), 300);
        return () => clearTimeout(timer);
    }, [search, filters.department_id]);

    return (
        <>
            <Head title={t('academics.courses')} />
            <div className="mx-auto flex max-w-page flex-col gap-5">
                <PageHeader
                    crumbs={[
                        { label: t('staff.academicsPanel.title'), href: '/staff/academics/structure' },
                        { label: t('academics.courses') },
                    ]}
                    moduleIcon={<BookOpen className="size-3.5" />}
                    title={t('academics.courses')}
                    lead={t('academics.coursesLead')}
                    actions={
                        editable.length > 0 && (
                            <>
                                <Button
                                    size="lg"
                                    icon={<Upload className="size-4" />}
                                    href="/staff/academics/course-imports/create"
                                >
                                    {t('academics.import')}
                                </Button>
                                <Button
                                    size="lg"
                                    variant="primary"
                                    icon={<Plus className="size-4" />}
                                    onClick={() => setEditing('new')}
                                >
                                    {t('academics.newCourse')}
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

                <Glance
                    title={t('academics.courseGlance')}
                    lead={t('academics.courseGlanceLead')}
                    stats={[
                        { label: t('academics.glanceCourses'), value: glance.total },
                        { label: t('academics.glanceShared'), value: glance.shared },
                        { label: t('academics.glanceUnused'), value: glance.unused },
                        {
                            label: t('academics.glanceAverageCredits'),
                            value: glance.total ? (glance.credits / glance.total).toFixed(1) : '—',
                        },
                    ]}
                />

                <RecordsTable
                    rows={courses.data}
                    rowKey={(course) => course.id}
                    search={{ value: search, onChange: setSearch, placeholder: t('academics.searchCodeOrTitle') }}
                    filters={
                        department
                            ? [{ key: 'department', label: t('academics.department'), value: department.name }]
                            : []
                    }
                    onRemoveFilter={() => visit({ search })}
                    onClearFilters={() => {
                        setSearch('');
                        visit({});
                    }}
                    addFilter={
                        !department && (
                            <label className="relative flex h-7 items-center rounded-md border border-dashed border-sand-400 px-2.5 text-sm text-text hover:bg-white">
                                <Plus className="mr-1 size-3" aria-hidden />
                                {t('table.filter')}
                                <select
                                    aria-label={t('academics.department')}
                                    className="absolute inset-0 cursor-pointer opacity-0"
                                    value=""
                                    onChange={(event) => visit({ search, department_id: Number(event.target.value) })}
                                >
                                    <option value="">{t('academics.department')}</option>
                                    {departments.map((d) => (
                                        <option key={d.id} value={d.id}>
                                            {d.name}
                                        </option>
                                    ))}
                                </select>
                            </label>
                        )
                    }
                    summary={t('academics.courseCount', { count: courses.total })}
                    footerNote={glance.unused > 0 ? t('academics.unusedNote', { count: glance.unused }) : undefined}
                    onRowClick={(course) => router.visit(`/staff/academics/courses/${course.id}`)}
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
                            width: '110px',
                            cell: (c) => <CodePill>{c.code}</CodePill>,
                        },
                        {
                            key: 'title',
                            header: t('academics.title'),
                            cell: (c) => (
                                <div className="flex min-w-0 flex-col">
                                    <Link
                                        href={`/staff/academics/courses/${c.id}`}
                                        className="truncate font-semibold hover:text-primary"
                                        onClick={(event) => event.stopPropagation()}
                                    >
                                        {c.title}
                                    </Link>
                                    {c.title_fr && (
                                        <span className="truncate text-xs text-text-subtle">{c.title_fr}</span>
                                    )}
                                </div>
                            ),
                        },
                        {
                            key: 'credits',
                            header: t('academics.credits'),
                            align: 'end',
                            width: '80px',
                            cell: (c) => <span className="text-md font-medium">{c.credits}</span>,
                        },
                        {
                            key: 'department',
                            header: t('academics.department'),
                            width: '180px',
                            cell: (c) => c.department && <DepartmentBadge department={c.department} />,
                        },
                        {
                            key: 'used',
                            header: t('academics.usedIn'),
                            align: 'end',
                            width: '130px',
                            cell: (c) =>
                                usedIn[c.id] ? (
                                    <span className="whitespace-nowrap">
                                        <span className="text-md font-medium">{usedIn[c.id]}</span>{' '}
                                        {usedIn[c.id] === 1
                                            ? t('academics.programmeWord')
                                            : t('academics.programmesWord')}
                                    </span>
                                ) : (
                                    <span className="text-text-subtle">{t('academics.notUsed')}</span>
                                ),
                        },
                        {
                            key: 'shared',
                            header: '',
                            width: '96px',
                            cell: (c) =>
                                c.shared && (
                                    <span className="inline-flex h-6 items-center rounded-full bg-cobalt-50 px-2.5 text-sm font-medium text-cobalt-700">
                                        {t('academics.shared')}
                                    </span>
                                ),
                        },
                        {
                            key: 'actions',
                            header: '',
                            width: '56px',
                            cell: (c) =>
                                editable.includes(c.department_id) && (
                                    <button
                                        type="button"
                                        aria-label={t('academics.editCourse')}
                                        onClick={(event) => {
                                            event.stopPropagation();
                                            setEditing(c);
                                        }}
                                        className="flex size-8 items-center justify-center rounded-md border border-border bg-bg text-text-muted hover:text-text"
                                    >
                                        <Pencil className="size-3.5" />
                                    </button>
                                ),
                        },
                    ]}
                />
            </div>

            <Presence when={editing}>
                {(editing) => (
                    <CourseDrawer
                        {...formProps}
                        course={editing === 'new' ? null : editing}
                        equivalents={editing === 'new' ? [] : (equivalents[editing.id] ?? [])}
                        onClose={() => setEditing(null)}
                    />
                )}
            </Presence>
        </>
    );
}

Courses.layout = AcademicsLayout;
