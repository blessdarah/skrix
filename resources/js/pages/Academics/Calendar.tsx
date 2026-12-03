import { Head, useForm } from '@inertiajs/react';
import { CalendarDays, Pencil, Plus } from 'lucide-react';
import { type ReactNode, useState } from 'react';

import { Button } from '@/components/Button';
import { Drawer, Presence } from '@/components/Drawer';
import { EmptyState } from '@/components/EmptyState';
import { Field, SelectInput, TextInput } from '@/components/Field';
import { PageHeader } from '@/components/PageHeader';
import { Panel } from '@/components/RecordPage';
import { ToneBadge } from '@/components/StatusBadge';
import { AcademicsLayout } from '@/layouts/StaffLayout';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

type ScopeType = 'university' | 'faculty' | 'department';

interface Semester {
    id: number;
    academic_year_id: number;
    number: number;
    name: string;
    starts_on: string;
    ends_on: string;
}

interface Window {
    id: number;
    academic_year_id: number;
    semester_id: number | null;
    kind: string;
    scope_type: ScopeType;
    scope_id: number | null;
    opens_at: string;
    closes_at: string;
}

interface Year {
    id: number;
    name: string;
    starts_on: string;
    ends_on: string;
    is_current: boolean;
    semesters?: Semester[];
    windows?: Window[];
}

interface Faculty {
    id: number;
    code: string;
    name: string;
    departments?: Array<{ id: number; code: string; name: string }>;
}

interface Props {
    years: Year[];
    faculties: Faculty[];
    windowKinds: string[];
    now: string;
    canEdit: boolean;
}

type Editing =
    | { type: 'year'; year: Year | null }
    | { type: 'semester'; year: Year; semester: Semester | null }
    | { type: 'window'; year: Year; window: Window | null };

