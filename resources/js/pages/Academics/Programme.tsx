import { Head, Link, router, useForm, usePage } from '@inertiajs/react';
import {
    BookOpenCheck,
    ChevronDown,
    CircleCheck,
    GraduationCap,
    ListChecks,
    Pencil,
    Plus,
    Search,
    Send,
    Stamp,
    TriangleAlert,
    X,
} from 'lucide-react';
import { useState } from 'react';

import { type ApprovalStep, ApprovalTimeline } from '@/components/ApprovalTimeline';
import { Button } from '@/components/Button';
import { CodePill, departmentTone, DotPill } from '@/components/Catalogue';
import { Drawer, Modal, Presence } from '@/components/Drawer';
import { EmptyState } from '@/components/EmptyState';
import { Field, TextArea, TextInput } from '@/components/Field';
import { Glance } from '@/components/Glance';
import { Breadcrumb } from '@/components/PageHeader';
import {
    type Cycle,
    CurriculumDrawer,
    type Department,
    type Option,
    OptionDrawer,
    type Programme as ProgrammeRecord,
    ProgrammeDrawer,
} from '@/components/ProgrammeDrawers';
import { SegmentedTabs } from '@/components/SegmentedTabs';
import { UnderlineTabs } from '@/components/UnderlineTabs';
import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';
import { AcademicsLayout } from '@/layouts/StaffLayout';

type Kind = 'core' | 'elective';

interface Entry {
    id: number;
    course_id: number;
    level: number;
    semester: number;
    kind: Kind;
    course?: { code: string; title: string; credits: number };
}

interface Term {
    level: number;
    semester: number;
    min_credits: number;
    max_credits: number;
}

interface Curriculum {
    id: number;
    intake_year: number;
    status: string;
    created_by_id: number;
    option?: { code: string; name: string } | null;
    courses?: Entry[];
    terms?: Term[];
}

interface Intake {
    id: number;
    intake_year: number;
    option: string | null;
    programme_option_id: number | null;
    status: string;
}

interface Change {
    action: string;
    at: string;
    actor: string | null;
}

interface Props {
    programme: ProgrammeRecord & { department?: Department; options?: Option[] };
    intakes: Intake[];
    departments: Department[];
    canManage: boolean;
    cycles: Cycle[];
    rules: { min_credits: number; max_credits: number; pass_mark: number };
    curriculum: Curriculum | null;
    levels?: number[];
    problems?: string[];
    steps?: ApprovalStep[];
    history?: Array<{ action: string; actor: string; comment: string | null; at: string }>;
    changes?: Change[];
    courses?: CourseOption[];
    canEdit?: boolean;
    canSubmit?: boolean;
    canPublish?: boolean;
}

interface CourseOption {
    id: number;
    code: string;
    title: string;
    credits: number;
}

type Slot = { level: number; semester: number };

type Editing =
    | { type: 'programme' }
    | { type: 'option'; option: Option | null }
    | { type: 'curriculum' }
    | { type: 'add'; slot: Slot }
    | { type: 'limits'; slot: Slot }
    | { type: 'submit' };

