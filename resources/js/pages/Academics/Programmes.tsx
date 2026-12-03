import { Head, Link, router } from '@inertiajs/react';
import { GraduationCap, Info, Pencil, Plus } from 'lucide-react';
import { useState } from 'react';

import { Button } from '@/components/Button';
import { CurriculumStatus, DotPill } from '@/components/Catalogue';
import { PageHeader } from '@/components/PageHeader';
import {
    type Cycle,
    type Department,
    type Programme,
    ProgrammeDrawer,
    type Summary,
} from '@/components/ProgrammeDrawers';
import { RecordsTable } from '@/components/RecordsTable';
import { Presence } from '@/components/Drawer';
import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';
import { AcademicsLayout } from '@/layouts/StaffLayout';

interface Props {
    programmes: Programme[];
    curricula: Summary[];
    departments: Department[];
    editable: number[];
    cycles: Cycle[];
}

type Stage = 'published' | 'approval' | 'draft' | 'none';

const stageOf = (status?: string): Stage =>
    !status
        ? 'none'
        : status === 'published'
          ? 'published'
          : status === 'submitted' || status === 'approved'
            ? 'approval'
            : 'draft';

const awards: Record<Cycle, string> = { licence: 'BSc', master: 'MSc', phd: 'PhD' };

export default function Programmes({ programmes, curricula, departments, editable, cycles }: Props) {
    const { t, locale } = useTranslation();
    const [editing, setEditing] = useState<Programme | 'new' | null>(null);
    const [stage, setStage] = useState<Stage | 'all'>('all');
    const [search, setSearch] = useState('');
    const [departmentId, setDepartmentId] = useState(0);
    const named = (p: Programme) => (locale === 'fr' && p.name_fr ? p.name_fr : p.name);

    const rows = programmes.map((programme) => {
        const own = curricula.filter((c) => c.programme_id === programme.id);
        const newest = own[0];
        const published = own.find((c) => c.status === 'published');
        return { programme, newest, published, stage: stageOf(newest?.status) };
    });
    const count = (s: Stage) => rows.filter((row) => row.stage === s).length;
    const needle = search.trim().toLowerCase();
    const shown = rows
        .filter((row) => stage === 'all' || row.stage === stage)
        .filter((row) => !departmentId || row.programme.department_id === departmentId)
        .filter(
            (row) =>
                !needle ||
                row.programme.name.toLowerCase().includes(needle) ||
                row.programme.code.toLowerCase().includes(needle),
        );
    const department = departments.find((d) => d.id === departmentId);
    const inApproval = count('approval');

    return (
        <>
            <Head title={t('academics.programmes')} />
            <div className="mx-auto flex max-w-page flex-col gap-5">
                <PageHeader
                    crumbs={[
                        { label: t('staff.academicsPanel.title'), href: '/staff/academics/structure' },
                        { label: t('academics.programmes') },
                    ]}
                    moduleIcon={<GraduationCap className="size-3.5" />}
                    title={t('academics.programmes')}
                    lead={t('academics.programmesLead')}
                    actions={
                        editable.length > 0 && (
                            <Button
                                size="lg"
                                variant="primary"
                                icon={<Plus className="size-4" />}
                                onClick={() => setEditing('new')}
                            >
                                {t('academics.newProgramme')}
                            </Button>
                        )
                    }
                />

                {inApproval > 0 && (
                    <div className="flex flex-wrap items-center gap-3 rounded-xl border border-cobalt-100 bg-cobalt-50 px-4 py-3">
                        <span className="flex size-7 items-center justify-center rounded-full bg-cobalt-600 text-white">
                            <Info className="size-3.5" aria-hidden />
                        </span>
                        <span className="text-base font-semibold text-cobalt-700">
                            {t('academics.inApprovalBanner', { count: inApproval })}
                        </span>
                        <span className="text-base text-text-muted">{t('academics.inApprovalLead')}</span>
                        <button
                            type="button"
                            onClick={() => setStage('approval')}
                            className="ml-auto text-base font-semibold text-cobalt-700"
                        >
                            {t('academics.review')}
                        </button>
                    </div>
                )}

                <RecordsTable
                    rows={shown}
                    rowKey={(row) => row.programme.id}
                    tabs={{
                        active: stage,
                        onChange: (key) => setStage(key as Stage | 'all'),
                        segments: [
                            { key: 'all', label: t('academics.all'), count: rows.length, tone: 'primary' },
                            {
                                key: 'published',
                                label: t('academics.curriculumStatuses.published'),
                                count: count('published'),
                            },
                            {
                                key: 'approval',
                                label: t('academics.curriculumStatuses.submitted'),
                                count: count('approval'),
                            },
                            { key: 'draft', label: t('academics.curriculumStatuses.draft'), count: count('draft') },
                        ],
                    }}
                    search={{ value: search, onChange: setSearch, placeholder: t('academics.searchProgrammes') }}
                    filters={
                        department
                            ? [{ key: 'department', label: t('academics.department'), value: department.name }]
                            : []
                    }
                    onRemoveFilter={() => setDepartmentId(0)}
                    onClearFilters={() => {
                        setDepartmentId(0);
                        setSearch('');
                        setStage('all');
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
                                    onChange={(event) => setDepartmentId(Number(event.target.value))}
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
                    summary={t('academics.programmeCount', { count: shown.length })}
                    footerNote={
                        count('none') > 0
                            ? count('none') === 1
                                ? t('academics.oneWithoutCurriculum')
                                : t('academics.withoutCurriculum', { count: count('none') })
                            : undefined
                    }
                    onRowClick={(row) => router.visit(`/staff/academics/programmes/${row.programme.id}`)}
                    columns={[
                        {
                            key: 'programme',
                            header: t('academics.programme'),
                            cell: ({ programme, stage: s }) => (
                                <div
                                    className={cn(
                                        'flex flex-col',
                                        s === 'none' && '-ml-4 pl-[13px] shadow-[inset_3px_0_0_var(--color-amber-500)]',
                                    )}
                                >
                                    <Link
                                        href={`/staff/academics/programmes/${programme.id}`}
                                        onClick={(event) => event.stopPropagation()}
                                        className="font-semibold hover:text-primary"
                                    >
                                        {named(programme)}
                                    </Link>
                                    <span className="font-mono text-xs text-text-subtle">{programme.code}</span>
                                </div>
                            ),
                        },
                        {
                            key: 'award',
                            header: t('academics.award'),
                            width: '90px',
                            cell: ({ programme }) => (
                                <span
                                    title={t(`academics.cycles.${programme.cycle}` as TranslationKey)}
                                    className="rounded-md border border-border px-1.5 py-0.5 text-sm font-semibold"
                                >
                                    {awards[programme.cycle]}
                                </span>
                            ),
                        },
                        {
                            key: 'department',
                            header: t('academics.department'),
                            width: '180px',
                            cell: ({ programme }) => programme.department?.name,
                        },
                        {
                            key: 'duration',
                            header: t('academics.duration'),
                            width: '130px',
                            cell: ({ programme }) =>
                                t('academics.durationShort', {
                                    years: programme.duration_years,
                                    semesters: programme.duration_years * 2,
                                }),
                        },
                        {
                            key: 'curriculum',
                            header: t('academics.curriculum'),
                            width: '170px',
                            cell: ({ programme, newest, published }) =>
                                !newest ? (
                                    <Link
                                        href={`/staff/academics/programmes/${programme.id}`}
                                        onClick={(event) => event.stopPropagation()}
                                        className="font-semibold text-cobalt-700"
                                    >
                                        {t('academics.buildCurriculum')}
                                    </Link>
                                ) : (
                                    <div className="flex flex-col">
                                        <span className="tabular-nums">
                                            {published && published.id !== newest.id
                                                ? `${published.intake_year} → ${newest.intake_year}`
                                                : t('academics.intake', { year: newest.intake_year })}
                                        </span>
                                        <span className="text-xs text-text-subtle">
                                            {published && published.id !== newest.id
                                                ? t('academics.nextIntakeOpen')
                                                : newest.status === 'published'
                                                  ? t('academics.inForce')
                                                  : t('academics.editing')}
                                        </span>
                                    </div>
                                ),
                        },
                        {
                            key: 'status',
                            header: t('academics.status'),
                            width: '140px',
                            cell: ({ newest }) =>
                                newest ? (
                                    <CurriculumStatus status={newest.status} />
                                ) : (
                                    <DotPill tone="sand">{t('academics.noCurriculum')}</DotPill>
                                ),
                        },
                        {
                            key: 'actions',
                            header: '',
                            width: '56px',
                            cell: ({ programme }) =>
                                editable.includes(programme.department_id) && (
                                    <button
                                        type="button"
                                        aria-label={t('academics.editProgramme')}
                                        onClick={(event) => {
                                            event.stopPropagation();
                                            setEditing(programme);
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
                    <ProgrammeDrawer
                        programme={editing === 'new' ? null : editing}
                        departments={departments.filter((d) => editable.includes(d.id))}
                        cycles={cycles}
                        onClose={() => setEditing(null)}
                    />
                )}
            </Presence>
        </>
    );
}

Programmes.layout = AcademicsLayout;