export default function Calendar({ years, faculties, windowKinds, now, canEdit }: Props) {
    const { t, locale } = useTranslation();
    const [editing, setEditing] = useState<Editing | null>(null);
    const close = () => setEditing(null);
    const day = (value: string) =>
        new Date(`${value}T00:00:00`).toLocaleDateString(locale, { day: 'numeric', month: 'short', year: 'numeric' });
    const moment = (value: string) =>
        new Date(value).toLocaleString(locale, { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });
    const scopeName = (window: Window) => {
        if (window.scope_type === 'university') return t('academics.scopes.university');
        const units =
            window.scope_type === 'faculty' ? faculties : faculties.flatMap((faculty) => faculty.departments ?? []);
        return units.find((unit) => unit.id === window.scope_id)?.code ?? '—';
    };

    return (
        <>
            <Head title={t('academics.calendar')} />
            <div className="mx-auto flex max-w-page flex-col gap-6">
                <PageHeader
                    title={t('academics.calendar')}
                    lead={t('academics.calendarLead')}
                    actions={
                        canEdit && (
                            <Button
                                variant="primary"
                                icon={<Plus className="size-4" />}
                                onClick={() => setEditing({ type: 'year', year: null })}
                            >
                                {t('academics.addYear')}
                            </Button>
                        )
                    }
                />

                {years.length === 0 && (
                    <EmptyState icon={<CalendarDays className="size-6" />} title={t('academics.noYears')} />
                )}

                {years.map((year) => (
                    <Panel
                        key={year.id}
                        title={`${year.name} · ${day(year.starts_on)} – ${day(year.ends_on)}`}
                        actions={
                            <div className="flex items-center gap-2">
                                {year.is_current && <ToneBadge tone="info">{t('academics.current')}</ToneBadge>}
                                {canEdit && (
                                    <Button
                                        size="sm"
                                        variant="ghost"
                                        icon={<Pencil className="size-3.5" />}
                                        onClick={() => setEditing({ type: 'year', year })}
                                    >
                                        {t('academics.editYear')}
                                    </Button>
                                )}
                            </div>
                        }
                    >
                        <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_minmax(0,2fr)]">
                            <section className="flex flex-col gap-2">
                                <SectionHeading
                                    title={t('academics.semesters')}
                                    action={
                                        canEdit && (
                                            <Button
                                                size="sm"
                                                variant="ghost"
                                                icon={<Plus className="size-3.5" />}
                                                onClick={() => setEditing({ type: 'semester', year, semester: null })}
                                            >
                                                {t('academics.addSemester')}
                                            </Button>
                                        )
                                    }
                                />
                                <ul className="divide-y divide-border rounded-md border border-border">
                                    {(year.semesters ?? [])
                                        .toSorted((a, b) => a.number - b.number)
                                        .map((semester) => (
                                            <li key={semester.id} className="flex items-center gap-3 px-3 py-2.5">
                                                <div className="flex grow flex-col">
                                                    <span className="text-base font-semibold text-text">
                                                        {semester.name}
                                                    </span>
                                                    <span className="text-sm text-text-muted">
                                                        {day(semester.starts_on)} – {day(semester.ends_on)}
                                                    </span>
                                                </div>
                                                {canEdit && (
                                                    <EditIcon
                                                        label={t('academics.editSemester')}
                                                        onClick={() => setEditing({ type: 'semester', year, semester })}
                                                    />
                                                )}
                                            </li>
                                        ))}
                                </ul>
                            </section>

                            <section className="flex flex-col gap-2">
                                <SectionHeading
                                    title={t('academics.windows')}
                                    action={
                                        canEdit && (
                                            <Button
                                                size="sm"
                                                variant="ghost"
                                                icon={<Plus className="size-3.5" />}
                                                onClick={() => setEditing({ type: 'window', year, window: null })}
                                            >
                                                {t('academics.addWindow')}
                                            </Button>
                                        )
                                    }
                                />
                                {(year.windows ?? []).length === 0 ? (
                                    <p className="text-sm text-text-muted">{t('academics.noWindows')}</p>
                                ) : (
                                    <ul className="divide-y divide-border rounded-md border border-border">
                                        {(year.windows ?? [])
                                            .toSorted((a, b) => a.opens_at.localeCompare(b.opens_at))
                                            .map((window) => (
                                                <li key={window.id} className="flex items-center gap-3 px-3 py-2.5">
                                                    <div className="flex min-w-0 grow flex-col">
                                                        <span className="text-base font-semibold text-text">
                                                            {t(
                                                                `academics.windowKinds.${window.kind}` as TranslationKey,
                                                            )}
                                                            <span className="font-normal text-text-muted">
                                                                {' '}
                                                                · {scopeName(window)}
                                                            </span>
                                                        </span>
                                                        <span className="text-sm text-text-muted">
                                                            {moment(window.opens_at)} – {moment(window.closes_at)}
                                                        </span>
                                                    </div>
                                                    <WindowState window={window} now={now} />
                                                    {canEdit && (
                                                        <EditIcon
                                                            label={t('academics.editWindow')}
                                                            onClick={() => setEditing({ type: 'window', year, window })}
                                                        />
                                                    )}
                                                </li>
                                            ))}
                                    </ul>
                                )}
                            </section>
                        </div>
                    </Panel>
                ))}
            </div>

            <Presence when={editing?.type === 'year' && editing}>
                {(editing) => <YearDrawer year={editing.year} onClose={close} />}
            </Presence>
            <Presence when={editing?.type === 'semester' && editing}>
                {(editing) => <SemesterDrawer year={editing.year} semester={editing.semester} onClose={close} />}
            </Presence>
            <Presence when={editing?.type === 'window' && editing}>
                {(editing) => (
                    <WindowDrawer
                        year={editing.year}
                        window={editing.window}
                        faculties={faculties}
                        windowKinds={windowKinds}
                        onClose={close}
                    />
                )}
            </Presence>
        </>
    );
}

function WindowState({ window, now }: { window: Window; now: string }) {
    const { t } = useTranslation();
    const at = new Date(now).getTime();

    if (at < new Date(window.opens_at).getTime()) {
        return <ToneBadge tone="warning">{t('academics.upcoming')}</ToneBadge>;
    }
    if (at < new Date(window.closes_at).getTime()) {
        return <ToneBadge tone="success">{t('academics.open')}</ToneBadge>;
    }

    return <ToneBadge tone="neutral">{t('academics.closed')}</ToneBadge>;
}

function SectionHeading({ title, action }: { title: string; action?: ReactNode }) {
    return (
        <div className="flex h-8 items-center justify-between">
            <h3 className="text-xs font-semibold tracking-caps text-text-muted uppercase">{title}</h3>
            {action}
        </div>
    );
}

