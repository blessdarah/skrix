import { Head, router, useForm, usePage } from '@inertiajs/react';
import { Check, CircleAlert, CircleCheck, Clock, Info, Lock, Plus, ReceiptText, Send, Trash2, X } from 'lucide-react';
import { type ReactNode, useMemo, useState } from 'react';

import { ApprovalTimeline, type ApprovalStep } from '@/components/ApprovalTimeline';
import { Button } from '@/components/Button';
import { CodePill } from '@/components/Catalogue';
import { Modal, Presence } from '@/components/Drawer';
import { EmptyState } from '@/components/EmptyState';
import { Field, TextArea, TextInput } from '@/components/Field';
import {
    type AcademicYear,
    type Category,
    categories,
    FeeStatusBadge,
    type FeeStatus,
    type Totals,
    useAmount,
    useDay,
} from '@/components/Fees';
import { PageHeader } from '@/components/PageHeader';
import { MultiSelect, Select } from '@/components/Select';
import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';
import { MoneyLayout } from '@/layouts/StaffLayout';

interface Item {
    name: string;
    note: string | null;
    amount_national: number;
    amount_cemac: number;
    amount_international: number;
    optional: boolean;
    only_programme_ids: number[];
}

interface Instalment {
    name: string;
    share: number;
    due_on: string;
}

interface Coverage {
    programme_id: number;
    level: number;
}

interface Structure {
    id: number;
    code: string;
    name: string;
    status: FeeStatus;
    faculty_id: number | null;
    penalty_amount: number;
    penalty_kind: 'flat' | 'percent';
    penalty_after_days: number;
    penalty_per: 'instalment' | 'invoice';
    hold_grace_days: number;
    hold_min_balance: number;
    hold_blocks: string[];
    invoices_on: string | null;
    approval_request_id: number | null;
    updated_at: string;
    academic_year: AcademicYear & { semesters?: Array<{ name: string; starts_on: string; ends_on: string }> };
    faculty?: { id: number; name: string };
    copied_from?: { code: string; academic_year?: AcademicYear };
    items: Item[];
    instalments: Instalment[];
    coverages: Coverage[];
}

interface ProgrammeOption {
    id: number;
    code: string;
    name: string;
    levels: number[];
    faculty_id: number;
    department: string;
}

interface Problem {
    tab: 'items' | 'instalments' | 'coverage';
    message: string;
}

interface Props {
    structure: Structure;
    problems: Problem[] | null;
    required: Totals;
    restricted: Totals;
    canEdit: boolean;
    programmes: ProgrammeOption[];
    elsewhere: Array<{ programme_id: number; level: number; code: string }> | null;
    holdBlocks: string[];
    steps: ApprovalStep[];
    history: Array<{ action: string; actor: string | null; at: string }>;
}

type Tab = 'items' | 'instalments' | 'holds' | 'coverage' | 'history';

const list = '/staff/money/fee-structures';
const categoryLabel: Record<Category, TranslationKey> = {
    national: 'money.national',
    cemac: 'money.cemac',
    international: 'money.international',
};
const amountKey = (category: Category) => `amount_${category}` as const;

function draftOf(structure: Structure) {
    return {
        name: structure.name,
        faculty_id: structure.faculty_id,
        items: structure.items.map((item) => ({
            name: item.name,
            note: item.note,
            amount_national: item.amount_national,
            amount_cemac: item.amount_cemac,
            amount_international: item.amount_international,
            optional: item.optional,
            only_programme_ids: item.only_programme_ids ?? [],
        })),
        instalments: structure.instalments.map((i) => ({
            name: i.name,
            share: i.share,
            due_on: i.due_on.slice(0, 10),
        })),
        coverages: structure.coverages.map((c) => ({ programme_id: c.programme_id, level: c.level })),
        penalty_amount: structure.penalty_amount,
        penalty_kind: structure.penalty_kind,
        penalty_after_days: structure.penalty_after_days,
        penalty_per: structure.penalty_per,
        hold_grace_days: structure.hold_grace_days,
        hold_min_balance: structure.hold_min_balance,
        hold_blocks: structure.hold_blocks ?? [],
    };
}

type Draft = ReturnType<typeof draftOf>;

function totals(items: Item[], restricted: boolean): Totals {
    const sum: Totals = { national: 0, cemac: 0, international: 0 };
    for (const item of items) {
        if (item.optional || (!restricted && item.only_programme_ids.length > 0)) continue;
        for (const category of categories) sum[category] += Number(item[amountKey(category)]) || 0;
    }

    return sum;
}