export default function Programme(props: Props) {
    const { programme, intakes, curriculum, canManage, rules, problems = [], canEdit = false } = props;
    const { t, locale } = useTranslation();
    const { flash } = usePage();
    const [tab, setTab] = useState(curriculum ? 'curriculum' : 'overview');
    const [editing, setEditing] = useState<Editing | null>(null);
    const close = () => setEditing(null);
    const published = intakes.find((i) => i.status === 'published');
    const entries = curriculum?.courses ?? [];
    const totalCredits = entries.reduce((sum, e) => sum + (e.course?.credits ?? 0), 0);
    const levels = props.levels ?? [];
    const department = programme.department;
    const when = (at: string) =>
        new Date(at).toLocaleString(locale === 'fr' ? 'fr-FR' : 'en-GB', {
            day: 'numeric',
            month: 'short',
            hour: '2-digit',
            minute: '2-digit',
        });

    return (
        <>
            <Head title={programme.name} />
            <div className="mx-auto flex max-w-page flex-col gap-5">
                <header className="flex flex-col gap-4">
                    <Breadcrumb
                        icon={<GraduationCap className="size-3.5" />}
                        crumbs={[
                            { label: t('staff.academicsPanel.title'), href: '/staff/academics/structure' },
                            { label: t('academics.programmes'), href: '/staff/academics/programmes' },
                            { label: programme.name },
                        ]}
                    />
                    <div className="flex flex-wrap items-start gap-4">
                        <span
                            className={cn(
                                'flex size-14 shrink-0 items-center justify-center rounded-xl font-display text-md font-semibold',
                                department ? departmentTone(department.id) : 'bg-sand-100',
                            )}
                        >
                            {department?.code}
                        </span>
                        <div className="flex min-w-0 grow flex-col gap-1.5">
                            <h1 className="font-display text-xl font-semibold tracking-tight">{programme.name}</h1>
                            <div className="flex flex-wrap items-center gap-2">
                                <CodePill>{programme.code}</CodePill>
                                {published && (
                                    <DotPill tone="cobalt">
                                        {t('academics.publishedIntake', { year: published.intake_year })}
                                    </DotPill>
                                )}
                                {curriculum && curriculum.status !== 'published' && (
                                    <DotPill tone={curriculum.status === 'returned' ? 'red' : 'sand'}>
                                        {t('academics.intakeStatus', {
                                            status: t(
                                                `academics.curriculumStatuses.${curriculum.status}` as TranslationKey,
                                            ),
                                            year: curriculum.intake_year,
                                        })}
                                    </DotPill>
                                )}
                            </div>
                        </div>
                        <div className="flex flex-wrap items-center gap-3">
                            {canEdit && problems.length > 0 && (
                                <button
                                    type="button"
                                    onClick={() => setTab('curriculum')}
                                    className="flex items-center gap-1.5 text-sm font-semibold text-amber-700"
                                >
                                    <span className="size-1.5 rounded-full bg-amber-500" aria-hidden />
                                    {problems.length === 1
                                        ? t('academics.oneIssue')
                                        : t('academics.issuesCount', { count: problems.length })}
                                </button>
                            )}
                            {canEdit && (
                                <Button
                                    size="lg"
                                    variant={props.canSubmit && problems.length === 0 ? 'primary' : 'secondary'}
                                    icon={<Send className="size-4" />}
                                    disabled={!props.canSubmit || problems.length > 0}
                                    title={props.canSubmit ? undefined : t('academics.onlyHeadSubmits')}
                                    onClick={() => setEditing({ type: 'submit' })}
                                >
                                    {t('academics.submitForApproval')}
                                </Button>
                            )}
                            {props.canPublish && curriculum && (
                                <Button
                                    size="lg"
                                    variant="primary"
                                    icon={<Stamp className="size-4" />}
                                    onClick={() =>
                                        router.post(
                                            `/staff/academics/curricula/${curriculum.id}/publication`,
                                            {},
                                            { preserveScroll: true },
                                        )
                                    }
                                >
                                    {t('academics.publish')}
                                </Button>
                            )}
                        </div>
                    </div>
                </header>

                {(flash.status === 'submitted' || flash.status === 'published') && (
                    <p
                        role="status"
                        className="flex items-center gap-2 rounded-md bg-leaf-50 px-4 py-3 text-base text-leaf-700"
                    >
                        <CircleCheck className="size-4" aria-hidden />
                        {t(flash.status === 'submitted' ? 'academics.submitted' : 'academics.published')}
                    </p>
                )}

                <Glance
                    title={t('academics.programmeGlance')}
                    lead={[
                        department?.faculty?.name,
                        department?.code,
                        t('academics.yearsCount', { count: programme.duration_years }),
                        curriculum && t('academics.creditsCount', { count: totalCredits }),
                    ]
                        .filter(Boolean)
                        .join(' · ')}
                    stats={[
                        { label: t('academics.glanceLevels'), value: programme.duration_years },
                        { label: t('academics.glanceCourses'), value: entries.length },
                        { label: t('academics.glanceCredits'), value: totalCredits },
                        { label: t('academics.glanceIntakes'), value: intakes.length },
                    ]}
                />

                <UnderlineTabs
                    active={tab}
                    onChange={setTab}
                    tabs={[
                        { key: 'overview', label: t('academics.overview') },
                        { key: 'curriculum', label: t('academics.curriculum') },
                        {
                            key: 'approvals',
                            label: t('academics.approvals'),
                            count: props.history?.length || undefined,
                        },
                        { key: 'history', label: t('academics.history') },
                    ]}
                />

                {tab === 'overview' && (
                    <Overview
                        programme={programme}
                        canManage={canManage}
                        onEdit={() => setEditing({ type: 'programme' })}
                        onOption={(option) => setEditing({ type: 'option', option })}
                    />
                )}

                {tab === 'curriculum' &&
                    (curriculum ? (
                        <div className="flex flex-col gap-4">
                            <div className="flex flex-wrap items-center gap-3">
                                <label className="relative flex h-10 items-center gap-2 rounded-md border border-sand-300 bg-bg pr-9 pl-3 shadow-raised">
                                    <span className="font-mono text-sm font-semibold">{curriculum.intake_year}</span>
                                    <span className="text-base">
                                        {t(`academics.curriculumStatuses.${curriculum.status}` as TranslationKey)}
                                        {curriculum.option ? ` · ${curriculum.option.name}` : ''}
                                    </span>
                                    <ChevronDown
                                        className="pointer-events-none absolute right-3 size-4 text-text-subtle"
                                        aria-hidden
                                    />
                                    <select
                                        aria-label={t('academics.intakeLabel')}
                                        className="absolute inset-0 cursor-pointer opacity-0"
                                        value={curriculum.id}
                                        onChange={(event) =>
                                            router.visit(`/staff/academics/curricula/${event.target.value}`)
                                        }
                                    >
                                        {intakes.map((intake) => (
                                            <option key={intake.id} value={intake.id}>
                                                {t('academics.intake', { year: intake.intake_year })} ·{' '}
                                                {t(`academics.curriculumStatuses.${intake.status}` as TranslationKey)}
                                                {intake.option ? ` · ${intake.option}` : ''}
                                            </option>
                                        ))}
                                    </select>
                                </label>
                                {canManage && (
                                    <Button
                                        icon={<Plus className="size-4" />}
                                        onClick={() => setEditing({ type: 'curriculum' })}
                                    >
                                        {t('academics.newIntake')}
                                    </Button>
                                )}
                                {props.changes?.[0] && (
                                    <span className="text-xs text-text-subtle">
                                        {props.changes[0].actor
                                            ? t('academics.savedBy', {
                                                  when: when(props.changes[0].at),
                                                  name: props.changes[0].actor,
                                              })
                                            : t('academics.savedAt', { when: when(props.changes[0].at) })}
                                    </span>
                                )}
                                <div className="ml-auto flex items-center gap-4 text-sm">
                                    <span className="text-text-muted">
                                        {t('academics.programmeTotal')}{' '}
                                        <span className="font-semibold text-text tabular-nums">
                                            {totalCredits} / {target(curriculum, levels, rules)}
                                        </span>
                                    </span>
                                    <span className="h-5 w-px bg-border" aria-hidden />
                                    <Link
                                        href="/staff/academics/rules"
                                        className="flex items-center gap-1.5 font-semibold text-cobalt-700"
                                    >
                                        <ListChecks className="size-4" aria-hidden />
                                        {t('academics.creditRules')}
                                    </Link>
                                </div>
                            </div>

                            <div className="flex flex-wrap items-center gap-2">
                                <span className="text-xs font-semibold tracking-caps text-text-muted uppercase">
                                    {t('academics.rulesLabel')}
                                </span>
                                {[
                                    t('academics.ruleCredits', { min: rules.min_credits, max: rules.max_credits }),
                                    t('academics.ruleCore'),
                                    t('academics.rulePass', { mark: rules.pass_mark }),
                                ].map((rule) => (
                                    <span
                                        key={rule}
                                        className="flex h-7 items-center rounded-md border border-border bg-bg px-2.5 text-sm text-text-muted"
                                    >
                                        {rule}
                                    </span>
                                ))}
                            </div>

                            {canEdit && problems.length > 0 && (
                                <div role="alert" className="rounded-xl border border-red-200 bg-red-50 px-4 py-3">
                                    <p className="flex items-center gap-2 text-base font-semibold text-red-700">
                                        <TriangleAlert className="size-4" aria-hidden />
                                        {t('academics.fixBeforeSubmit', { count: problems.length })}
                                    </p>
                                    <ul className="mt-1.5 flex list-disc flex-col gap-1 pl-10 text-sm text-red-700">
                                        {problems.map((problem) => (
                                            <li key={problem}>{problem}</li>
                                        ))}
                                    </ul>
                                </div>
                            )}

                            {levels.map((level, index) => (
                                <Level
                                    key={level}
                                    level={level}
                                    year={index + 1}
                                    curriculum={curriculum}
                                    rules={rules}
                                    canEdit={canEdit}
                                    onAdd={(semester) => setEditing({ type: 'add', slot: { level, semester } })}
                                    onLimits={(semester) => setEditing({ type: 'limits', slot: { level, semester } })}
                                />
                            ))}
                        </div>
                    ) : (
                        <EmptyCurriculum
                            programme={programme}
                            canManage={canManage}
                            onStart={() => setEditing({ type: 'curriculum' })}
                        />
                    ))}

                {tab === 'approvals' &&
                    (curriculum && props.steps ? (
                        <div className="grid gap-5 lg:grid-cols-[minmax(0,1fr)_320px]">
                            <section className="rounded-xl border border-border bg-bg p-5">
                                <h2 className="mb-4 text-md font-semibold">{t('academics.decisions')}</h2>
                                {(props.history ?? []).length === 0 ? (
                                    <p className="text-base text-text-muted">{t('academics.noDecisions')}</p>
                                ) : (
                                    <ol className="flex flex-col gap-4">
                                        {props.history?.map((event, index) => (
                                            <li key={index} className="flex flex-col gap-1">
                                                <span className="text-base font-semibold">
                                                    {t(`academics.actions.${event.action}` as TranslationKey)} ·{' '}
                                                    {event.actor}
                                                </span>
                                                <span className="text-xs text-text-subtle">{when(event.at)}</span>
                                                {event.comment && (
                                                    <p className="rounded-md bg-sand-50 px-3 py-2 text-base">
                                                        {event.comment}
                                                    </p>
                                                )}
                                            </li>
                                        ))}
                                    </ol>
                                )}
                            </section>
                            <section className="rounded-xl border border-border bg-bg p-5">
                                <ApprovalTimeline title={t('academics.approval')} steps={props.steps} />
                            </section>
                        </div>
                    ) : (
                        <EmptyState title={t('academics.noDecisions')} />
                    ))}

                {tab === 'history' &&
                    ((props.changes ?? []).length === 0 ? (
                        <EmptyState title={t('academics.noHistory')} />
                    ) : (
                        <section className="overflow-hidden rounded-xl border border-border bg-bg">
                            <ol>
                                {props.changes?.map((change, index) => (
                                    <li
                                        key={index}
                                        className="flex items-center justify-between gap-4 border-t border-sand-100 px-5 py-3 first:border-t-0"
                                    >
                                        <span className="text-base">
                                            {t(changeLabel(change.action))}
                                            {change.actor && <span className="text-text-muted"> · {change.actor}</span>}
                                        </span>
                                        <time className="text-sm text-text-subtle">{when(change.at)}</time>
                                    </li>
                                ))}
                            </ol>
                        </section>
                    ))}
            </div>

            <Presence when={editing?.type === 'programme' && editing}>
                {() => (
                    <ProgrammeDrawer
                        programme={programme}
                        departments={props.departments}
                        cycles={props.cycles}
                        onClose={close}
                    />
                )}
            </Presence>
            <Presence when={editing?.type === 'option' && editing}>
                {(editing) => <OptionDrawer programme={programme} option={editing.option} onClose={close} />}
            </Presence>
            <Presence when={editing?.type === 'curriculum' && editing}>
                {() => (
                    <CurriculumDrawer
                        programme={programme}
                        existing={intakes.map((i) => ({
                            id: i.id,
                            programme_id: programme.id,
                            programme_option_id: i.programme_option_id,
                            intake_year: i.intake_year,
                            status: i.status as never,
                        }))}
                        onClose={close}
                    />
                )}
            </Presence>
            <Presence when={editing?.type === 'add' && editing}>
                {(editing) =>
                    curriculum && (
                        <AddCoursesDrawer
                            programme={programme.name}
                            curriculum={curriculum}
                            slot={editing.slot}
                            rules={rules}
                            courses={(props.courses ?? []).filter((c) => !entries.some((e) => e.course_id === c.id))}
                            onClose={close}
                        />
                    )
                }
            </Presence>
            <Presence when={editing?.type === 'limits' && editing}>
                {(editing) =>
                    curriculum && (
                        <LimitsDrawer
                            curriculumId={curriculum.id}
                            slot={editing.slot}
                            term={curriculum.terms?.find(
                                (x) => x.level === editing.slot.level && x.semester === editing.slot.semester,
                            )}
                            rules={rules}
                            onClose={close}
                        />
                    )
                }
            </Presence>
            <Presence when={editing?.type === 'submit' && editing}>
                {() =>
                    curriculum && (
                        <SubmitModal
                            curriculum={curriculum}
                            department={department}
                            courses={entries.length}
                            credits={totalCredits}
                            resubmit={curriculum.status === 'returned'}
                            onClose={close}
                        />
                    )
                }
            </Presence>
        </>
    );
}

