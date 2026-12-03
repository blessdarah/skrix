import { Head, router, useForm, usePage } from '@inertiajs/react';
import { CircleCheck, Plus, Send, Stamp, TriangleAlert, X } from 'lucide-react';
import { useState } from 'react';

import { type ApprovalStep, ApprovalTimeline } from '@/components/ApprovalTimeline';
import { Button } from '@/components/Button';
import { Drawer } from '@/components/Drawer';
import { Field, SelectInput, TextArea, TextInput } from '@/components/Field';
import { PageHeader } from '@/components/PageHeader';
import { type Status, StatusBadge, ToneBadge } from '@/components/StatusBadge';
import { AcademicsLayout } from '@/layouts/StaffLayout';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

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
    status: Status;
    programme?: { id: number; code: string; name: string };
    option?: { code: string; name: string } | null;
    courses?: Entry[];
    terms?: Term[];
}

interface Props {
    curriculum: Curriculum;
    department: { code: string; name: string };
    levels: number[];
    problems: string[];
    steps: ApprovalStep[];
    history: Array<{ action: string; actor: string; comment: string | null; at: string }>;
    courses: Array<{ id: number; code: string; title: string; credits: number }>;
    canEdit: boolean;
    canSubmit: boolean;
    canPublish: boolean;
}

type Slot = { level: number; semester: number };

