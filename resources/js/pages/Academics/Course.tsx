import { Head, Link } from '@inertiajs/react';
import { BookOpen, Pencil } from 'lucide-react';
import { type ReactNode, useState } from 'react';

import { Button } from '@/components/Button';
import { CodePill, CurriculumStatus, DepartmentBadge, DotPill } from '@/components/Catalogue';
import { type Course as CourseRecord, CourseDrawer, type CourseFormProps } from '@/components/CourseDrawer';
import { EmptyState } from '@/components/EmptyState';
import { Breadcrumb } from '@/components/PageHeader';
import { UnderlineTabs } from '@/components/UnderlineTabs';
import { Presence } from '@/components/Drawer';
import { useTranslation } from '@/lib/i18n';
import { AcademicsLayout } from '@/layouts/StaffLayout';

interface Placement {
    programme_id: number;
    programme_code: string;
    programme_name: string;
    curriculum_id: number;
    intake_year: number;
    status: string;
    level: number;
    semester: number;
    kind: 'core' | 'elective';
}

interface Props extends CourseFormProps {
    course: CourseRecord & { department: CourseRecord['department'] & { faculty?: { name: string } } };
    equivalents: Record<string, number[]>;
    linked: Array<{ id: number; code: string; title: string }>;
    placements: Placement[];
    history: Array<{ action: string; at: string; actor: string | null }>;
    assessment: { ca: number; exam: number };
}