function changeLabel(action: string): TranslationKey {
    const known: Record<string, TranslationKey> = {
        'curriculum.created': 'academics.changes.created',
        'curriculum.course_added': 'academics.changes.courseAdded',
        'curriculum.course_removed': 'academics.changes.courseRemoved',
        'curriculum.credits_set': 'academics.changes.limitsSet',
        'curriculum.published': 'academics.changes.published',
    };

    return known[action] ?? 'academics.changes.other';
}

function limitsFor(curriculum: Curriculum, slot: Slot, rules: Props['rules']) {
    const term = curriculum.terms?.find((x) => x.level === slot.level && x.semester === slot.semester);

    return {
        min: term?.min_credits ?? rules.min_credits,
        max: term?.max_credits ?? rules.max_credits,
        set: Boolean(term),
    };
}

function target(curriculum: Curriculum, levels: number[], rules: Props['rules']) {
    return levels.reduce(
        (sum, level) =>
            sum + [1, 2].reduce((acc, semester) => acc + limitsFor(curriculum, { level, semester }, rules).max, 0),
        0,
    );
}

function Level({
    level,
    year,
    curriculum,
    rules,
    canEdit,
    onAdd,
    onLimits,
}: {
    level: number;
    year: number;
    curriculum: Curriculum;
    rules: Props['rules'];
    canEdit: boolean;
    onAdd: (semester: number) => void;
    onLimits: (semester: number) => void;
}) {
    const { t } = useTranslation();
    const entries = (curriculum.courses ?? []).filter((e) => e.level === level);
    const [open, setOpen] = useState(true);
    const credits = entries.reduce((sum, e) => sum + (e.course?.credits ?? 0), 0);
    const max = [1, 2].reduce((sum, semester) => sum + limitsFor(curriculum, { level, semester }, rules).max, 0);

    return (
        <section aria-label={t('academics.level', { level })} className="flex flex-col gap-3">
            <button
                type="button"
                onClick={() => setOpen(!open)}
                aria-expanded={open}
                className="flex items-center gap-3 text-left"
            >
                <ChevronDown className={cn('size-4 text-text-muted transition', !open && '-rotate-90')} aria-hidden />
                <span className="text-md font-semibold">{t('academics.level', { level })}</span>
                <span className="text-sm text-text-muted">
                    {t('academics.yearCourses', { year, count: entries.length })}
                </span>
                <span className="h-px grow bg-border" aria-hidden />
                <span className="text-sm font-medium tabular-nums">
                    {credits} / {max} {t('academics.cr')}
                </span>
            </button>
            {open && (
                <div className="grid gap-4 xl:grid-cols-2">
                    {[1, 2].map((semester) => (
                        <SemesterCard
                            key={semester}
                            semester={semester}
                            entries={entries.filter((e) => e.semester === semester)}
                            limits={limitsFor(curriculum, { level, semester }, rules)}
                            canEdit={canEdit}
                            onAdd={() => onAdd(semester)}
                            onLimits={() => onLimits(semester)}
                        />
                    ))}
                </div>
            )}
        </section>
    );
}

