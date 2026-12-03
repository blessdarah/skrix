import { Head, router } from '@inertiajs/react';
import { BookOpen, Check } from 'lucide-react';
import { useState } from 'react';

import { Button } from '@/components/Button';
import { CodePill } from '@/components/Catalogue';
import { FileUpload } from '@/components/FileUpload';
import { Breadcrumb } from '@/components/PageHeader';
import { cn } from '@/lib/cn';
import { useTranslation } from '@/lib/i18n';
import { AcademicsLayout } from '@/layouts/StaffLayout';

interface Problem {
    row: number;
    problem: string;
    column?: string;
    cells?: Record<string, string>;
}

interface Report {
    rows: number;
    ready: number;
    errors: Problem[];
}

function xsrfToken() {
    const cookie = document.cookie.split('; ').find((part) => part.startsWith('XSRF-TOKEN='));

    return cookie ? decodeURIComponent(cookie.split('=')[1]) : '';
}

async function check(file: File): Promise<Report | string> {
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
        return Array.isArray(message) ? message[0] : String(message);
    }

    return payload as Report;
}

const cellColumns: Array<{ key: 'code' | 'title' | 'credits' | 'department'; mono?: boolean }> = [
    { key: 'code', mono: true },
    { key: 'title' },
    { key: 'credits' },
    { key: 'department', mono: true },
];