export default function Course({ course, equivalents, linked, placements, history, assessment, ...formProps }: Props) {
    const { t, locale } = useTranslation();
    const [tab, setTab] = useState('overview');
    const [editing, setEditing] = useState(false);
    const byId = Object.fromEntries(linked.map((c) => [c.id, c]));
    const requirements = groupPrerequisites(course.prerequisites ?? []);
    const programmes = latestPerProgramme(placements);
    const usual = mostCommon(placements);
    const canEdit = formProps.editable.includes(course.department_id);
    const updated = history[0];
    const date = (value: string) => new Date(value).toLocaleDateString(locale === 'fr' ? 'fr-FR' : 'en-GB');
    const placementLine = (p: Placement) =>
        `${t('academics.level', { level: p.level })} · ${t('academics.semesterN', { number: p.semester })} · ${t(
            p.kind === 'core' ? 'academics.core' : 'academics.elective',
        )}`;

    const prerequisiteList = (limit?: number) =>
        requirements.length === 0 ? (
            <p className="text-base text-text-muted">{t('academics.noPrerequisites')}</p>
        ) : (
            <ul className="flex flex-col gap-2.5">
                {requirements.slice(0, limit).map((group, index) => (
                    <li key={index} className="flex flex-wrap items-center gap-2 text-base">
                        {group.map((id, i) => (
                            <span key={id} className="flex items-center gap-2">
                                {i > 0 && <span className="text-sm text-text-subtle">{t('academics.orLabel')}</span>}
                                <CodePill>{byId[id]?.code ?? '?'}</CodePill>
                                <Link href={`/staff/academics/courses/${id}`} className="hover:text-primary">
                                    {byId[id]?.title}
                                </Link>
                            </span>
                        ))}
                    </li>
                ))}
            </ul>
        );

    const programmeList = (limit?: number) =>
        programmes.length === 0 ? (
            <p className="text-base text-text-muted">{t('academics.notInAnyCurriculum')}</p>
        ) : (
            <ul className="flex flex-col gap-3">
                {programmes.slice(0, limit).map((p) => (
                    <li key={p.programme_id} className="flex flex-col">
                        <Link
                            href={`/staff/academics/curricula/${p.curriculum_id}`}
                            className="text-base font-semibold hover:text-primary"
                        >
                            {p.programme_name}
                        </Link>
                        <span className="text-sm text-text-muted">{placementLine(p)}</span>
                    </li>
                ))}
            </ul>
        );

    return (
        <>
            <Head title={`${course.code} · ${course.title}`} />
            <div className="mx-auto flex max-w-page flex-col gap-5">
                <header className="flex flex-col gap-4">
                    <Breadcrumb
                        icon={<BookOpen className="size-3.5" />}
                        crumbs={[
                            { label: t('staff.academicsPanel.title'), href: '/staff/academics/structure' },
                            { label: t('academics.courses'), href: '/staff/academics/courses' },
                            { label: course.code },
                        ]}
                    />
                    <div className="flex flex-wrap items-start gap-4">
                        <span className="flex size-14 shrink-0 items-center justify-center rounded-xl bg-cobalt-50 text-cobalt-600">
                            <BookOpen className="size-6" aria-hidden />
                        </span>
                        <div className="flex min-w-0 grow flex-col gap-1.5">
                            <h1 className="font-display text-xl font-semibold tracking-tight">{course.title}</h1>
                            <div className="flex flex-wrap items-center gap-2">
                                <CodePill>{course.code}</CodePill>
                                {programmes.length > 0 ? (
                                    <DotPill tone="leaf">{t('academics.inUse')}</DotPill>
                                ) : (
                                    <DotPill tone="sand">{t('academics.notUsed')}</DotPill>
                                )}
                                {course.shared && <DotPill tone="cobalt">{t('academics.shared')}</DotPill>}
                            </div>
                        </div>
                        {canEdit && (
                            <Button size="lg" icon={<Pencil className="size-4" />} onClick={() => setEditing(true)}>
                                {t('academics.edit')}
                            </Button>
                        )}
                    </div>
                </header>

                <UnderlineTabs
                    active={tab}
                    onChange={setTab}
                    tabs={[
                        { key: 'overview', label: t('academics.overview') },
                        { key: 'prerequisites', label: t('academics.prerequisites'), count: requirements.length },
                        { key: 'programmes', label: t('academics.usedInProgrammes'), count: programmes.length },
                        { key: 'history', label: t('academics.history') },
                    ]}
                />

                {tab === 'overview' && (
                    <div className="grid gap-5 lg:grid-cols-[minmax(0,1fr)_320px]">
                        <Card
                            title={t('academics.keyFacts')}
                            aside={
                                updated &&
                                t(updated.actor ? 'academics.updatedBy' : 'academics.updatedOn', {
                                    date: date(updated.at),
                                    name: updated.actor ?? '',
                                })
                            }
                            flush
                        >
                            <dl>
                                <Fact label={t('academics.titleEn')}>{course.title}</Fact>
                                <Fact label={t('academics.titleFr')}>{course.title_fr ?? '—'}</Fact>
                                <Fact label={t('academics.credits')}>{course.credits}</Fact>
                                <Fact label={t('academics.levelLabel')}>
                                    {usual
                                        ? t('academics.usuallyAt', {
                                              level: usual.level,
                                              semester: usual.semester,
                                          })
                                        : '—'}
                                </Fact>
                                <Fact label={t('academics.owningDepartment')}>
                                    <span className="flex flex-wrap items-center gap-2">
                                        {course.department && <DepartmentBadge department={course.department} />}
                                        {course.department?.faculty && (
                                            <span className="text-text-muted">{course.department.faculty.name}</span>
                                        )}
                                    </span>
                                </Fact>
                                <Fact label={t('academics.teachingHours')}>
                                    {t('academics.hoursLine', {
                                        lecture: course.lecture_hours,
                                        tutorial: course.tutorial_hours,
                                        lab: course.practical_hours,
                                    })}
                                </Fact>
                                <Fact label={t('academics.assessment')}>
                                    {t('academics.assessmentLine', { ca: assessment.ca, exam: assessment.exam })}
                                </Fact>
                                <Fact label={t('academics.coordinator')}>{course.coordinator?.name ?? '—'}</Fact>
                            </dl>
                        </Card>
                        <aside className="flex flex-col gap-5">
                            <Card
                                title={t('academics.prerequisites')}
                                aside={requirements.length > 3 && <ViewAll onClick={() => setTab('prerequisites')} />}
                            >
                                {prerequisiteList(3)}
                            </Card>
                            <Card
                                title={t(programmes.length === 1 ? 'academics.usedInOne' : 'academics.usedInCount', {
                                    count: programmes.length,
                                })}
                                aside={programmes.length > 4 && <ViewAll onClick={() => setTab('programmes')} />}
                            >
                                {programmeList(4)}
                            </Card>
                        </aside>
                    </div>
                )}

                {tab === 'prerequisites' && (
                    <div className="grid gap-5 lg:grid-cols-2">
                        <Card title={t('academics.prerequisites')}>{prerequisiteList()}</Card>
                        <Card title={t('academics.equivalents')}>
                            {(equivalents[course.id] ?? []).length === 0 ? (
                                <p className="text-base text-text-muted">{t('academics.noEquivalents')}</p>
                            ) : (
                                <ul className="flex flex-col gap-2.5">
                                    {(equivalents[course.id] ?? []).map((id) => (
                                        <li key={id} className="flex items-center gap-2 text-base">
                                            <CodePill>{byId[id]?.code}</CodePill>
                                            <Link
                                                href={`/staff/academics/courses/${id}`}
                                                className="hover:text-primary"
                                            >
                                                {byId[id]?.title}
                                            </Link>
                                        </li>
                                    ))}
                                </ul>
                            )}
                        </Card>
                    </div>
                )}

                {tab === 'programmes' &&
                    (placements.length === 0 ? (
                        <EmptyState title={t('academics.notInAnyCurriculum')} />
                    ) : (
                        <Card flush>
                            <table className="w-full text-base">
                                <thead>
                                    <tr className="h-10 border-b border-border bg-sand-25 text-left text-xs font-semibold tracking-caps text-text-muted uppercase">
                                        <th className="px-4">{t('academics.programme')}</th>
                                        <th className="px-4">{t('academics.intakeLabel')}</th>
                                        <th className="px-4">{t('academics.placement')}</th>
                                        <th className="px-4">{t('academics.status')}</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    {placements.map((p) => (
                                        <tr
                                            key={`${p.curriculum_id}-${p.level}-${p.semester}`}
                                            className="h-12 border-t border-sand-100 first:border-t-0"
                                        >
                                            <td className="px-4">
                                                <Link
                                                    href={`/staff/academics/curricula/${p.curriculum_id}`}
                                                    className="font-semibold hover:text-primary"
                                                >
                                                    {p.programme_name}
                                                </Link>{' '}
                                                <span className="font-mono text-xs text-text-subtle">
                                                    {p.programme_code}
                                                </span>
                                            </td>
                                            <td className="px-4 tabular-nums">{p.intake_year}</td>
                                            <td className="px-4 text-text-muted">{placementLine(p)}</td>
                                            <td className="px-4">
                                                <CurriculumStatus status={p.status} />
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </Card>
                    ))}

                {tab === 'history' &&
                    (history.length === 0 ? (
                        <EmptyState title={t('academics.noHistory')} />
                    ) : (
                        <Card flush>
                            <ol>
                                {history.map((entry, index) => (
                                    <li
                                        key={index}
                                        className="flex items-center justify-between gap-4 border-t border-sand-100 px-5 py-3 first:border-t-0"
                                    >
                                        <span className="text-base">
                                            {t(
                                                entry.action === 'course.created'
                                                    ? 'academics.courseCreated'
                                                    : 'academics.courseUpdated',
                                            )}
                                            {entry.actor && <span className="text-text-muted"> · {entry.actor}</span>}
                                        </span>
                                        <time className="text-sm text-text-subtle tabular-nums">{date(entry.at)}</time>
                                    </li>
                                ))}
                            </ol>
                        </Card>
                    ))}
            </div>

            <Presence when={editing}>
                {() => (
                    <CourseDrawer
                        {...formProps}
                        course={course}
                        equivalents={equivalents[course.id] ?? []}
                        onClose={() => setEditing(false)}
                    />
                )}
            </Presence>
        </>
    );
}

function Card({
    title,
    aside,
    flush = false,
    children,
}: {
    title?: string;
    aside?: ReactNode;
    flush?: boolean;
    children: ReactNode;
}) {
    return (
        <section className="overflow-hidden rounded-xl border border-border bg-bg">
            {title && (
                <div
                    className={
                        flush
                            ? 'flex items-center justify-between gap-4 border-b border-border px-5 py-4'
                            : 'flex items-center justify-between gap-4 px-5 pt-4'
                    }
                >
                    <h2 className="text-md font-semibold">{title}</h2>
                    {aside && <span className="text-sm text-text-subtle">{aside}</span>}
                </div>
            )}
            <div className={flush ? '' : 'px-5 pt-3 pb-5'}>{children}</div>
        </section>
    );
}

function Fact({ label, children }: { label: string; children: ReactNode }) {
    return (
        <div className="grid grid-cols-[180px_1fr] items-center gap-4 border-t border-sand-100 px-5 py-3 first:border-t-0">
            <dt className="text-sm text-text-muted">{label}</dt>
            <dd className="text-base">{children}</dd>
        </div>
    );
}

function ViewAll({ onClick }: { onClick: () => void }) {
    const { t } = useTranslation();

    return (
        <button type="button" onClick={onClick} className="font-semibold text-cobalt-700">
            {t('academics.viewAll')}
        </button>
    );
}

function groupPrerequisites(prerequisites: Array<{ required_course_id: number; alternative: number }>) {
    const groups = new Map<number, number[]>();
    for (const p of prerequisites)
        groups.set(p.alternative, [...(groups.get(p.alternative) ?? []), p.required_course_id]);

    return [...groups.entries()].sort(([a], [b]) => a - b).map(([, ids]) => ids);
}

/** One line per programme: its newest intake's placement. Placements arrive newest first. */
function latestPerProgramme(placements: Placement[]) {
    const seen = new Set<number>();

    return placements.filter((p) => !seen.has(p.programme_id) && seen.add(p.programme_id));
}

function mostCommon(placements: Placement[]) {
    const tally = new Map<string, { level: number; semester: number; n: number }>();
    for (const p of placements) {
        const key = `${p.level}-${p.semester}`;
        const entry = tally.get(key) ?? { level: p.level, semester: p.semester, n: 0 };
        tally.set(key, { ...entry, n: entry.n + 1 });
    }

    return [...tally.values()].sort((a, b) => b.n - a.n)[0];
}

Course.layout = AcademicsLayout;