function semesterState(entries: Entry[], limits: { min: number; max: number }) {
    const all = entries.reduce((sum, e) => sum + (e.course?.credits ?? 0), 0);
    const core = entries.filter((e) => e.kind === 'core').reduce((sum, e) => sum + (e.course?.credits ?? 0), 0);
    if (core > limits.max) return { all, core, tone: 'red' as const, gap: core - limits.max };
    if (all < limits.min) return { all, core, tone: 'amber' as const, gap: limits.min - all };

    return { all, core, tone: 'leaf' as const, gap: 0 };
}

function SemesterCard({
    semester,
    entries,
    limits,
    canEdit,
    onAdd,
    onLimits,
}: {
    semester: number;
    entries: Entry[];
    limits: { min: number; max: number; set: boolean };
    canEdit: boolean;
    onAdd: () => void;
    onLimits: () => void;
}) {
    const { t } = useTranslation();
    const state = semesterState(entries, limits);
    const fill = { leaf: 'bg-leaf-500', amber: 'bg-amber-500', red: 'bg-red-500' }[state.tone];
    const electives = state.all - state.core;

    return (
        <article
            className={cn(
                'flex flex-col overflow-hidden rounded-[16px] border bg-bg',
                state.tone === 'red' ? 'border-red-300' : 'border-border',
            )}
        >
            <header className="flex flex-col gap-3 border-b border-border px-4 pt-3.5 pb-3">
                <div className="flex items-center gap-2">
                    <h3 className="text-base font-semibold">{t('academics.semesterN', { number: semester })}</h3>
                    <span className="text-xs text-text-subtle">
                        {t('academics.coursesCount', { count: entries.length })}
                    </span>
                    <button
                        type="button"
                        disabled={!canEdit}
                        onClick={onLimits}
                        title={t('academics.creditLimits')}
                        className="ml-auto text-sm font-medium tabular-nums enabled:hover:text-primary"
                    >
                        {state.all} / {limits.max} {t('academics.cr')}
                    </button>
                    {entries.length > 0 && (
                        <DotPill tone={state.tone}>
                            {state.tone === 'leaf'
                                ? t('academics.onTarget')
                                : state.tone === 'amber'
                                  ? t('academics.under', { count: state.gap })
                                  : t('academics.over', { count: state.gap })}
                        </DotPill>
                    )}
                </div>
                <div className="h-1 overflow-hidden rounded-full bg-sand-100">
                    <div
                        className={cn('h-full rounded-full', fill)}
                        style={{ width: `${Math.min(100, (state.all / Math.max(limits.max, 1)) * 100)}%` }}
                    />
                </div>
            </header>
            <ul>
                {entries.map((entry) => (
                    <li key={entry.id} className="group flex h-11 items-center gap-2.5 border-b border-sand-100 px-4">
                        <CodePill className="w-[76px] justify-center text-text-muted">{entry.course?.code}</CodePill>
                        <span className="min-w-0 grow truncate text-base">{entry.course?.title}</span>
                        <span
                            className={cn(
                                'rounded-md px-1.5 py-0.5 text-[11px] font-semibold',
                                entry.kind === 'core'
                                    ? 'bg-cobalt-50 text-cobalt-700'
                                    : 'bg-cat-lilac-bg text-cat-lilac-text',
                            )}
                        >
                            {t(entry.kind === 'core' ? 'academics.core' : 'academics.elective')}
                        </span>
                        <span className="w-7 text-right text-base font-medium tabular-nums">
                            {entry.course?.credits}
                        </span>
                        {canEdit && (
                            <button
                                type="button"
                                aria-label={`${t('academics.remove')} ${entry.course?.code}`}
                                onClick={() =>
                                    router.delete(`/staff/academics/curriculum-courses/${entry.id}`, {
                                        preserveScroll: true,
                                    })
                                }
                                className="flex size-6 items-center justify-center rounded-md text-text-subtle opacity-0 group-hover:opacity-100 hover:bg-sand-100 focus:opacity-100"
                            >
                                <X className="size-3.5" />
                            </button>
                        )}
                    </li>
                ))}
                {entries.length === 0 && (
                    <li className="px-4 py-4 text-sm text-text-subtle">{t('academics.noEntries')}</li>
                )}
                {canEdit && state.tone === 'amber' && entries.length > 0 && (
                    <li className="px-2.5 py-1.5">
                        <button
                            type="button"
                            onClick={onAdd}
                            className="flex h-9 w-full items-center justify-center gap-1.5 rounded-md border border-dashed border-amber-500 bg-amber-50 text-sm font-semibold text-amber-700"
                        >
                            <Plus className="size-3.5" aria-hidden />
                            {t('academics.addToReach', { count: state.gap, target: limits.min })}
                        </button>
                    </li>
                )}
            </ul>
            <footer className="mt-auto flex h-11 items-center gap-3 px-4">
                {canEdit && (
                    <button
                        type="button"
                        onClick={onAdd}
                        className="flex items-center gap-1.5 text-sm font-semibold text-cobalt-700"
                    >
                        <Plus className="size-3.5" aria-hidden />
                        {t('academics.addCourses')}
                    </button>
                )}
                <span
                    className={cn(
                        'ml-auto text-sm',
                        state.tone === 'leaf' || entries.length === 0 ? 'text-text-muted' : 'text-amber-700',
                    )}
                >
                    {t('academics.coreElective', { core: state.core, elective: electives })}
                </span>
            </footer>
        </article>
    );
}