export default function CurriculumPage({
    curriculum,
    department,
    levels,
    problems,
    steps,
    history,
    courses,
    canEdit,
    canSubmit,
    canPublish,
}: Props) {
    const { t, locale } = useTranslation();
    const status = usePage().flash.status;
    const errors = usePage().props.errors as Record<string, string> | undefined;
    const [adding, setAdding] = useState<Slot | null>(null);
    const [limits, setLimits] = useState<Slot | null>(null);
    const [submitting, setSubmitting] = useState(false);
    const entries = curriculum.courses ?? [];
    const terms = curriculum.terms ?? [];
    const title = `${curriculum.programme?.code ?? ''} · ${t('academics.intake', { year: curriculum.intake_year })}`;
    const when = (at: string) =>
        new Date(at).toLocaleString(locale, { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });

    return (
        <>
            <Head title={title} />
            <div className="mx-auto flex max-w-page flex-col gap-6">
                <PageHeader
                    title={title}
                    crumbs={[
                        { label: t('academics.programmes'), href: '/staff/academics/programmes' },
                        { label: curriculum.programme?.name ?? '' },
                    ]}
                    lead={`${department.name}${curriculum.option ? ` · ${curriculum.option.name}` : ` · ${t('academics.allOptions')}`}`}
                    meta={<StatusBadge status={curriculum.status} />}
                    actions={
                        <>
                            {canSubmit && (
                                <Button
                                    variant="primary"
                                    icon={<Send className="size-4" />}
                                    onClick={() => setSubmitting(true)}
                                >
                                    {t('academics.submit')}
                                </Button>
                            )}
                            {canPublish && (
                                <Button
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
                        </>
                    }
                />

                {(status === 'submitted' || status === 'published') && (
                    <p
                        role="status"
                        className="flex items-center gap-2 rounded-md bg-leaf-50 px-4 py-3 text-base text-leaf-700"
                    >
                        <CircleCheck className="size-4" aria-hidden />
                        {t(status === 'submitted' ? 'academics.submitted' : 'academics.published')}
                    </p>
                )}
                {canPublish && <p className="text-sm text-text-muted">{t('academics.publishHint')}</p>}

                {(problems.length > 0 || errors?.curriculum) && (canEdit || canSubmit) && (
                    <div
                        role="alert"
                        className="flex flex-col gap-1 rounded-md bg-amber-50 px-4 py-3 text-base text-amber-800"
                    >
                        <span className="flex items-center gap-2 font-semibold">
                            <TriangleAlert className="size-4" aria-hidden />
                            {t('academics.problems')}
                        </span>
                        <ul className="list-disc pl-10 text-sm">
                            {(problems.length > 0 ? problems : [errors?.curriculum]).map((problem) => (
                                <li key={problem}>{problem}</li>
                            ))}
                        </ul>
                    </div>
                )}

                <div className="grid gap-6 xl:grid-cols-[1fr_300px]">
                    <div className="flex flex-col gap-5">
                        {levels.map((level) => (
                            <section
                                key={level}
                                className="@container rounded-lg border border-border bg-bg shadow-raised"
                                aria-label={t('academics.level', { level })}
                            >
                                <h2 className="border-b border-border px-5 py-3 text-md font-semibold text-text">
                                    {t('academics.level', { level })}
                                </h2>
                                <div className="grid @2xl:grid-cols-2">
                                    {[1, 2].map((semester) => {
                                        const here = entries.filter(
                                            (e) => e.level === level && e.semester === semester,
                                        );
                                        const term = terms.find((x) => x.level === level && x.semester === semester);
                                        const core = here
                                            .filter((e) => e.kind === 'core')
                                            .reduce((sum, e) => sum + (e.course?.credits ?? 0), 0);
                                        const all = here.reduce((sum, e) => sum + (e.course?.credits ?? 0), 0);
                                        const outside = term && (core > term.max_credits || all < term.min_credits);

                                        return (
                                            <div
                                                key={semester}
                                                className="flex flex-col gap-2 min-w-0 border-border p-5 @2xl:odd:border-r"
                                            >
                                                <div className="flex items-center justify-between gap-2">
                                                    <h3 className="text-base font-semibold text-text">
                                                        {t('academics.semesterN', { number: semester })}
                                                    </h3>
                                                    <span
                                                        className={
                                                            outside
                                                                ? 'text-sm font-semibold text-danger'
                                                                : 'text-sm text-text-muted'
                                                        }
                                                    >
                                                        {t('academics.coreCredits', { core, all })}
                                                    </span>
                                                </div>
                                                <button
                                                    type="button"
                                                    disabled={!canEdit}
                                                    onClick={() => setLimits({ level, semester })}
                                                    className="self-start text-xs text-text-muted enabled:hover:text-primary"
                                                >
                                                    {term
                                                        ? t('academics.limits', {
                                                              min: term.min_credits,
                                                              max: term.max_credits,
                                                          })
                                                        : canEdit
                                                          ? t('academics.setLimits')
                                                          : ''}
                                                </button>
                                                {here.length === 0 && (
                                                    <p className="text-sm text-text-subtle">
                                                        {t('academics.noEntries')}
                                                    </p>
                                                )}
                                                <ul className="flex flex-col divide-y divide-border">
                                                    {here.map((entry) => (
                                                        <li key={entry.id} className="flex items-center gap-2 py-2">
                                                            <span className="w-20 shrink-0 font-mono text-sm font-semibold">
                                                                {entry.course?.code}
                                                            </span>
                                                            <span className="min-w-0 grow text-base">
                                                                {entry.course?.title}
                                                            </span>
                                                            <ToneBadge
                                                                tone={entry.kind === 'core' ? 'info' : 'neutral'}
                                                            >
                                                                {t(`academics.${entry.kind}` as TranslationKey)}
                                                            </ToneBadge>
                                                            <span className="w-6 text-right text-sm tabular-nums">
                                                                {entry.course?.credits}
                                                            </span>
                                                            {canEdit && (
                                                                <button
                                                                    type="button"
                                                                    aria-label={`${t('academics.remove')} ${entry.course?.code}`}
                                                                    onClick={() =>
                                                                        router.delete(
                                                                            `/staff/academics/curriculum-courses/${entry.id}`,
                                                                            { preserveScroll: true },
                                                                        )
                                                                    }
                                                                    className="flex size-7 items-center justify-center rounded-md text-text-subtle hover:bg-sand-100"
                                                                >
                                                                    <X className="size-3.5" />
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
                                                        onClick={() => setAdding({ level, semester })}
                                                    >
                                                        {t('academics.addToCurriculum')}
                                                    </Button>
                                                )}
                                            </div>
                                        );
                                    })}
                                </div>
                            </section>
                        ))}
                    </div>

                    <aside className="flex flex-col gap-6">
                        <div className="rounded-lg border border-border bg-bg p-5 shadow-raised">
                            <ApprovalTimeline title={t('academics.approval')} steps={steps} />
                        </div>
                        {history.length > 0 && (
                            <div className="flex flex-col gap-3 rounded-lg border border-border bg-bg p-5 shadow-raised">
                                <h3 className="text-md font-semibold text-text">{t('academics.history')}</h3>
                                <ol className="flex flex-col gap-3">
                                    {history.map((event, index) => (
                                        <li key={index} className="flex flex-col gap-0.5 text-sm">
                                            <span className="font-semibold text-text">
                                                {t(`academics.actions.${event.action}` as TranslationKey)} ·{' '}
                                                {event.actor}
                                            </span>
                                            <span className="text-xs text-text-subtle">{when(event.at)}</span>
                                            {event.comment && (
                                                <p className="rounded-md bg-sand-50 px-3 py-2 text-text">
                                                    {event.comment}
                                                </p>
                                            )}
                                        </li>
                                    ))}
                                </ol>
                            </div>
                        )}
                    </aside>
                </div>
            </div>

            {adding && (
                <AddCourseDrawer
                    curriculumId={curriculum.id}
                    slot={adding}
                    courses={courses.filter((c) => !entries.some((e) => e.course_id === c.id))}
                    onClose={() => setAdding(null)}
                />
            )}
            {limits && (
                <LimitsDrawer
                    curriculumId={curriculum.id}
                    slot={limits}
                    term={terms.find((x) => x.level === limits.level && x.semester === limits.semester)}
                    onClose={() => setLimits(null)}
                />
            )}
            {submitting && <SubmitDrawer curriculumId={curriculum.id} onClose={() => setSubmitting(false)} />}
        </>
    );
}

function SlotDrawer({
    title,
    processing,
    onSubmit,
    onClose,
    action,
    children,
}: {
    title: string;
    processing: boolean;
    onSubmit: () => void;
    onClose: () => void;
    action?: string;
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
                        {action ?? t('common.save')}
                    </Button>
                </>
            }
        >
            {children}
        </Drawer>
    );
}

function AddCourseDrawer({
    curriculumId,
    slot,
    courses,
    onClose,
}: {
    curriculumId: number;
    slot: Slot;
    courses: Props['courses'];
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const form = useForm({
        course_id: courses[0]?.id ?? 0,
        level: slot.level,
        semester: slot.semester,
        kind: 'core' as Kind,
    });

    return (
        <SlotDrawer
            title={`${t('academics.addToCurriculum')} · ${t('academics.level', { level: slot.level })}, ${t('academics.semesterN', { number: slot.semester })}`}
            processing={form.processing}
            onSubmit={() =>
                form.post(`/staff/academics/curricula/${curriculumId}/courses`, {
                    preserveScroll: true,
                    onSuccess: onClose,
                })
            }
            onClose={onClose}
        >
            <Field label={t('academics.courses')} error={form.errors.course_id ?? form.errors.level}>
                {(field) => (
                    <SelectInput
                        id={field.id}
                        invalid={field.invalid}
                        value={form.data.course_id}
                        onChange={(event) => form.setData('course_id', Number(event.target.value))}
                    >
                        {courses.map((course) => (
                            <option key={course.id} value={course.id}>
                                {course.code} · {course.title} ({course.credits})
                            </option>
                        ))}
                    </SelectInput>
                )}
            </Field>
            <Field label={t('academics.kindLabel')} error={form.errors.kind}>
                {(field) => (
                    <SelectInput
                        id={field.id}
                        invalid={field.invalid}
                        value={form.data.kind}
                        onChange={(event) => form.setData('kind', event.target.value as Kind)}
                    >
                        <option value="core">{t('academics.core')}</option>
                        <option value="elective">{t('academics.elective')}</option>
                    </SelectInput>
                )}
            </Field>
        </SlotDrawer>
    );
}

function LimitsDrawer({
    curriculumId,
    slot,
    term,
    onClose,
}: {
    curriculumId: number;
    slot: Slot;
    term?: Term;
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const form = useForm({
        level: slot.level,
        semester: slot.semester,
        min_credits: term?.min_credits ?? 18,
        max_credits: term?.max_credits ?? 30,
    });

    return (
        <SlotDrawer
            title={`${t('academics.creditLimits')} · ${t('academics.level', { level: slot.level })}, ${t('academics.semesterN', { number: slot.semester })}`}
            processing={form.processing}
            onSubmit={() =>
                form.put(`/staff/academics/curricula/${curriculumId}/terms`, {
                    preserveScroll: true,
                    onSuccess: onClose,
                })
            }
            onClose={onClose}
        >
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
        </SlotDrawer>
    );
}

function SubmitDrawer({ curriculumId, onClose }: { curriculumId: number; onClose: () => void }) {
    const { t } = useTranslation();
    const form = useForm({ comment: '' });
    const submit = () => {
        form.transform((data) => ({ comment: data.comment || null }));
        form.post(`/staff/academics/curricula/${curriculumId}/submission`, { preserveScroll: true, onFinish: onClose });
    };

    return (
        <SlotDrawer
            title={t('academics.submit')}
            processing={form.processing}
            onSubmit={submit}
            onClose={onClose}
            action={t('academics.submit')}
        >
            <p className="text-base text-text-muted">{t('academics.submitHint')}</p>
            <Field label={t('academics.comment')} error={form.errors.comment}>
                {(field) => (
                    <TextArea
                        id={field.id}
                        invalid={field.invalid}
                        value={form.data.comment}
                        onChange={(event) => form.setData('comment', event.target.value)}
                    />
                )}
            </Field>
        </SlotDrawer>
    );
}

CurriculumPage.layout = AcademicsLayout;