export default function CourseImport() {
    const { t } = useTranslation();
    const [file, setFile] = useState<File | null>(null);
    const [report, setReport] = useState<Report | null>(null);
    const [error, setError] = useState<string>();
    const [busy, setBusy] = useState(false);
    const step = report ? 2 : 1;

    const choose = async (next: File | null) => {
        setFile(next);
        setReport(null);
        setError(undefined);
        if (!next) return;
        setBusy(true);
        const result = await check(next);
        setBusy(false);
        if (typeof result === 'string') setError(result);
        else setReport(result);
    };

    const commit = () => {
        if (!file) return;
        setBusy(true);
        router.post(
            '/staff/academics/course-imports',
            { file },
            { forceFormData: true, onFinish: () => setBusy(false) },
        );
    };

    const headers: Record<(typeof cellColumns)[number]['key'], string> = {
        code: t('academics.code'),
        title: t('academics.titleEn'),
        credits: t('academics.credits'),
        department: t('academics.dept'),
    };

    return (
        <>
            <Head title={t('academics.importCoursesTitle')} />
            <div className="mx-auto flex max-w-page flex-col gap-5">
                <header className="flex flex-col gap-3">
                    <Breadcrumb
                        icon={<BookOpen className="size-3.5" />}
                        crumbs={[
                            { label: t('staff.academicsPanel.title'), href: '/staff/academics/structure' },
                            { label: t('academics.courses'), href: '/staff/academics/courses' },
                            { label: t('academics.import') },
                        ]}
                    />
                    <div className="flex flex-wrap items-center justify-between gap-4">
                        <h1 className="font-display text-xl font-semibold tracking-tight">
                            {t('academics.importCoursesTitle')}
                        </h1>
                        <ol className="flex items-center gap-3 text-base">
                            {[t('academics.stepUpload'), t('academics.stepReview'), t('academics.stepImport')].map(
                                (label, index) => {
                                    const number = index + 1;
                                    const done = number < step;
                                    return (
                                        <li key={label} className="flex items-center gap-3">
                                            {index > 0 && <span className="h-px w-6 bg-border" aria-hidden />}
                                            <span
                                                className={cn(
                                                    'flex size-6 items-center justify-center rounded-full text-xs font-semibold',
                                                    done && 'bg-leaf-50 text-leaf-700',
                                                    number === step && 'bg-cobalt-600 text-white',
                                                    number > step && 'bg-sand-100 text-text-muted',
                                                )}
                                            >
                                                {done ? <Check className="size-3.5" /> : number}
                                            </span>
                                            <span
                                                aria-current={number === step ? 'step' : undefined}
                                                className={number === step ? 'font-semibold' : 'text-text-muted'}
                                            >
                                                {label}
                                            </span>
                                        </li>
                                    );
                                },
                            )}
                        </ol>
                    </div>
                </header>

                {!report ? (
                    <section className="flex flex-col gap-4 rounded-xl border border-border bg-bg p-6">
                        <p className="text-base text-text-muted">{t('academics.importHint')}</p>
                        <code className="rounded-md bg-sand-100 px-3 py-2 font-mono text-xs text-text">
                            code,title,title_fr,credits,lecture_hours,tutorial_hours,practical_hours,department
                        </code>
                        <FileUpload
                            label={t('academics.spreadsheet')}
                            value={file}
                            onChange={choose}
                            accept=".csv"
                            maxBytes={10 * 1024 * 1024}
                            error={error}
                        />
                        {busy && <p className="text-sm text-text-muted">{t('academics.checking')}</p>}
                    </section>
                ) : (
                    <>
                        <section className="flex flex-wrap items-center gap-3 rounded-xl border border-border bg-bg px-4 py-3">
                            <span className="flex size-9 items-center justify-center rounded-md bg-leaf-50 font-mono text-[10px] font-semibold text-leaf-700">
                                CSV
                            </span>
                            <div className="flex min-w-0 grow flex-col">
                                <span className="truncate text-base font-semibold">{file?.name}</span>
                                <span className="text-sm text-text-muted">
                                    {t('academics.rowsRead', { count: report.rows })}
                                </span>
                            </div>
                            <span className="flex h-6 items-center gap-1.5 rounded-full bg-leaf-50 px-2.5 text-sm font-medium text-leaf-700">
                                <span className="size-1.5 rounded-full bg-leaf-500" />
                                {t('academics.readyCount', { count: report.ready })}
                            </span>
                            {report.errors.length > 0 && (
                                <span className="flex h-6 items-center gap-1.5 rounded-full bg-red-50 px-2.5 text-sm font-medium text-red-700">
                                    <span className="size-1.5 rounded-full bg-red-500" />
                                    {t('academics.errorCount', { count: report.errors.length })}
                                </span>
                            )}
                            <Button onClick={() => choose(null)}>{t('academics.replaceFile')}</Button>
                        </section>

                        {report.errors.length > 0 && (
                            <section className="overflow-hidden rounded-xl border border-border bg-bg">
                                <div className="flex items-center gap-2 border-b border-border px-4 py-3">
                                    <span className="text-base font-semibold">{t('academics.needsAttention')}</span>
                                    <span className="flex h-5 min-w-5 items-center justify-center rounded-full bg-red-50 px-1.5 text-xs font-semibold text-red-700">
                                        {report.errors.length}
                                    </span>
                                </div>
                                <div className="overflow-x-auto">
                                    <table className="w-full text-base">
                                        <thead>
                                            <tr className="h-10 border-b border-border bg-sand-25 text-left text-xs font-semibold tracking-caps text-text-muted uppercase">
                                                <th className="w-16 px-4">{t('academics.row')}</th>
                                                {cellColumns.map((column) => (
                                                    <th key={column.key} className="px-3">
                                                        {headers[column.key]}
                                                    </th>
                                                ))}
                                                <th className="px-4">{t('academics.issue')}</th>
                                            </tr>
                                        </thead>
                                        <tbody>
                                            {report.errors.map((problem) => (
                                                <tr
                                                    key={problem.row}
                                                    className="h-14 border-t border-sand-100 shadow-[inset_3px_0_0_var(--color-red-500)] first:border-t-0"
                                                >
                                                    <td className="px-4 text-text-muted tabular-nums">{problem.row}</td>
                                                    {cellColumns.map((column) => {
                                                        const value = problem.cells?.[column.key] ?? '';
                                                        const bad = problem.column === column.key;
                                                        return (
                                                            <td key={column.key} className="px-3">
                                                                {column.key === 'code' && value && !bad ? (
                                                                    <CodePill>{value}</CodePill>
                                                                ) : (
                                                                    <span
                                                                        className={cn(
                                                                            column.mono && 'font-mono text-sm',
                                                                            bad &&
                                                                                'rounded-md border border-dashed border-red-500 bg-red-50 px-1.5 py-0.5 text-red-700',
                                                                        )}
                                                                    >
                                                                        {value || (bad ? '—' : '')}
                                                                    </span>
                                                                )}
                                                            </td>
                                                        );
                                                    })}
                                                    <td className="px-4 text-red-700">{problem.problem}</td>
                                                </tr>
                                            ))}
                                        </tbody>
                                    </table>
                                </div>
                                <p className="border-t border-border px-4 py-3 text-sm text-text-muted">
                                    {t('academics.fixAndReupload')}
                                </p>
                            </section>
                        )}

                        <section className="flex flex-wrap items-center gap-3 rounded-xl border border-border bg-bg px-4 py-3">
                            <p className="grow text-base text-text-muted">
                                {report.errors.length > 0
                                    ? t('academics.importChoice', {
                                          errors: report.errors.length,
                                          rows: report.rows,
                                          ready: report.ready,
                                      })
                                    : t('academics.importAllReady', { count: report.ready })}
                            </p>
                            {report.errors.length > 0 ? (
                                <>
                                    <Button size="lg" loading={busy} disabled={report.ready === 0} onClick={commit}>
                                        {t('academics.skipErrors', { count: report.ready })}
                                    </Button>
                                    <Button size="lg" variant="primary" disabled>
                                        {t('academics.importRows', { count: report.rows })}
                                    </Button>
                                </>
                            ) : (
                                <Button size="lg" variant="primary" loading={busy} onClick={commit}>
                                    {t('academics.importRows', { count: report.ready })}
                                </Button>
                            )}
                        </section>
                    </>
                )}
            </div>
        </>
    );
}

CourseImport.layout = AcademicsLayout;