export default function FeeStructure(props: Props) {
    const { structure, canEdit, steps, history } = props;
    const { t } = useTranslation();
    const flash = usePage().flash;
    const day = useDay();
    const [tab, setTab] = useState<Tab>('items');
    const [submitting, setSubmitting] = useState(false);
    const [discarding, setDiscarding] = useState(false);
    const form = useForm<Draft>(draftOf(structure));
    const problems = props.problems ?? [];
    const path = `${list}/${structure.id}`;
    const year = structure.academic_year;

    const save = (then?: () => void) =>
        form.put(path, {
            preserveScroll: true,
            onSuccess: () => {
                form.setDefaults();
                then?.();
            },
        });
    const errors = Object.entries(form.errors as Record<string, string>);
    const problemsOn = (key: Problem['tab']) => problems.filter((p) => p.tab === key).length;
    const programmeCount = new Set(form.data.coverages.map((c) => c.programme_id)).size;

    const tabs: Array<{ key: Tab; label: string; count?: number; alert?: number }> = [
        { key: 'items', label: t('money.feeItems'), count: form.data.items.length, alert: problemsOn('items') },
        { key: 'instalments', label: t('money.instalmentsAndPenalties'), alert: problemsOn('instalments') },
        { key: 'holds', label: t('money.feeHolds') },
        { key: 'coverage', label: t('money.appliesTo'), count: programmeCount, alert: problemsOn('coverage') },
        { key: 'history', label: t('money.history') },
    ];

    return (
        <>
            <Head title={structure.name} />
            <div className="mx-auto flex w-full max-w-page flex-col gap-5">
                <PageHeader
                    crumbs={[
                        { label: t('staff.moneyPanel.title'), href: list },
                        { label: t('money.feeStructures'), href: `${list}?year=${year.id}` },
                        { label: structure.name },
                    ]}
                    moduleIcon={<ReceiptText className="size-3.5" />}
                    title={structure.name}
                    lead={
                        <span className="mt-1 flex flex-wrap items-center gap-2 text-sm">
                            <CodePill>
                                {structure.code} · {year.name}
                            </CodePill>
                            {canEdit && problems.length > 0 ? (
                                <span className="inline-flex items-center gap-1.5 rounded-full bg-red-50 px-2.5 py-0.5 text-xs font-semibold text-red-700">
                                    <span className="size-1.5 rounded-full bg-red-600" aria-hidden />
                                    {t('money.draftProblems', { count: problems.length })}
                                </span>
                            ) : (
                                <FeeStatusBadge structure={structure} />
                            )}
                            {form.isDirty && <span className="text-amber-700">{t('money.unsaved')}</span>}
                            {structure.copied_from?.academic_year && (
                                <span className="text-text-subtle">
                                    {t('money.copiedFrom', { year: structure.copied_from.academic_year.name })}
                                </span>
                            )}
                            {!canEdit && <span className="text-text-subtle">{t('money.viewOnly')}</span>}
                        </span>
                    }
                    actions={
                        canEdit && (
                            <>
                                {!structure.approval_request_id && (
                                    <Button variant="ghost" size="lg" onClick={() => setDiscarding(true)}>
                                        {t('money.discardDraft')}
                                    </Button>
                                )}
                                <Button size="lg" loading={form.processing} onClick={() => save()}>
                                    {t('money.saveDraft')}
                                </Button>
                                <Button
                                    size="lg"
                                    variant="primary"
                                    disabled={!form.isDirty && problems.length > 0}
                                    onClick={() =>
                                        form.isDirty ? save(() => setSubmitting(true)) : setSubmitting(true)
                                    }
                                >
                                    {t('money.reviewAndSubmit')}
                                </Button>
                            </>
                        )
                    }
                />

                {flash.status === 'feeStructureSaved' && !form.isDirty && <Notice>{t('money.saved')}</Notice>}
                {flash.status === 'submitted' && <Notice>{t('money.submitted')}</Notice>}

                {errors.length > 0 && (
                    <Banner tone="danger" title={t('money.fixInput')}>
                        <ul>
                            {errors.map(([key, message]) => (
                                <li key={key}>{message}</li>
                            ))}
                        </ul>
                    </Banner>
                )}

                {canEdit && problems.length > 0 && !form.isDirty && (
                    <Banner tone="danger" title={t('money.fixProblems', { count: problems.length })}>
                        <ul>
                            {problems.map((p) => (
                                <li key={p.message}>
                                    <button
                                        type="button"
                                        onClick={() => setTab(p.tab)}
                                        className="text-left hover:underline"
                                    >
                                        <span className="font-semibold">{t(`money.problemTabs.${p.tab}`)}</span> ·{' '}
                                        {p.message}
                                    </button>
                                </li>
                            ))}
                        </ul>
                    </Banner>
                )}

                {structure.status === 'submitted' && (
                    <Banner tone="warning" title={t('money.waitingForVC')}>
                        {structure.invoices_on
                            ? t('money.waitingLead', { date: day(structure.invoices_on) })
                            : t('money.waitingLeadNoDate')}
                    </Banner>
                )}
                {structure.status === 'returned' && (
                    <Banner tone="warning" title={t('money.returnedTitle')}>
                        {t('money.returnedLead')}
                    </Banner>
                )}

                <div role="tablist" className="flex gap-6 overflow-x-auto border-b border-border">
                    {tabs.map((item) => (
                        <button
                            key={item.key}
                            type="button"
                            role="tab"
                            aria-selected={item.key === tab}
                            onClick={() => setTab(item.key)}
                            className={cn(
                                '-mb-px flex shrink-0 items-center gap-2 border-b-2 pb-2.5 text-md whitespace-nowrap',
                                item.key === tab
                                    ? 'border-cobalt-600 font-semibold text-text'
                                    : 'border-transparent text-text-muted hover:text-text',
                            )}
                        >
                            {item.label}
                            {canEdit && item.alert ? (
                                <span className="flex h-5 min-w-5 items-center justify-center rounded-full bg-red-50 px-1.5 text-xs font-semibold text-red-700 shadow-[inset_0_0_0_1px_#D63A332E]">
                                    {item.alert}
                                </span>
                            ) : item.count !== undefined ? (
                                <span className="flex h-5 min-w-5 items-center justify-center rounded-full bg-sand-100 px-1.5 text-xs font-semibold text-text-muted">
                                    {item.count}
                                </span>
                            ) : null}
                        </button>
                    ))}
                </div>

                {tab === 'items' && <ItemsTab {...props} form={form} />}
                {tab === 'instalments' && <InstalmentsTab {...props} form={form} />}
                {tab === 'holds' && <HoldsTab {...props} form={form} />}
                {tab === 'coverage' && <CoverageTab {...props} form={form} />}
                {tab === 'history' && (
                    <div className="grid gap-5 lg:grid-cols-[minmax(0,1fr)_320px]">
                        <HistoryList history={history} />
                        <Card>
                            <ApprovalTimeline title={t('money.approval')} steps={localise(steps, t)} />
                        </Card>
                    </div>
                )}
            </div>

            <Presence when={submitting}>
                {() => <SubmitModal structure={structure} form={form} onClose={() => setSubmitting(false)} />}
            </Presence>
            <Presence when={discarding}>
                {() => (
                    <Modal
                        open
                        onClose={() => setDiscarding(false)}
                        title={t('money.discardTitle')}
                        actions={
                            <>
                                <Button onClick={() => setDiscarding(false)}>{t('common.cancel')}</Button>
                                <Button variant="danger" onClick={() => router.delete(path)}>
                                    {t('money.discardDraft')}
                                </Button>
                            </>
                        }
                    >
                        {t('money.discardLead', { name: structure.name })}
                    </Modal>
                )}
            </Presence>
        </>
    );
}

type FormProps = Props & { form: ReturnType<typeof useForm<Draft>> };

const stepTitles: TranslationKey[] = ['money.steps.proposed', 'money.steps.vcApproves', 'money.steps.invoices'];

function localise(steps: ApprovalStep[], t: ReturnType<typeof useTranslation>['t']) {
    return steps.map((step, index) => ({ ...step, title: stepTitles[index] ? t(stepTitles[index]) : step.title }));
}