function EditIcon({ label, onClick }: { label: string; onClick: () => void }) {
    return (
        <button
            type="button"
            aria-label={label}
            onClick={onClick}
            className="flex size-7 shrink-0 items-center justify-center rounded-md text-text-subtle hover:bg-sand-100"
        >
            <Pencil className="size-3.5" />
        </button>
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
    children: ReactNode;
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

function YearDrawer({ year, onClose }: { year: Year | null; onClose: () => void }) {
    const { t } = useTranslation();
    const form = useForm({
        name: year?.name ?? '',
        starts_on: year?.starts_on ?? '',
        ends_on: year?.ends_on ?? '',
        is_current: year?.is_current ?? false,
    });
    const submit = () => {
        const options = { preserveScroll: true, onSuccess: onClose };
        if (year) form.put(`/staff/academics/years/${year.id}`, options);
        else form.post('/staff/academics/years', options);
    };

    return (
        <FormDrawer
            title={year ? t('academics.editYear') : t('academics.addYear')}
            processing={form.processing}
            onSubmit={submit}
            onClose={onClose}
        >
            <Field label={t('academics.name')} error={form.errors.name}>
                {(field) => (
                    <TextInput
                        id={field.id}
                        invalid={field.invalid}
                        placeholder="2026/27"
                        value={form.data.name}
                        onChange={(event) => form.setData('name', event.target.value)}
                    />
                )}
            </Field>
            <DateField form={form} name="starts_on" label={t('academics.startsOn')} />
            <DateField form={form} name="ends_on" label={t('academics.endsOn')} />
            <label className="flex items-center gap-2 text-base">
                <input
                    type="checkbox"
                    className="size-4 accent-primary"
                    checked={form.data.is_current}
                    onChange={(event) => form.setData('is_current', event.target.checked)}
                />
                {t('academics.makeCurrent')}
            </label>
        </FormDrawer>
    );
}

function DateField<K extends string>({
    form,
    name,
    label,
}: {
    form: {
        data: Record<K, unknown>;
        errors: Partial<Record<K, string>>;
        setData: (key: K, value: string) => void;
    };
    name: K;
    label: string;
}) {
    return (
        <Field label={label} error={form.errors[name]}>
            {(field) => (
                <TextInput
                    id={field.id}
                    invalid={field.invalid}
                    type="date"
                    value={String(form.data[name] ?? '')}
                    onChange={(event) => form.setData(name, event.target.value)}
                />
            )}
        </Field>
    );
}

function SemesterDrawer({ year, semester, onClose }: { year: Year; semester: Semester | null; onClose: () => void }) {
    const { t } = useTranslation();
    const form = useForm({
        number: semester?.number ?? (year.semesters?.length ?? 0) + 1,
        name: semester?.name ?? '',
        starts_on: semester?.starts_on ?? '',
        ends_on: semester?.ends_on ?? '',
    });
    const submit = () => {
        const options = { preserveScroll: true, onSuccess: onClose };
        if (semester) form.put(`/staff/academics/semesters/${semester.id}`, options);
        else form.post(`/staff/academics/years/${year.id}/semesters`, options);
    };

    return (
        <FormDrawer
            title={`${semester ? t('academics.editSemester') : t('academics.addSemester')} · ${year.name}`}
            processing={form.processing}
            onSubmit={submit}
            onClose={onClose}
        >
            <Field label={t('academics.number')} error={form.errors.number}>
                {(field) => (
                    <TextInput
                        id={field.id}
                        invalid={field.invalid}
                        type="number"
                        min={1}
                        className="max-w-28"
                        value={form.data.number}
                        onChange={(event) => form.setData('number', Number(event.target.value))}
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
            <DateField form={form} name="starts_on" label={t('academics.startsOn')} />
            <DateField form={form} name="ends_on" label={t('academics.endsOn')} />
        </FormDrawer>
    );
}

/** datetime-local works in the person's own time zone; the server stores instants. */
const toLocalInput = (iso: string) => {
    if (!iso) return '';
    const date = new Date(iso);
    return new Date(date.getTime() - date.getTimezoneOffset() * 60_000).toISOString().slice(0, 16);
};

function WindowDrawer({
    year,
    window,
    faculties,
    windowKinds,
    onClose,
}: {
    year: Year;
    window: Window | null;
    faculties: Faculty[];
    windowKinds: string[];
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const form = useForm({
        kind: window?.kind ?? windowKinds[0],
        semester_id: window?.semester_id ?? null,
        scope_type: window?.scope_type ?? ('university' as ScopeType),
        scope_id: window?.scope_id ?? null,
        opens_at: toLocalInput(window?.opens_at ?? ''),
        closes_at: toLocalInput(window?.closes_at ?? ''),
    });
    const units =
        form.data.scope_type === 'faculty'
            ? faculties
            : form.data.scope_type === 'department'
              ? faculties.flatMap((faculty) => faculty.departments ?? [])
              : [];
    const instant = (value: string) => (value ? new Date(value).toISOString() : '');
    const submit = () => {
        form.transform((data) => ({
            ...data,
            scope_id: data.scope_type === 'university' ? null : data.scope_id,
            opens_at: instant(data.opens_at),
            closes_at: instant(data.closes_at),
        }));
        const options = { preserveScroll: true, onSuccess: onClose };
        if (window) form.put(`/staff/academics/windows/${window.id}`, options);
        else form.post(`/staff/academics/years/${year.id}/windows`, options);
    };

    return (
        <FormDrawer
            title={`${window ? t('academics.editWindow') : t('academics.addWindow')} · ${year.name}`}
            processing={form.processing}
            onSubmit={submit}
            onClose={onClose}
        >
            <Field label={t('academics.window')} error={form.errors.kind}>
                {(field) => (
                    <SelectInput
                        id={field.id}
                        invalid={field.invalid}
                        value={form.data.kind}
                        onChange={(event) => form.setData('kind', event.target.value)}
                    >
                        {windowKinds.map((kind) => (
                            <option key={kind} value={kind}>
                                {t(`academics.windowKinds.${kind}` as TranslationKey)}
                            </option>
                        ))}
                    </SelectInput>
                )}
            </Field>
            <Field label={t('academics.semester')} error={form.errors.semester_id}>
                {(field) => (
                    <SelectInput
                        id={field.id}
                        invalid={field.invalid}
                        value={form.data.semester_id ?? ''}
                        onChange={(event) => form.setData('semester_id', Number(event.target.value) || null)}
                    >
                        <option value="">{t('academics.wholeYear')}</option>
                        {(year.semesters ?? []).map((semester) => (
                            <option key={semester.id} value={semester.id}>
                                {semester.name}
                            </option>
                        ))}
                    </SelectInput>
                )}
            </Field>
            <Field label={t('academics.scope')} error={form.errors.scope_type}>
                {(field) => (
                    <SelectInput
                        id={field.id}
                        invalid={field.invalid}
                        value={form.data.scope_type}
                        onChange={(event) =>
                            form.setData((data) => ({
                                ...data,
                                scope_type: event.target.value as ScopeType,
                                scope_id: null,
                            }))
                        }
                    >
                        {(['university', 'faculty', 'department'] as const).map((scope) => (
                            <option key={scope} value={scope}>
                                {t(`academics.scopes.${scope}`)}
                            </option>
                        ))}
                    </SelectInput>
                )}
            </Field>
            {form.data.scope_type !== 'university' && (
                <Field
                    label={form.data.scope_type === 'faculty' ? t('academics.faculty') : t('academics.department')}
                    error={form.errors.scope_id}
                >
                    {(field) => (
                        <SelectInput
                            id={field.id}
                            invalid={field.invalid}
                            value={form.data.scope_id ?? ''}
                            onChange={(event) => form.setData('scope_id', Number(event.target.value) || null)}
                        >
                            <option value="">—</option>
                            {units.map((unit) => (
                                <option key={unit.id} value={unit.id}>
                                    {unit.code} · {unit.name}
                                </option>
                            ))}
                        </SelectInput>
                    )}
                </Field>
            )}
            <Field label={t('academics.opensAt')} error={form.errors.opens_at}>
                {(field) => (
                    <TextInput
                        id={field.id}
                        invalid={field.invalid}
                        type="datetime-local"
                        value={form.data.opens_at}
                        onChange={(event) => form.setData('opens_at', event.target.value)}
                    />
                )}
            </Field>
            <Field label={t('academics.closesAt')} error={form.errors.closes_at}>
                {(field) => (
                    <TextInput
                        id={field.id}
                        invalid={field.invalid}
                        type="datetime-local"
                        value={form.data.closes_at}
                        onChange={(event) => form.setData('closes_at', event.target.value)}
                    />
                )}
            </Field>
        </FormDrawer>
    );
}

Calendar.layout = AcademicsLayout;