function Overview({
    programme,
    canManage,
    onEdit,
    onOption,
}: {
    programme: Props['programme'];
    canManage: boolean;
    onEdit: () => void;
    onOption: (option: Option | null) => void;
}) {
    const { t } = useTranslation();
    const facts: Array<[string, React.ReactNode]> = [
        [t('academics.code'), <CodePill key="code">{programme.code}</CodePill>],
        [t('academics.name'), programme.name],
        [t('academics.nameFr'), programme.name_fr ?? '—'],
        [t('academics.award'), t(`academics.cycles.${programme.cycle}` as TranslationKey)],
        [
            t('academics.duration'),
            t('academics.durationLine', { years: programme.duration_years, semesters: programme.duration_years * 2 }),
        ],
        [t('academics.firstLevel'), programme.first_level],
        [
            t('academics.department'),
            [programme.department?.name, programme.department?.faculty?.name].filter(Boolean).join(' · '),
        ],
        [t('academics.entryRequirements'), programme.entry_requirements ?? '—'],
    ];

    return (
        <div className="grid gap-5 lg:grid-cols-[minmax(0,1fr)_320px]">
            <section className="overflow-hidden rounded-xl border border-border bg-bg">
                <div className="flex items-center justify-between border-b border-border px-5 py-4">
                    <h2 className="text-md font-semibold">{t('academics.keyFacts')}</h2>
                    {canManage && (
                        <Button size="sm" icon={<Pencil className="size-3.5" />} onClick={onEdit}>
                            {t('academics.edit')}
                        </Button>
                    )}
                </div>
                <dl>
                    {facts.map(([label, value]) => (
                        <div
                            key={label}
                            className="grid grid-cols-[180px_1fr] items-center gap-4 border-t border-sand-100 px-5 py-3 first:border-t-0"
                        >
                            <dt className="text-sm text-text-muted">{label}</dt>
                            <dd className="text-base whitespace-pre-line">{value}</dd>
                        </div>
                    ))}
                </dl>
            </section>
            <section className="flex flex-col gap-3 self-start rounded-xl border border-border bg-bg px-5 py-4">
                <div className="flex items-center justify-between">
                    <h2 className="text-md font-semibold">{t('academics.options')}</h2>
                    {canManage && (
                        <button
                            type="button"
                            onClick={() => onOption(null)}
                            className="text-sm font-semibold text-cobalt-700"
                        >
                            {t('academics.addOption')}
                        </button>
                    )}
                </div>
                {(programme.options ?? []).length === 0 ? (
                    <p className="text-base text-text-muted">{t('academics.noOptions')}</p>
                ) : (
                    <ul className="flex flex-col gap-2">
                        {programme.options?.map((option) => (
                            <li key={option.id} className="flex items-center gap-2">
                                <CodePill>{option.code}</CodePill>
                                <span className="grow text-base">{option.name}</span>
                                {canManage && (
                                    <button
                                        type="button"
                                        aria-label={t('academics.editOption')}
                                        onClick={() => onOption(option)}
                                        className="flex size-7 items-center justify-center rounded-md text-text-subtle hover:bg-sand-100"
                                    >
                                        <Pencil className="size-3.5" />
                                    </button>
                                )}
                            </li>
                        ))}
                    </ul>
                )}
            </section>
        </div>
    );
}