function ItemsTab({ form, canEdit, programmes, steps, structure }: FormProps) {
    const { t } = useTranslation();
    const manages = usePage().props.money?.canEdit ?? false;
    const amount = useAmount();
    const items = form.data.items;
    const required = totals(items, false);
    const restricted = totals(items, true);
    const hasRestricted = categories.some((c) => restricted[c] !== required[c]);
    const hasOptional = items.some((i) => i.optional);
    const covered = programmes.filter((p) => form.data.coverages.some((c) => c.programme_id === p.id));
    const levels = [...new Set(form.data.coverages.map((c) => c.level))].sort((a, b) => a - b);

    const update = (index: number, change: Partial<Item>) =>
        form.setData(
            'items',
            items.map((item, i) => (i === index ? { ...item, ...change } : item)),
        );
    const add = () =>
        form.setData('items', [
            ...items,
            {
                name: '',
                note: null,
                amount_national: 0,
                amount_cemac: 0,
                amount_international: 0,
                optional: false,
                only_programme_ids: [],
            },
        ]);

    return (
        <div className="grid gap-5 lg:grid-cols-[minmax(0,1fr)_300px]">
            <Card
                padded={false}
                title={t('money.feeItems')}
                lead={canEdit ? t('money.itemsLead') : t('money.itemsLeadReadOnly')}
                action={
                    canEdit ? (
                        items.length < 40 && <AddButton onClick={add}>{t('money.addFeeItem')}</AddButton>
                    ) : (
                        <span className="inline-flex items-center gap-1.5 rounded-md bg-sand-100 px-2 py-1 text-xs font-semibold text-text-muted">
                            <Lock className="size-3" aria-hidden />
                            {t('money.readOnly')}
                        </span>
                    )
                }
            >
                {items.length === 0 ? (
                    <EmptyState title={t('money.noItems')}>{canEdit && t('money.noItemsLead')}</EmptyState>
                ) : (
                    <div className="overflow-x-auto">
                        <table className="w-full min-w-[640px] text-base">
                            <thead>
                                <tr className="border-y border-border text-left text-xs font-semibold tracking-caps text-text-muted uppercase">
                                    <th className="px-4 py-2.5">{t('money.feeItem')}</th>
                                    {categories.map((c) => (
                                        <th key={c} className="w-[128px] px-2 py-2.5 text-right">
                                            {t(categoryLabel[c])}
                                        </th>
                                    ))}
                                    {canEdit && (
                                        <>
                                            <th className="w-[72px] px-2 py-2.5 text-center">{t('money.optional')}</th>
                                            <th className="w-[44px]" />
                                        </>
                                    )}
                                </tr>
                            </thead>
                            <tbody>
                                {items.map((item, index) => (
                                    <tr key={index} className="border-b border-sand-100 align-middle">
                                        <td className="px-4 py-2">
                                            {canEdit ? (
                                                <div className="flex flex-col gap-0.5">
                                                    <input
                                                        aria-label={t('money.itemName')}
                                                        value={item.name}
                                                        placeholder={t('money.itemName')}
                                                        onChange={(e) => update(index, { name: e.target.value })}
                                                        className="w-full bg-transparent font-semibold outline-none placeholder:font-normal placeholder:text-text-subtle"
                                                    />
                                                    <input
                                                        aria-label={t('money.itemNote')}
                                                        value={item.note ?? ''}
                                                        placeholder={t('money.itemNote')}
                                                        onChange={(e) =>
                                                            update(index, { note: e.target.value || null })
                                                        }
                                                        className="w-full bg-transparent text-sm text-text-muted outline-none placeholder:text-text-subtle"
                                                    />
                                                    <OnlyFor
                                                        programmes={covered}
                                                        value={item.only_programme_ids}
                                                        onChange={(ids) => update(index, { only_programme_ids: ids })}
                                                    />
                                                </div>
                                            ) : (
                                                <span className="flex flex-wrap items-center gap-2">
                                                    <span className="font-semibold">{item.name}</span>
                                                    {item.only_programme_ids.length > 0 && (
                                                        <Tag>
                                                            {programmes
                                                                .filter((p) => item.only_programme_ids.includes(p.id))
                                                                .map((p) => p.code)
                                                                .join(', ')}
                                                        </Tag>
                                                    )}
                                                    {item.optional && <Tag>{t('money.optional')}</Tag>}
                                                </span>
                                            )}
                                        </td>
                                        {categories.map((c) => (
                                            <td key={c} className="px-1.5 py-2 text-right">
                                                {canEdit ? (
                                                    <AmountInput
                                                        label={`${item.name} · ${t(categoryLabel[c])}`}
                                                        value={item[amountKey(c)]}
                                                        onChange={(value) => update(index, { [amountKey(c)]: value })}
                                                    />
                                                ) : (
                                                    <span className="tabular-nums">{amount(item[amountKey(c)])}</span>
                                                )}
                                            </td>
                                        ))}
                                        {canEdit && (
                                            <>
                                                <td className="px-2 py-2 text-center">
                                                    <input
                                                        type="checkbox"
                                                        aria-label={t('money.optional')}
                                                        checked={item.optional}
                                                        onChange={(e) => update(index, { optional: e.target.checked })}
                                                        className="size-[18px] accent-primary"
                                                    />
                                                </td>
                                                <td className="pr-3">
                                                    <RemoveButton
                                                        label={t('common.remove', { label: item.name })}
                                                        onClick={() =>
                                                            form.setData(
                                                                'items',
                                                                items.filter((_, i) => i !== index),
                                                            )
                                                        }
                                                    />
                                                </td>
                                            </>
                                        )}
                                    </tr>
                                ))}
                                <tr className="border-b border-sand-100 font-semibold">
                                    <td className="px-4 py-3">{t('money.requiredPerYear')}</td>
                                    {categories.map((c) => (
                                        <td key={c} className="px-3.5 py-3 text-right tabular-nums">
                                            {amount(required[c])}
                                        </td>
                                    ))}
                                    {canEdit && (
                                        <td colSpan={2} className="px-2 text-sm font-normal text-text-subtle">
                                            XAF
                                        </td>
                                    )}
                                </tr>
                                {(hasRestricted || hasOptional) && (
                                    <tr className="text-sm text-text-muted">
                                        <td className="px-4 py-3">
                                            {hasRestricted ? t('money.withRestricted') : t('money.optionalExtra')}
                                        </td>
                                        {categories.map((c) => (
                                            <td key={c} className="px-3.5 py-3 text-right tabular-nums">
                                                {hasRestricted ? amount(restricted[c]) : ''}
                                            </td>
                                        ))}
                                        {canEdit && (
                                            <td colSpan={2} className="px-2 text-xs text-text-subtle">
                                                {hasOptional && hasRestricted && t('money.optionalExtra')}
                                            </td>
                                        )}
                                    </tr>
                                )}
                            </tbody>
                        </table>
                    </div>
                )}
            </Card>

            <aside className="flex flex-col gap-5">
                {canEdit ? (
                    <Card title={t('money.appliesTo')}>
                        {covered.length === 0 ? (
                            <p className="text-sm text-text-muted">{t('money.noCoverage')}</p>
                        ) : (
                            <div className="flex flex-col gap-3">
                                <div className="flex flex-col gap-1.5">
                                    <span className="text-sm text-text-muted">
                                        {t('money.programmesCount', { count: covered.length })}
                                    </span>
                                    <div className="flex flex-wrap gap-1.5">
                                        {covered.map((p) => (
                                            <span
                                                key={p.id}
                                                title={p.name}
                                                className="rounded-sm bg-cobalt-50 px-1.5 py-0.5 font-mono text-xs text-cobalt-700"
                                            >
                                                {p.code}
                                            </span>
                                        ))}
                                    </div>
                                </div>
                                <div className="flex flex-col gap-1.5">
                                    <span className="text-sm text-text-muted">{t('money.levels')}</span>
                                    <div className="flex flex-wrap gap-1.5">
                                        {levels.map((level) => (
                                            <span
                                                key={level}
                                                className="rounded-sm bg-sand-100 px-1.5 py-0.5 font-mono text-xs"
                                            >
                                                L{level}
                                            </span>
                                        ))}
                                    </div>
                                </div>
                            </div>
                        )}
                    </Card>
                ) : (
                    <Card>
                        <ApprovalTimeline title={t('money.approval')} steps={localise(steps, t)} />
                    </Card>
                )}
                {canEdit || manages ? (
                    <Callout title={canEdit ? t('money.categoryTitle') : t('money.lockedTitle')}>
                        {canEdit ? t('money.categoryLead') : t('money.lockedLead')}
                    </Callout>
                ) : (
                    <Callout title={t('money.deansTitle')}>
                        {t('money.deansLead', { scope: structure.faculty?.name ?? t('money.wholeUniversity') })}
                    </Callout>
                )}
            </aside>
        </div>
    );
}