function EmptyCurriculum({
    programme,
    canManage,
    onStart,
}: {
    programme: Props['programme'];
    canManage: boolean;
    onStart: () => void;
}) {
    const { t } = useTranslation();
    const shown = Math.min(programme.duration_years, 2);

    return (
        <section className="flex flex-col items-center gap-4 rounded-xl border border-dashed border-sand-300 bg-sand-25 px-6 py-12 text-center">
            <div className="grid w-[260px] gap-2" aria-hidden>
                {Array.from({ length: shown }, (_, i) => programme.first_level + i * 100).map((level) => (
                    <div key={level} className="flex items-center gap-2">
                        <span className="w-10 text-left font-mono text-[11px] text-text-subtle">L{level}</span>
                        <span className="h-8 grow rounded-md border border-border bg-bg" />
                        <span className="h-8 grow rounded-md border border-border bg-bg" />
                    </div>
                ))}
            </div>
            <div className="flex max-w-md flex-col gap-1">
                <h2 className="text-lg font-semibold">{t('academics.buildFirst')}</h2>
                <p className="text-base text-text-muted">
                    {t('academics.buildFirstLead', { levels: programme.duration_years })}
                </p>
            </div>
            {canManage && (
                <Button variant="primary" size="lg" icon={<BookOpenCheck className="size-4" />} onClick={onStart}>
                    {t('academics.startCurriculum')}
                </Button>
            )}
        </section>
    );
}