function OnlyFor({
    programmes,
    value,
    onChange,
}: {
    programmes: ProgrammeOption[];
    value: number[];
    onChange: (ids: number[]) => void;
}) {
    const { t } = useTranslation();
    const chosen = programmes.filter((p) => value.includes(p.id));
    const stray = value.length > chosen.length;

    return (
        <MultiSelect<number>
            aria-label={t('money.onlyFor')}
            value={value}
            onChange={onChange}
            heading={t('money.onlyFor')}
            disabled={programmes.length === 0 && value.length === 0}
            options={programmes.map((p) => ({ value: p.id, label: p.name, hint: p.code, keywords: p.code }))}
            triggerClassName={cn(
                'mt-0.5 self-start text-xs font-medium hover:underline disabled:no-underline disabled:opacity-60',
                stray ? 'text-red-700' : value.length > 0 ? 'text-cobalt-700' : 'text-text-subtle',
            )}
        >
            {value.length === 0
                ? t('money.allProgrammes')
                : t('money.onlyCodes', { codes: chosen.map((p) => p.code).join(', ') || '—' })}
        </MultiSelect>
    );
}

function InstalmentsTab({ form, canEdit, structure }: FormProps) {
    const { t } = useTranslation();
    const amount = useAmount();
    const day = useDay();
    const instalments = form.data.instalments;
    const required = totals(form.data.items, false);
    const share = instalments.reduce((sum, i) => sum + (Number(i.share) || 0), 0);
    const update = (index: number, change: Partial<Instalment>) =>
        form.setData(
            'instalments',
            instalments.map((item, i) => (i === index ? { ...item, ...change } : item)),
        );
    const add = () =>
        form.setData('instalments', [
            ...instalments,
            {
                name: t('money.nthInstalment', { n: instalments.length + 1 }),
                share: Math.max(0, 100 - share),
                due_on: '',
            },
        ]);
    const penalty =
        form.data.penalty_kind === 'flat'
            ? form.data.penalty_amount
            : Math.round((required.national * form.data.penalty_amount) / 100);
    const worst = form.data.penalty_per === 'instalment' ? penalty * instalments.length : penalty;

    return (
        <div className="flex flex-col gap-5">
            <div className="grid gap-5 lg:grid-cols-[minmax(0,1fr)_360px]">
                <Card
                    padded={false}
                    title={t('money.instalmentPlan')}
                    lead={t('money.instalmentLead')}
                    action={
                        canEdit &&
                        instalments.length < 12 && <AddButton onClick={add}>{t('money.addInstalment')}</AddButton>
                    }
                >
                    <div className="overflow-x-auto">
                        <table className="w-full min-w-[560px] text-base">
                            <thead>
                                <tr className="border-y border-border text-left text-xs font-semibold tracking-caps text-text-muted uppercase">
                                    <th className="px-4 py-2.5">{t('money.instalment')}</th>
                                    <th className="w-[100px] px-2 py-2.5">{t('money.share')}</th>
                                    <th className="w-[170px] px-2 py-2.5">{t('money.dueBy')}</th>
                                    <th className="w-[140px] px-2 py-2.5 text-right">{t('money.nationalAmount')}</th>
                                    {canEdit && <th className="w-[44px]" />}
                                </tr>
                            </thead>
                            <tbody>
                                {instalments.map((instalment, index) => (
                                    <tr key={index} className="border-b border-sand-100">
                                        <td className="px-4 py-2">
                                            {canEdit ? (
                                                <TextInput
                                                    aria-label={t('money.instalment')}
                                                    value={instalment.name}
                                                    onChange={(e) => update(index, { name: e.target.value })}
                                                />
                                            ) : (
                                                instalment.name
                                            )}
                                        </td>
                                        <td className="px-2 py-2">
                                            {canEdit ? (
                                                <TextInput
                                                    aria-label={t('money.share')}
                                                    type="number"
                                                    min={1}
                                                    max={100}
                                                    value={instalment.share}
                                                    invalid={share !== 100}
                                                    onChange={(e) => update(index, { share: Number(e.target.value) })}
                                                    leading={null}
                                                />
                                            ) : (
                                                `${instalment.share}%`
                                            )}
                                        </td>
                                        <td className="px-2 py-2">
                                            {canEdit ? (
                                                <TextInput
                                                    aria-label={t('money.dueBy')}
                                                    type="date"
                                                    value={instalment.due_on}
                                                    min={structure.academic_year.starts_on.slice(0, 10)}
                                                    onChange={(e) => update(index, { due_on: e.target.value })}
                                                />
                                            ) : (
                                                instalment.due_on && day(instalment.due_on)
                                            )}
                                        </td>
                                        <td className="px-2 py-2 text-right tabular-nums">
                                            {amount(
                                                Math.round((required.national * (Number(instalment.share) || 0)) / 100),
                                            )}{' '}
                                            <span className="text-text-subtle">XAF</span>
                                        </td>
                                        {canEdit && (
                                            <td className="pr-3">
                                                <RemoveButton
                                                    label={t('common.remove', { label: instalment.name })}
                                                    onClick={() =>
                                                        form.setData(
                                                            'instalments',
                                                            instalments.filter((_, i) => i !== index),
                                                        )
                                                    }
                                                />
                                            </td>
                                        )}
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                    <p
                        className={cn(
                            'flex items-center gap-2 px-4 py-3 text-sm',
                            share === 100 ? 'text-text' : 'text-red-700',
                        )}
                    >
                        {share === 100 ? (
                            <span className="flex size-5 items-center justify-center rounded-full bg-leaf-50 text-leaf-700">
                                <Check className="size-3" strokeWidth={3} aria-hidden />
                            </span>
                        ) : (
                            <CircleAlert className="size-4" aria-hidden />
                        )}
                        {share === 100 ? t('money.allocated') : t('money.allocatedWrong', { share })}
                    </p>
                </Card>

                <Card title={t('money.latePenalty')} lead={t('money.latePenaltyLead')}>
                    <div className="grid grid-cols-2 gap-3">
                        <Field label={t('money.penalty')}>
                            {(field) => (
                                <TextInput
                                    id={field.id}
                                    type="number"
                                    min={0}
                                    disabled={!canEdit}
                                    value={form.data.penalty_amount}
                                    onChange={(e) => form.setData('penalty_amount', Number(e.target.value))}
                                />
                            )}
                        </Field>
                        <Field label={t('money.penaltyType')}>
                            {(field) => (
                                <Select<'flat' | 'percent'>
                                    id={field.id}
                                    disabled={!canEdit}
                                    value={form.data.penalty_kind}
                                    onChange={(kind) => form.setData('penalty_kind', kind)}
                                    options={[
                                        { value: 'flat', label: t('money.flatAmount') },
                                        { value: 'percent', label: t('money.percentOfRequired') },
                                    ]}
                                />
                            )}
                        </Field>
                        <Field label={t('money.after')} aside={t('money.daysLate')}>
                            {(field) => (
                                <TextInput
                                    id={field.id}
                                    type="number"
                                    min={0}
                                    max={365}
                                    disabled={!canEdit}
                                    value={form.data.penalty_after_days}
                                    onChange={(e) => form.setData('penalty_after_days', Number(e.target.value))}
                                />
                            )}
                        </Field>
                        <Field label={t('money.applies')}>
                            {(field) => (
                                <Select<'instalment' | 'invoice'>
                                    id={field.id}
                                    disabled={!canEdit}
                                    value={form.data.penalty_per}
                                    onChange={(per) => form.setData('penalty_per', per)}
                                    options={[
                                        { value: 'instalment', label: t('money.perInstalment') },
                                        { value: 'invoice', label: t('money.perInvoice') },
                                    ]}
                                />
                            )}
                        </Field>
                    </div>
                    <p className="mt-3 text-sm text-text-muted">
                        {penalty === 0 ? t('money.noPenalty') : t('money.worstCase', { amount: amount(worst) })}
                    </p>
                </Card>
            </div>

            <Timeline
                year={structure.academic_year}
                instalments={instalments}
                required={required.national}
                penalty={penalty}
                penaltyAfter={form.data.penalty_after_days}
                grace={form.data.hold_grace_days}
            />
        </div>
    );
}

function Timeline({
    year,
    instalments,
    required,
    penalty,
    penaltyAfter,
    grace,
}: {
    year: Structure['academic_year'];
    instalments: Instalment[];
    required: number;
    penalty: number;
    penaltyAfter: number;
    grace: number;
}) {
    const { t, locale } = useTranslation();
    const amount = useAmount();
    const day = useDay();
    const start = new Date(`${year.starts_on.slice(0, 10)}T00:00:00`);
    const end = new Date(`${year.ends_on.slice(0, 10)}T00:00:00`);
    const span = end.getTime() - start.getTime();
    const at = (d: Date) => Math.min(100, Math.max(0, ((d.getTime() - start.getTime()) / span) * 100));
    const plus = (iso: string, days: number) => {
        const d = new Date(`${iso}T00:00:00`);
        d.setDate(d.getDate() + days);
        return d;
    };
    const iso = (d: Date) => d.toISOString().slice(0, 10);

    const months: Date[] = [];
    for (let m = new Date(start.getFullYear(), start.getMonth(), 1); m <= end; m.setMonth(m.getMonth() + 1)) {
        months.push(new Date(m));
    }
    const dated = instalments.filter((i) => i.due_on);

    if (span <= 0) return null;

    return (
        <Card
            title={t('money.timeline')}
            lead={t('money.timelineLead', { year: year.name })}
            action={
                <span className="hidden flex-wrap gap-4 text-xs text-text-muted sm:flex">
                    <Legend className="rounded-[2px] bg-cobalt-50 ring-1 ring-cobalt-100">{t('money.teaching')}</Legend>
                    <Legend className="rounded-full bg-cobalt-600">{t('money.dueDate')}</Legend>
                    <Legend className="rounded-full bg-red-600">{t('money.penalty')}</Legend>
                    <Legend className="rounded-full bg-amber-500">{t('money.holdStarts')}</Legend>
                </span>
            }
        >
            <div className="overflow-x-auto">
                <div className="relative min-w-[720px] pb-2">
                    <div className="relative h-5 text-xs text-text-muted">
                        {months.map((m) => (
                            <span key={m.toISOString()} className="absolute" style={{ left: `${at(m)}%` }}>
                                {m.toLocaleDateString(locale === 'fr' ? 'fr-FR' : 'en-GB', { month: 'short' })}
                            </span>
                        ))}
                    </div>
                    <div className="relative" style={{ height: 136 }}>
                        {months.map((m) => (
                            <span
                                key={m.toISOString()}
                                aria-hidden
                                className="absolute top-0 bottom-0 w-px bg-sand-100"
                                style={{ left: `${at(m)}%` }}
                            />
                        ))}
                        {(year.semesters ?? []).map((s) => {
                            const left = at(new Date(`${s.starts_on.slice(0, 10)}T00:00:00`));
                            const right = at(new Date(`${s.ends_on.slice(0, 10)}T00:00:00`));
                            return (
                                <div
                                    key={s.name}
                                    className="absolute top-2 h-7 truncate rounded-md border border-cobalt-100 bg-cobalt-50 px-2.5 text-sm leading-7 font-medium text-cobalt-800"
                                    style={{ left: `${left}%`, width: `${right - left}%` }}
                                >
                                    {s.name} · {day(s.starts_on, false)} – {day(s.ends_on, false)}
                                </div>
                            );
                        })}
                        {dated.map((i) => {
                            const due = new Date(`${i.due_on}T00:00:00`);
                            const left = at(due);
                            return (
                                <div key={i.name + i.due_on}>
                                    <span
                                        aria-hidden
                                        className="absolute top-10 bottom-0 w-0.5 bg-cobalt-600"
                                        style={{ left: `${left}%` }}
                                    />
                                    <Marker left={left} top={44} tone="cobalt">
                                        {day(i.due_on, false)} · {i.share}% ·{' '}
                                        {amount(Math.round((required * i.share) / 100))} XAF
                                    </Marker>
                                    {penalty > 0 && (
                                        <Marker left={at(plus(i.due_on, penaltyAfter))} top={74} tone="red">
                                            {day(iso(plus(i.due_on, penaltyAfter)), false)} · +{amount(penalty)} XAF
                                        </Marker>
                                    )}
                                    <Marker left={at(plus(i.due_on, grace))} top={104} tone="amber">
                                        {t('money.holdFrom', { date: day(iso(plus(i.due_on, grace)), false) })}
                                    </Marker>
                                </div>
                            );
                        })}
                    </div>
                </div>
            </div>
        </Card>
    );
}

const markerTones = {
    cobalt: 'border-cobalt-200 bg-bg text-cobalt-800 [&>i]:bg-cobalt-600',
    red: 'border-transparent bg-red-50 text-red-700 [&>i]:bg-red-600',
    amber: 'border-transparent bg-amber-50 text-amber-700 [&>i]:bg-amber-500',
};

function Marker({
    left,
    top,
    tone,
    children,
}: {
    left: number;
    top: number;
    tone: keyof typeof markerTones;
    children: ReactNode;
}) {
    return (
        <span
            className={cn(
                'absolute flex h-6 items-center gap-1.5 rounded-full border px-2.5 text-xs font-semibold whitespace-nowrap',
                markerTones[tone],
            )}
            style={{ left: `calc(${left}% + 4px)`, top }}
        >
            <i className="size-1.5 rounded-full" aria-hidden />
            {children}
        </span>
    );
}

function Legend({ className, children }: { className: string; children: ReactNode }) {
    return (
        <span className="flex items-center gap-1.5">
            <span className={cn('size-2', className)} aria-hidden />
            {children}
        </span>
    );
}

const blockText: Record<string, { title: TranslationKey; lead: TranslationKey }> = {
    registration: { title: 'money.blocks.registration', lead: 'money.blocks.registrationLead' },
    results: { title: 'money.blocks.results', lead: 'money.blocks.resultsLead' },
    transcripts: { title: 'money.blocks.transcripts', lead: 'money.blocks.transcriptsLead' },
    exams: { title: 'money.blocks.exams', lead: 'money.blocks.examsLead' },
    halls: { title: 'money.blocks.halls', lead: 'money.blocks.hallsLead' },
};

function HoldsTab({ form, canEdit, holdBlocks }: FormProps) {
    const { t } = useTranslation();
    const amount = useAmount();
    const day = useDay();
    const blocks = form.data.hold_blocks;
    const toggle = (block: string, on: boolean) =>
        form.setData('hold_blocks', on ? [...blocks, block] : blocks.filter((b) => b !== block));
    const required = totals(form.data.items, false);
    const second = form.data.instalments[1] ?? form.data.instalments[0];
    const owed = second ? Math.round((required.national * second.share) / 100) : required.national;

    return (
        <div className="grid gap-5 lg:grid-cols-[minmax(0,1fr)_340px]">
            <div className="flex flex-col gap-5">
                <Card
                    icon={<Clock className="size-4" />}
                    iconTone="bg-sun-50 text-sun-700"
                    title={t('money.whenHoldStarts')}
                    lead={t('money.whenHoldStartsLead')}
                >
                    <div className="grid gap-3 sm:grid-cols-2">
                        <Field label={t('money.gracePeriod')} aside={t('money.days')} hint={t('money.graceHint')}>
                            {(field) => (
                                <TextInput
                                    id={field.id}
                                    type="number"
                                    min={0}
                                    max={365}
                                    disabled={!canEdit}
                                    aria-describedby={field.describedBy}
                                    value={form.data.hold_grace_days}
                                    onChange={(e) => form.setData('hold_grace_days', Number(e.target.value))}
                                />
                            )}
                        </Field>
                        <Field label={t('money.ignoreBelow')} aside="XAF" hint={t('money.ignoreHint')}>
                            {(field) => (
                                <TextInput
                                    id={field.id}
                                    type="number"
                                    min={0}
                                    disabled={!canEdit}
                                    aria-describedby={field.describedBy}
                                    value={form.data.hold_min_balance}
                                    onChange={(e) => form.setData('hold_min_balance', Number(e.target.value))}
                                />
                            )}
                        </Field>
                    </div>
                </Card>

                <Card
                    padded={false}
                    icon={<Lock className="size-4" />}
                    iconTone="bg-red-50 text-red-700"
                    title={t('money.whatHoldBlocks')}
                    lead={t('money.whatHoldBlocksLead')}
                    action={
                        <span className="text-sm text-text-muted">
                            {t('money.blockedCount', { count: blocks.length, total: holdBlocks.length })}
                        </span>
                    }
                >
                    <ul className="border-t border-border">
                        {holdBlocks.map((block) => (
                            <li key={block} className="border-b border-sand-100 last:border-b-0">
                                <label className="flex items-start gap-3 px-5 py-3">
                                    <input
                                        type="checkbox"
                                        disabled={!canEdit}
                                        checked={blocks.includes(block)}
                                        onChange={(e) => toggle(block, e.target.checked)}
                                        className="mt-0.5 size-[18px] accent-primary"
                                    />
                                    <span className="flex flex-col gap-0.5">
                                        <span className="text-base font-semibold">{t(blockText[block].title)}</span>
                                        <span className="text-sm text-text-muted">{t(blockText[block].lead)}</span>
                                    </span>
                                </label>
                            </li>
                        ))}
                    </ul>
                </Card>
            </div>

            <Card
                title={t('money.studentSees')}
                action={<span className="text-sm text-text-muted">{t('money.portal')}</span>}
            >
                {blocks.length === 0 ? (
                    <p className="text-sm text-text-muted">{t('money.noHolds')}</p>
                ) : (
                    <div className="flex gap-3 rounded-lg border border-amber-500/30 bg-amber-50 p-3.5">
                        <span className="flex size-8 shrink-0 items-center justify-center rounded-full bg-amber-500 text-white">
                            <CircleAlert className="size-4" aria-hidden />
                        </span>
                        <span className="flex flex-col gap-0.5 text-sm">
                            <span className="font-semibold text-amber-700">
                                {t(blocks.includes('results') ? 'money.resultsOnHold' : 'money.accountOnHold')}
                            </span>
                            <span>
                                {second?.due_on
                                    ? t('money.youOwe', { amount: amount(owed), date: day(second.due_on, false) })
                                    : t('money.youOweNoDate', { amount: amount(owed) })}
                            </span>
                        </span>
                    </div>
                )}
            </Card>
        </div>
    );
}

function CoverageTab({ form, canEdit, programmes, elsewhere, structure }: FormProps) {
    const { t } = useTranslation();
    const [search, setSearch] = useState('');
    const coverages = form.data.coverages;
    const key = (programme: number, level: number) => `${programme}:${level}`;
    const mine = useMemo(() => new Set(coverages.map((c) => key(c.programme_id, c.level))), [coverages]);
    const others = useMemo(() => {
        const map = new Map<string, string[]>();
        for (const e of elsewhere ?? []) {
            const k = key(e.programme_id, e.level);
            map.set(k, [...(map.get(k) ?? []), e.code]);
        }
        return map;
    }, [elsewhere]);
    const allLevels = [...new Set(programmes.flatMap((p) => p.levels))].sort((a, b) => a - b);
    const needle = search.trim().toLowerCase();
    const ordered = [...programmes]
        .filter((p) => !needle || p.name.toLowerCase().includes(needle) || p.code.toLowerCase().includes(needle))
        .sort((a, b) => {
            const own = (p: ProgrammeOption) => (p.levels.some((l) => mine.has(key(p.id, l))) ? 0 : 1);
            const faculty = (p: ProgrammeOption) =>
                structure.faculty_id && p.faculty_id === structure.faculty_id ? 0 : 1;
            return own(a) - own(b) || faculty(a) - faculty(b) || a.name.localeCompare(b.name);
        });

    const toggle = (programme: number, level: number) =>
        form.setData(
            'coverages',
            mine.has(key(programme, level))
                ? coverages.filter((c) => !(c.programme_id === programme && c.level === level))
                : [...coverages, { programme_id: programme, level }],
        );
    const toggleRow = (p: ProgrammeOption) => {
        const all = p.levels.every((l) => mine.has(key(p.id, l)));
        form.setData('coverages', [
            ...coverages.filter((c) => c.programme_id !== p.id),
            ...(all ? [] : p.levels.map((level) => ({ programme_id: p.id, level }))),
        ]);
    };

    return (
        <Card
            padded={false}
            title={t('money.programmesAndLevels')}
            lead={t('money.coverageLead')}
            action={
                canEdit && (
                    <label className="flex h-9 w-56 items-center gap-2 rounded-md bg-sand-100 px-2.5 text-sm shadow-well">
                        <input
                            type="search"
                            value={search}
                            onChange={(e) => setSearch(e.target.value)}
                            placeholder={t('money.findProgramme')}
                            className="min-w-0 grow bg-transparent outline-none placeholder:text-text-subtle"
                        />
                    </label>
                )
            }
        >
            {ordered.length === 0 ? (
                <EmptyState title={canEdit ? t('money.noProgrammes') : t('money.noCoverage')} />
            ) : (
                <div className="overflow-x-auto">
                    <table className="w-full min-w-[640px] text-base">
                        <thead>
                            <tr className="border-y border-border text-left text-xs font-semibold tracking-caps text-text-muted uppercase">
                                <th className="px-4 py-2.5">{t('money.programme')}</th>
                                {allLevels.map((level) => (
                                    <th key={level} className="w-[96px] px-2 py-2.5">
                                        L{level}
                                    </th>
                                ))}
                            </tr>
                        </thead>
                        <tbody>
                            {ordered.map((p) => {
                                const clash = p.levels.some((l) => mine.has(key(p.id, l)) && others.has(key(p.id, l)));
                                return (
                                    <tr
                                        key={p.id}
                                        className={cn(
                                            'border-b border-sand-100',
                                            clash && 'shadow-[inset_3px_0_0_var(--color-red-600)]',
                                        )}
                                    >
                                        <td className="px-4 py-2.5">
                                            <span className="flex flex-col">
                                                {canEdit ? (
                                                    <button
                                                        type="button"
                                                        onClick={() => toggleRow(p)}
                                                        className="text-left font-semibold hover:text-primary"
                                                        title={t('money.toggleAllLevels')}
                                                    >
                                                        {p.name}
                                                    </button>
                                                ) : (
                                                    <span className="font-semibold">{p.name}</span>
                                                )}
                                                <span className="text-xs text-text-subtle">
                                                    {p.code} · {p.department}
                                                </span>
                                            </span>
                                        </td>
                                        {allLevels.map((level) => {
                                            if (!p.levels.includes(level)) return <td key={level} className="px-2" />;
                                            const k = key(p.id, level);
                                            return (
                                                <td key={level} className="px-2 py-2.5">
                                                    <LevelChip
                                                        code={structure.code}
                                                        selected={mine.has(k)}
                                                        others={others.get(k) ?? []}
                                                        disabled={!canEdit}
                                                        label={`${p.name} L${level}`}
                                                        onClick={() => toggle(p.id, level)}
                                                    />
                                                </td>
                                            );
                                        })}
                                    </tr>
                                );
                            })}
                        </tbody>
                    </table>
                </div>
            )}
        </Card>
    );
}

function LevelChip({
    code,
    selected,
    others,
    disabled,
    label,
    onClick,
}: {
    code: string;
    selected: boolean;
    others: string[];
    disabled: boolean;
    label: string;
    onClick: () => void;
}) {
    const { t } = useTranslation();
    const clash = selected && others.length > 0;
    const classes = cn(
        'inline-flex h-7 max-w-full items-center gap-1 truncate rounded-md px-2 text-xs font-semibold',
        clash
            ? 'border border-red-600 bg-red-50 text-red-700'
            : selected
              ? 'bg-cobalt-50 text-cobalt-700'
              : others.length > 0
                ? 'bg-sand-100 font-mono font-medium text-text-muted'
                : 'border border-dashed border-sand-300 text-text-subtle',
        !disabled && 'hover:brightness-95',
    );
    const content = clash ? (
        t('money.inTwo', { count: others.length + 1 })
    ) : selected ? (
        <>
            <Check className="size-3" strokeWidth={3} aria-hidden />
            {code}
        </>
    ) : others.length > 0 ? (
        others.join(', ')
    ) : disabled ? (
        '—'
    ) : (
        <>
            <Plus className="size-3" aria-hidden />
            {t('money.add')}
        </>
    );

    if (disabled) {
        return selected ? <span className={classes}>{content}</span> : <span className="text-text-subtle">—</span>;
    }

    return (
        <button
            type="button"
            aria-pressed={selected}
            aria-label={label}
            title={others.length > 0 ? t('money.alsoIn', { codes: others.join(', ') }) : undefined}
            onClick={onClick}
            className={classes}
        >
            {content}
        </button>
    );
}

const changeLabels: Record<string, TranslationKey> = {
    'fee_structure.created': 'money.changes.created',
    'fee_structure.updated': 'money.changes.updated',
    'fee_structure.copied': 'money.changes.copied',
    'fee_structures.copied': 'money.changes.copied',
    'approval.submitted': 'money.changes.submitted',
    'approval.resubmitted': 'money.changes.submitted',
    'approval.approved': 'money.changes.approved',
    'approval.returned': 'money.changes.returned',
};

function HistoryList({ history }: { history: Props['history'] }) {
    const { t, locale } = useTranslation();
    const when = (at: string) =>
        new Date(at).toLocaleString(locale === 'fr' ? 'fr-FR' : 'en-GB', {
            day: 'numeric',
            month: 'short',
            hour: '2-digit',
            minute: '2-digit',
        });

    if (history.length === 0) {
        return <EmptyState title={t('money.noHistory')} />;
    }

    return (
        <section className="overflow-hidden rounded-xl border border-border bg-bg">
            <ol>
                {history.map((change, index) => (
                    <li
                        key={index}
                        className="flex items-center justify-between gap-4 border-t border-sand-100 px-5 py-3 first:border-t-0"
                    >
                        <span className="text-base">
                            {changeLabels[change.action] ? t(changeLabels[change.action]) : change.action}
                            {change.actor && <span className="text-text-muted"> · {change.actor}</span>}
                        </span>
                        <time className="text-sm text-text-subtle">{when(change.at)}</time>
                    </li>
                ))}
            </ol>
        </section>
    );
}

function SubmitModal({
    structure,
    form: draft,
    onClose,
}: {
    structure: Structure;
    form: FormProps['form'];
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const amount = useAmount();
    const day = useDay();
    const firstDue = [...draft.data.instalments]
        .map((i) => i.due_on)
        .filter(Boolean)
        .sort()[0];
    const form = useForm({
        invoices_on: structure.invoices_on?.slice(0, 10) ?? structure.academic_year.starts_on.slice(0, 10),
        comment: '',
    });
    const required = totals(draft.data.items, false);
    const programmes = new Set(draft.data.coverages.map((c) => c.programme_id)).size;
    const submit = () => {
        form.transform((data) => ({ ...data, comment: data.comment || null }));
        form.post(`${list}/${structure.id}/submission`, { preserveScroll: true, onSuccess: onClose });
    };
    const error = (form.errors as Record<string, string>).structure;

    return (
        <Modal
            open
            onClose={onClose}
            width={560}
            title={t(structure.status === 'returned' ? 'money.resubmitTitle' : 'money.submitTitle')}
            subtitle={t('money.submitLead')}
            actionsNote={t('money.goesToVC')}
            actions={
                <>
                    <Button onClick={onClose}>{t('money.backToEdit')}</Button>
                    <Button
                        variant="primary"
                        icon={<Send className="size-4" />}
                        loading={form.processing}
                        onClick={submit}
                    >
                        {t('money.submitForApproval')}
                    </Button>
                </>
            }
        >
            <div className="flex flex-col gap-4 text-text">
                <div className="overflow-hidden rounded-lg border border-border">
                    {categories.map((c) => (
                        <div
                            key={c}
                            className="flex items-center justify-between border-b border-sand-100 px-4 py-2.5 text-sm last:border-b-0"
                        >
                            <span>{t('money.perYearFor', { category: t(categoryLabel[c]) })}</span>
                            <span className="font-semibold tabular-nums">{amount(required[c])} XAF</span>
                        </div>
                    ))}
                    <p className="bg-sand-50 px-4 py-2.5 text-xs text-text-muted">
                        {t('money.submitSummary', {
                            items: draft.data.items.length,
                            instalments: draft.data.instalments.length,
                            programmes,
                        })}
                    </p>
                </div>
                {error && <p className="rounded-md bg-red-50 px-3 py-2 text-sm text-red-700">{error}</p>}
                <div className="grid gap-3 sm:grid-cols-[200px_1fr]">
                    <Field
                        label={t('money.invoicesGoOut')}
                        hint={firstDue ? t('money.firstDue', { date: day(firstDue, false) }) : undefined}
                        error={form.errors.invoices_on}
                    >
                        {(field) => (
                            <TextInput
                                id={field.id}
                                type="date"
                                invalid={field.invalid}
                                aria-describedby={field.describedBy}
                                value={form.data.invoices_on}
                                onChange={(e) => form.setData('invoices_on', e.target.value)}
                            />
                        )}
                    </Field>
                    <Field label={t('money.noteToVC')} aside={t('academics.optional')} error={form.errors.comment}>
                        {(field) => (
                            <TextArea
                                id={field.id}
                                invalid={field.invalid}
                                rows={3}
                                value={form.data.comment}
                                onChange={(e) => form.setData('comment', e.target.value)}
                            />
                        )}
                    </Field>
                </div>
            </div>
        </Modal>
    );
}

function Card({
    title,
    lead,
    action,
    icon,
    iconTone,
    padded = true,
    children,
}: {
    title?: string;
    lead?: string;
    action?: ReactNode;
    icon?: ReactNode;
    iconTone?: string;
    padded?: boolean;
    children: ReactNode;
}) {
    return (
        <section className="overflow-hidden rounded-xl border border-border bg-bg shadow-raised">
            {(title || action) && (
                <header className={cn('flex items-start justify-between gap-4 px-5 pt-4', padded ? 'pb-3' : 'pb-4')}>
                    <div className="flex items-start gap-3">
                        {icon && (
                            <span
                                className={cn('flex size-8 shrink-0 items-center justify-center rounded-md', iconTone)}
                            >
                                {icon}
                            </span>
                        )}
                        <div className="flex flex-col gap-0.5">
                            {title && <h2 className="text-md font-semibold">{title}</h2>}
                            {lead && <p className="text-sm text-text-muted">{lead}</p>}
                        </div>
                    </div>
                    {action}
                </header>
            )}
            <div className={cn(padded && 'px-5 pb-5', !title && !action && padded && 'pt-5')}>{children}</div>
        </section>
    );
}

function Banner({ tone, title, children }: { tone: 'danger' | 'warning'; title: string; children: ReactNode }) {
    return (
        <section
            role={tone === 'danger' ? 'alert' : 'status'}
            className={cn(
                'flex items-start gap-3 rounded-xl border px-4 py-3.5',
                tone === 'danger' ? 'border-red-600/25 bg-red-50' : 'border-amber-500/30 bg-amber-50',
            )}
        >
            <span
                className={cn(
                    'flex size-8 shrink-0 items-center justify-center rounded-full text-white',
                    tone === 'danger' ? 'bg-red-600' : 'bg-amber-500',
                )}
            >
                {tone === 'danger' ? <X className="size-4" aria-hidden /> : <Clock className="size-4" aria-hidden />}
            </span>
            <div className="flex min-w-0 flex-col gap-0.5 text-base">
                <p className={cn('text-md font-semibold', tone === 'danger' ? 'text-red-700' : 'text-amber-700')}>
                    {title}
                </p>
                <div className="text-text">{children}</div>
            </div>
        </section>
    );
}

function Callout({ title, children }: { title: string; children: ReactNode }) {
    return (
        <section className="flex gap-3 rounded-xl border border-cobalt-100 bg-cobalt-50 p-4">
            <span className="flex size-8 shrink-0 items-center justify-center rounded-full bg-cobalt-600 text-white">
                <Info className="size-4" aria-hidden />
            </span>
            <div className="flex flex-col gap-1">
                <p className="text-md font-semibold text-cobalt-700">{title}</p>
                <p className="text-sm text-text">{children}</p>
            </div>
        </section>
    );
}

function Notice({ children }: { children: ReactNode }) {
    return (
        <p role="status" className="flex items-center gap-2 rounded-md bg-leaf-50 px-4 py-3 text-base text-leaf-700">
            <CircleCheck className="size-4" aria-hidden />
            {children}
        </p>
    );
}

function Tag({ children }: { children: ReactNode }) {
    return <span className="rounded-sm bg-sand-100 px-1.5 py-0.5 text-xs font-medium text-text-muted">{children}</span>;
}

function AddButton({ onClick, children }: { onClick: () => void; children: ReactNode }) {
    return (
        <button
            type="button"
            onClick={onClick}
            className="flex shrink-0 items-center gap-1.5 text-base font-semibold text-cobalt-700 hover:text-cobalt-800"
        >
            <Plus className="size-4" aria-hidden />
            {children}
        </button>
    );
}

function RemoveButton({ label, onClick }: { label: string; onClick: () => void }) {
    return (
        <button
            type="button"
            aria-label={label}
            title={label}
            onClick={onClick}
            className="flex size-8 items-center justify-center rounded-md text-text-subtle hover:bg-red-50 hover:text-red-700"
        >
            <Trash2 className="size-4" />
        </button>
    );
}

function AmountInput({ label, value, onChange }: { label: string; value: number; onChange: (value: number) => void }) {
    return (
        <input
            aria-label={label}
            inputMode="numeric"
            value={value === 0 ? '0' : value.toLocaleString('en-GB')}
            onChange={(e) => onChange(Number(e.target.value.replace(/[^\d]/g, '')) || 0)}
            className="surface-well h-10 w-full rounded-md border border-sand-300 px-3 text-right text-base tabular-nums shadow-well outline-none focus:border-primary focus:shadow-[0_0_0_3px_#3451D129]"
        />
    );
}

FeeStructure.layout = MoneyLayout;