function AddCoursesDrawer({
    programme,
    curriculum,
    slot,
    rules,
    courses,
    onClose,
}: {
    programme: string;
    curriculum: Curriculum;
    slot: Slot;
    rules: Props['rules'];
    courses: CourseOption[];
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const [query, setQuery] = useState('');
    const form = useForm({
        course_ids: [] as number[],
        level: slot.level,
        semester: slot.semester,
        kind: 'core' as Kind,
    });
    const needle = query.trim().toLowerCase();
    const shown = courses.filter(
        (c) => !needle || c.code.toLowerCase().includes(needle) || c.title.toLowerCase().includes(needle),
    );
    const here = (curriculum.courses ?? []).filter((e) => e.level === slot.level && e.semester === slot.semester);
    const current = here.reduce((sum, e) => sum + (e.course?.credits ?? 0), 0);
    const adding = courses.filter((c) => form.data.course_ids.includes(c.id)).reduce((sum, c) => sum + c.credits, 0);
    const { max } = limitsFor(curriculum, slot, rules);
    const after = current + adding;
    const toggle = (id: number) =>
        form.setData(
            'course_ids',
            form.data.course_ids.includes(id)
                ? form.data.course_ids.filter((x) => x !== id)
                : [...form.data.course_ids, id],
        );

    return (
        <Drawer
            open
            onClose={onClose}
            width={520}
            title={t('academics.addCourses')}
            subtitle={`${programme} · ${t('academics.level', { level: slot.level })} · ${t('academics.semesterN', { number: slot.semester })}`}
            footer={
                <div className="flex w-full flex-col gap-3">
                    <div className="flex flex-col gap-1.5">
                        <div className="flex justify-between text-sm">
                            <span className="text-text-muted">
                                {t('academics.afterAdding', { number: slot.semester })}
                            </span>
                            <span className={cn('font-semibold tabular-nums', after > max && 'text-red-700')}>
                                {current} + {adding} = {after} / {max} {t('academics.cr')}
                            </span>
                        </div>
                        <div className="h-1 overflow-hidden rounded-full bg-sand-100">
                            <div
                                className={cn('h-full rounded-full', after > max ? 'bg-red-500' : 'bg-cobalt-600')}
                                style={{ width: `${Math.min(100, (after / Math.max(max, 1)) * 100)}%` }}
                            />
                        </div>
                    </div>
                    <div className="flex justify-end gap-2.5">
                        <Button onClick={onClose}>{t('common.cancel')}</Button>
                        <Button
                            variant="primary"
                            loading={form.processing}
                            disabled={form.data.course_ids.length === 0}
                            onClick={() =>
                                form.post(`/staff/academics/curricula/${curriculum.id}/courses`, {
                                    preserveScroll: true,
                                    onSuccess: onClose,
                                })
                            }
                        >
                            {form.data.course_ids.length === 0
                                ? t('academics.addCourses')
                                : form.data.course_ids.length === 1
                                  ? t('academics.addOneCourse')
                                  : t('academics.addNCourses', { count: form.data.course_ids.length })}
                        </Button>
                    </div>
                </div>
            }
        >
            <label className="flex h-10 items-center gap-2 rounded-md border border-sand-300 px-3 shadow-well focus-within:border-primary">
                <Search className="size-4 text-text-subtle" aria-hidden />
                <input
                    value={query}
                    onChange={(event) => setQuery(event.target.value)}
                    placeholder={t('academics.searchCourses')}
                    aria-label={t('academics.searchCourses')}
                    className="grow bg-transparent text-base outline-none"
                />
            </label>
            <div className="flex items-center justify-between">
                <span className="text-sm font-semibold">{t('academics.addAs')}</span>
                <SegmentedTabs
                    size="sm"
                    active={form.data.kind}
                    onChange={(key) => form.setData('kind', key as Kind)}
                    segments={[
                        { key: 'core', label: t('academics.core') },
                        { key: 'elective', label: t('academics.elective') },
                    ]}
                />
            </div>
            {(form.errors.course_ids || form.errors.level) && (
                <p className="text-sm text-danger">{form.errors.course_ids ?? form.errors.level}</p>
            )}
            <ul className="flex flex-col overflow-hidden rounded-lg border border-border">
                {shown.slice(0, 60).map((course) => (
                    <li key={course.id} className="border-t border-sand-100 first:border-t-0">
                        <label className="flex h-12 cursor-pointer items-center gap-3 px-3 hover:bg-sand-25">
                            <input
                                type="checkbox"
                                className="size-4 accent-primary"
                                checked={form.data.course_ids.includes(course.id)}
                                onChange={() => toggle(course.id)}
                            />
                            <CodePill className="w-[76px] justify-center">{course.code}</CodePill>
                            <span className="min-w-0 grow truncate text-base">{course.title}</span>
                            <span className="text-sm text-text-muted tabular-nums">
                                {course.credits} {t('academics.cr')}
                            </span>
                        </label>
                    </li>
                ))}
                {shown.length === 0 && (
                    <li className="px-3 py-4 text-sm text-text-muted">
                        {courses.length === 0 ? t('academics.nothingToAdd') : t('table.noMatches')}
                    </li>
                )}
            </ul>
        </Drawer>
    );
}

function LimitsDrawer({
    curriculumId,
    slot,
    term,
    rules,
    onClose,
}: {
    curriculumId: number;
    slot: Slot;
    term?: Term;
    rules: Props['rules'];
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const form = useForm({
        level: slot.level,
        semester: slot.semester,
        min_credits: term?.min_credits ?? rules.min_credits,
        max_credits: term?.max_credits ?? rules.max_credits,
    });

    return (
        <Drawer
            open
            onClose={onClose}
            title={t('academics.creditLimits')}
            subtitle={`${t('academics.level', { level: slot.level })} · ${t('academics.semesterN', { number: slot.semester })}`}
            footer={
                <>
                    <Button onClick={onClose}>{t('common.cancel')}</Button>
                    <Button
                        variant="primary"
                        loading={form.processing}
                        onClick={() =>
                            form.put(`/staff/academics/curricula/${curriculumId}/terms`, {
                                preserveScroll: true,
                                onSuccess: onClose,
                            })
                        }
                    >
                        {t('common.save')}
                    </Button>
                </>
            }
        >
            <p className="text-base text-text-muted">{t('academics.limitsHint')}</p>
            {(['min_credits', 'max_credits'] as const).map((key) => (
                <Field
                    key={key}
                    label={t(key === 'min_credits' ? 'academics.minCredits' : 'academics.maxCredits')}
                    error={form.errors[key]}
                >
                    {(field) => (
                        <TextInput
                            id={field.id}
                            invalid={field.invalid}
                            type="number"
                            min={0}
                            value={form.data[key]}
                            onChange={(event) => form.setData(key, Number(event.target.value))}
                        />
                    )}
                </Field>
            ))}
        </Drawer>
    );
}

function SubmitModal({
    curriculum,
    department,
    courses,
    credits,
    resubmit,
    onClose,
}: {
    curriculum: Curriculum;
    department?: Department;
    courses: number;
    credits: number;
    resubmit: boolean;
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const form = useForm({ comment: '' });
    const submit = () => {
        form.transform((data) => ({ comment: data.comment || null }));
        form.post(`/staff/academics/curricula/${curriculum.id}/submission`, {
            preserveScroll: true,
            onFinish: onClose,
        });
    };
    const route = [
        t('academics.routeYou'),
        t('academics.routeDean', { faculty: department?.faculty?.name ?? '' }),
        t('academics.routeSenate'),
    ];

    return (
        <Modal
            open
            onClose={onClose}
            width={520}
            title={t(resubmit ? 'academics.resubmitTitle' : 'academics.submitTitle', { year: curriculum.intake_year })}
            subtitle={t('academics.submitHint')}
            actionsNote={t('academics.locksInReview')}
            actions={
                <>
                    <Button onClick={onClose}>{t('common.cancel')}</Button>
                    <Button variant="primary" loading={form.processing} onClick={submit}>
                        {t('academics.submitToDean')}
                    </Button>
                </>
            }
        >
            <div className="flex flex-col gap-4 text-text">
                <div className="flex flex-wrap gap-2">
                    <span className="rounded-md bg-sand-100 px-2.5 py-1 text-sm">
                        {t('academics.coursesCount', { count: courses })}
                    </span>
                    <span className="rounded-md bg-sand-100 px-2.5 py-1 text-sm">
                        {t('academics.creditsCount', { count: credits })}
                    </span>
                </div>
                <Field label={t('academics.noteToDean')} aside={t('academics.optional')} error={form.errors.comment}>
                    {(field) => (
                        <TextArea
                            id={field.id}
                            invalid={field.invalid}
                            value={form.data.comment}
                            onChange={(event) => form.setData('comment', event.target.value)}
                        />
                    )}
                </Field>
                <div className="flex flex-col gap-2">
                    <span className="text-xs font-semibold tracking-caps text-text-muted uppercase">
                        {t('academics.approvalRoute')}
                    </span>
                    <ol className="flex flex-col gap-2">
                        {route.map((step, index) => (
                            <li key={step} className="flex items-center gap-3 text-base">
                                <span
                                    className={cn(
                                        'flex size-6 items-center justify-center rounded-full text-xs font-semibold',
                                        index === 0 ? 'bg-cobalt-600 text-white' : 'bg-sand-100 text-text-muted',
                                    )}
                                >
                                    {index + 1}
                                </span>
                                {step}
                            </li>
                        ))}
                    </ol>
                </div>
            </div>
        </Modal>
    );
}

Programme.layout = AcademicsLayout;
