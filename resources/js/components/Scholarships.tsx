import { useForm } from '@inertiajs/react';
import { Plus, X } from 'lucide-react';

import { Button } from '@/components/Button';
import { Drawer } from '@/components/Drawer';
import { type AcademicYear, useAmount } from '@/components/Fees';
import { Field, TextInput } from '@/components/Field';
import { Select } from '@/components/Select';
import { StatusBadge, ToneBadge } from '@/components/StatusBadge';
import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

export type SchemeKind = 'percentage' | 'fixed' | 'full';
export type SchemeStatus = 'draft' | 'submitted' | 'returned' | 'approved';
export type Renewal = 'none' | 'yearly' | 'while_eligible';
export type RuleField = 'cgpa' | 'level' | 'faculty' | 'programme' | 'category' | 'gender';
export type RuleOp = 'gte' | 'lte' | 'eq';

export interface Rule {
    field: RuleField;
    op: RuleOp;
    value: string;
}

export interface Scheme {
    id: number;
    academic_year_id: number;
    code: string;
    name: string;
    kind: SchemeKind;
    value: number;
    covers: string[];
    covers_penalties: boolean;
    rules: Rule[];
    renewal: Renewal;
    budget_cap: number;
    sponsor: string | null;
    status: SchemeStatus;
    approval_request_id: number | null;
    academic_year?: AcademicYear;
}

export interface Option {
    id: number;
    code: string;
    name: string;
}

export interface SchemeOptions {
    feeItems: string[] | null;
    faculties: Option[];
    programmes: Option[];
}

export const schemesPath = '/staff/money/scholarships';

const kinds: SchemeKind[] = ['percentage', 'fixed', 'full'];
const renewals: Renewal[] = ['none', 'yearly', 'while_eligible'];
const fields: RuleField[] = ['cgpa', 'level', 'faculty', 'programme', 'category', 'gender'];
const ops: Record<RuleOp, string> = { gte: '≥', lte: '≤', eq: '=' };

const kindTones: Record<SchemeKind, string> = {
    full: 'bg-cobalt-50 text-cobalt-700',
    percentage: 'bg-cat-lilac-bg text-cat-lilac-text',
    fixed: 'bg-cat-peach-bg text-cat-peach-text',
};

export function KindBadge({ kind }: { kind: SchemeKind }) {
    const { t } = useTranslation();

    return (
        <span
            className={cn(
                'inline-flex rounded-md px-2 py-0.5 text-xs font-semibold whitespace-nowrap',
                kindTones[kind],
            )}
        >
            {t(`scholarships.kinds.${kind}`)}
        </span>
    );
}

export function SchemeStatusBadge({ status }: { status: SchemeStatus }) {
    const { t } = useTranslation();

    if (status === 'approved') return <ToneBadge tone="success">{t('scholarships.active')}</ToneBadge>;
    if (status === 'submitted') return <ToneBadge tone="warning">{t('scholarships.pending')}</ToneBadge>;

    return <StatusBadge status={status} />;
}

/** The value as the list shows it: 100%, 50% or 75,000 XAF. */
export function useSchemeValue() {
    const amount = useAmount();

    return (scheme: Pick<Scheme, 'kind' | 'value'>) =>
        scheme.kind === 'fixed' ? `${amount(scheme.value)} XAF` : `${scheme.value}%`;
}

/** One condition in words, such as "CGPA ≥ 3.6" or "Faculty = Science". */
export function useRuleText(options: Pick<SchemeOptions, 'faculties' | 'programmes'>) {
    const { t } = useTranslation();

    return (rule: Rule) => {
        let value = rule.value;
        if (rule.field === 'faculty') value = options.faculties.find((f) => String(f.id) === rule.value)?.name ?? value;
        if (rule.field === 'programme')
            value = options.programmes.find((p) => String(p.id) === rule.value)?.code ?? value;
        if (rule.field === 'category') value = t(`scholarships.categories.${rule.value}` as TranslationKey);
        if (rule.field === 'gender') value = t(`scholarships.genders.${rule.value}` as TranslationKey);

        return `${t(`scholarships.fields.${rule.field}`)} ${ops[rule.op]} ${value}`;
    };
}

export function renewalText(t: ReturnType<typeof useTranslation>['t'], scheme: Pick<Scheme, 'renewal' | 'rules'>) {
    const cgpa = scheme.rules.find((r) => r.field === 'cgpa' && r.op === 'gte');
    if (scheme.renewal === 'while_eligible' && cgpa) {
        return t('scholarships.renewals.whileCgpa', { cgpa: cgpa.value });
    }

    return t(`scholarships.renewals.${scheme.renewal}`);
}

export interface SchemeDraft {
    academic_year_id: number;
    name: string;
    kind: SchemeKind;
    value: number;
    covers: string[];
    covers_penalties: boolean;
    rules: Rule[];
    renewal: Renewal;
    budget_cap: number;
    sponsor: string;
}

export function draftOf(year: AcademicYear, scheme?: Scheme | Partial<SchemeDraft>): SchemeDraft {
    return {
        academic_year_id: year.id,
        name: scheme?.name ?? '',
        kind: scheme?.kind ?? 'percentage',
        value: scheme?.value ?? 50,
        covers: scheme?.covers ?? ['Tuition'],
        covers_penalties: scheme?.covers_penalties ?? false,
        rules: scheme?.rules ?? [],
        renewal: scheme?.renewal ?? 'none',
        budget_cap: scheme?.budget_cap ?? 0,
        sponsor: scheme?.sponsor ?? '',
    };
}

export function SchemeDrawer({
    year,
    scheme,
    preset,
    options,
    onClose,
}: {
    year: AcademicYear;
    scheme?: Scheme;
    preset?: Partial<SchemeDraft>;
    options: SchemeOptions;
    onClose: () => void;
}) {
    const { t } = useTranslation();
    const amount = useAmount();
    const form = useForm<SchemeDraft & { submit: boolean }>({ ...draftOf(year, scheme ?? preset), submit: false });
    const items = Array.from(new Set([...(options.feeItems ?? []), ...form.data.covers]));
    if (items.length === 0) items.push('Tuition', 'Registration');

    const send = (submit: boolean) => {
        form.transform((data) => ({ ...data, submit }));
        const visit = { preserveScroll: true, onSuccess: onClose };
        if (scheme) form.put(`${schemesPath}/${scheme.id}`, visit);
        else form.post(schemesPath, visit);
    };
    const setRule = (index: number, rule: Partial<Rule>) =>
        form.setData(
            'rules',
            form.data.rules.map((r, i) => (i === index ? { ...r, ...rule } : r)),
        );
    const toggleCover = (name: string, on: boolean) =>
        form.setData('covers', on ? [...form.data.covers, name] : form.data.covers.filter((c) => c !== name));

    return (
        <Drawer
            open
            width={520}
            onClose={onClose}
            title={scheme ? t('scholarships.editScheme') : t('scholarships.newScheme')}
            subtitle={t('scholarships.newSchemeLead', { year: year.name })}
            footerNote={t('scholarships.savedAsDraft')}
            footer={
                <>
                    <Button loading={form.processing && !form.data.submit} onClick={() => send(false)}>
                        {t('scholarships.saveDraft')}
                    </Button>
                    <Button variant="primary" loading={form.processing} onClick={() => send(true)}>
                        {t('scholarships.submitForApproval')}
                    </Button>
                </>
            }
        >
            <form
                className="flex flex-col gap-5"
                onSubmit={(event) => {
                    event.preventDefault();
                    send(false);
                }}
            >
                <Field label={t('scholarships.name')} error={form.errors.name}>
                    {(field) => (
                        <TextInput
                            id={field.id}
                            invalid={field.invalid}
                            aria-describedby={field.describedBy}
                            value={form.data.name}
                            placeholder={t('scholarships.namePlaceholder')}
                            onChange={(event) => form.setData('name', event.target.value)}
                        />
                    )}
                </Field>

                <fieldset className="flex flex-col gap-2.5">
                    <legend className="mb-2 text-base font-semibold">{t('scholarships.typeAndValue')}</legend>
                    <div className="grid grid-cols-3 gap-2">
                        {kinds.map((kind) => (
                            <label
                                key={kind}
                                className={cn(
                                    'flex h-10 cursor-pointer items-center gap-2.5 rounded-md border px-3 text-base',
                                    form.data.kind === kind
                                        ? 'border-cobalt-600 bg-cobalt-50 font-semibold text-cobalt-700 shadow-[0_0_0_3px_#3451D11A]'
                                        : 'border-border bg-bg',
                                )}
                            >
                                <input
                                    type="radio"
                                    name="kind"
                                    className="size-4 accent-primary"
                                    checked={form.data.kind === kind}
                                    onChange={() => {
                                        form.setData((data) => ({
                                            ...data,
                                            kind,
                                            value: kind === 'full' ? 100 : kind === 'fixed' ? 50000 : 50,
                                        }));
                                    }}
                                />
                                {t(`scholarships.kinds.${kind}`)}
                            </label>
                        ))}
                    </div>
                    {form.data.kind !== 'full' && (
                        <div className="flex items-center gap-3">
                            <TextInput
                                type="number"
                                min={1}
                                max={form.data.kind === 'percentage' ? 100 : undefined}
                                aria-label={t('scholarships.value')}
                                invalid={Boolean(form.errors.value)}
                                value={form.data.value}
                                onChange={(event) => form.setData('value', Number(event.target.value))}
                                className="w-48"
                                leading={
                                    <span className="text-sm text-text-subtle">
                                        {form.data.kind === 'fixed' ? 'XAF' : '%'}
                                    </span>
                                }
                            />
                            <span className="text-sm text-text-muted">{t('scholarships.perStudentPerYear')}</span>
                        </div>
                    )}
                    {form.errors.value && <p className="text-sm text-red-700">{form.errors.value}</p>}
                </fieldset>

                <fieldset className="flex flex-col gap-2">
                    <legend className="mb-2 text-base font-semibold">{t('scholarships.feesCovered')}</legend>
                    <div className="flex flex-wrap gap-2">
                        {items.map((name) => (
                            <Check
                                key={name}
                                checked={form.data.covers.includes(name)}
                                onChange={(on) => toggleCover(name, on)}
                            >
                                {name}
                            </Check>
                        ))}
                        <Check
                            checked={form.data.covers_penalties}
                            onChange={(on) => form.setData('covers_penalties', on)}
                        >
                            {t('scholarships.latePenalty')}
                        </Check>
                    </div>
                    {form.errors.covers && <p className="text-sm text-red-700">{form.errors.covers}</p>}
                </fieldset>

                <fieldset className="flex flex-col gap-2">
                    <legend className="mb-2 flex w-full items-baseline justify-between text-base font-semibold">
                        {t('scholarships.whoIsEligible')}
                        <span className="text-sm font-normal text-text-muted">{t('scholarships.allMustHold')}</span>
                    </legend>
                    <div className="flex flex-col gap-2 rounded-lg border border-border p-3">
                        {form.data.rules.length === 0 && (
                            <p className="text-sm text-text-muted">{t('scholarships.anyone')}</p>
                        )}
                        {form.data.rules.map((rule, index) => (
                            <div key={index} className="grid grid-cols-[44px_1fr_64px_1fr_32px] items-center gap-2">
                                <span className="text-xs font-semibold text-text-muted uppercase">
                                    {index === 0 ? t('scholarships.where') : t('scholarships.and')}
                                </span>
                                <Select<RuleField>
                                    aria-label={t('scholarships.condition')}
                                    value={rule.field}
                                    searchable={false}
                                    onChange={(field) => setRule(index, { field, value: '' })}
                                    options={fields.map((f) => ({ value: f, label: t(`scholarships.fields.${f}`) }))}
                                />
                                <Select<RuleOp>
                                    aria-label={t('scholarships.comparison')}
                                    value={rule.op}
                                    searchable={false}
                                    onChange={(op) => setRule(index, { op })}
                                    options={(rule.field === 'cgpa' || rule.field === 'level'
                                        ? (['gte', 'lte', 'eq'] as RuleOp[])
                                        : (['eq'] as RuleOp[])
                                    ).map((op) => ({ value: op, label: ops[op] }))}
                                />
                                <RuleValue
                                    rule={rule}
                                    options={options}
                                    onChange={(value) => setRule(index, { value })}
                                />
                                <button
                                    type="button"
                                    aria-label={t('common.remove')}
                                    onClick={() =>
                                        form.setData(
                                            'rules',
                                            form.data.rules.filter((_, i) => i !== index),
                                        )
                                    }
                                    className="flex size-8 items-center justify-center rounded-md text-text-muted hover:bg-sand-100"
                                >
                                    <X className="size-4" aria-hidden />
                                </button>
                            </div>
                        ))}
                        {form.data.rules.length < 10 && (
                            <button
                                type="button"
                                onClick={() =>
                                    form.setData('rules', [...form.data.rules, { field: 'cgpa', op: 'gte', value: '' }])
                                }
                                className="flex items-center gap-1.5 self-start text-sm font-semibold text-cobalt-700"
                            >
                                <Plus className="size-3.5" aria-hidden />
                                {t('scholarships.addCondition')}
                            </button>
                        )}
                    </div>
                    <p className="text-sm text-text-muted">
                        {form.errors.rules ? (
                            <span className="text-red-700">{form.errors.rules}</span>
                        ) : (
                            t('scholarships.rulesHint')
                        )}
                    </p>
                </fieldset>

                <Field label={t('scholarships.renewal')} error={form.errors.renewal}>
                    {(field) => (
                        <Select<Renewal>
                            id={field.id}
                            value={form.data.renewal}
                            searchable={false}
                            onChange={(renewal) => form.setData('renewal', renewal)}
                            options={renewals.map((r) => ({
                                value: r,
                                label: renewalText(t, { ...form.data, renewal: r }),
                            }))}
                        />
                    )}
                </Field>

                <div className="grid grid-cols-2 gap-3">
                    <Field
                        label={t('scholarships.budgetFor', { year: year.name })}
                        error={form.errors.budget_cap}
                        hint={
                            form.data.kind === 'fixed'
                                ? t('scholarships.oneAward', { amount: amount(form.data.value) })
                                : undefined
                        }
                    >
                        {(field) => (
                            <TextInput
                                id={field.id}
                                type="number"
                                min={0}
                                invalid={field.invalid}
                                aria-describedby={field.describedBy}
                                value={form.data.budget_cap || ''}
                                placeholder="0"
                                onChange={(event) => form.setData('budget_cap', Number(event.target.value))}
                                leading={<span className="text-sm text-text-subtle">XAF</span>}
                            />
                        )}
                    </Field>
                    <Field
                        label={t('scholarships.fundedBy')}
                        hint={t('scholarships.fundedByHint')}
                        error={form.errors.sponsor}
                    >
                        {(field) => (
                            <TextInput
                                id={field.id}
                                invalid={field.invalid}
                                aria-describedby={field.describedBy}
                                value={form.data.sponsor}
                                placeholder={t('scholarships.universityBudget')}
                                onChange={(event) => form.setData('sponsor', event.target.value)}
                            />
                        )}
                    </Field>
                </div>
                {form.errors.academic_year_id && <p className="text-sm text-red-700">{form.errors.academic_year_id}</p>}
                <button type="submit" hidden />
            </form>
        </Drawer>
    );
}

function Check({
    checked,
    onChange,
    children,
}: {
    checked: boolean;
    onChange: (on: boolean) => void;
    children: React.ReactNode;
}) {
    return (
        <label
            className={cn(
                'flex h-9 cursor-pointer items-center gap-2 rounded-md border px-3 text-base',
                checked ? 'border-cobalt-600 bg-cobalt-50 font-semibold text-cobalt-700' : 'border-border bg-bg',
            )}
        >
            <input
                type="checkbox"
                className="size-4 accent-primary"
                checked={checked}
                onChange={(event) => onChange(event.target.checked)}
            />
            {children}
        </label>
    );
}

function RuleValue({ rule, options, onChange }: { rule: Rule; options: SchemeOptions; onChange: (v: string) => void }) {
    const { t } = useTranslation();
    const choices: Partial<Record<RuleField, Array<{ value: string; label: string }>>> = {
        faculty: options.faculties.map((f) => ({ value: String(f.id), label: `${f.name} (${f.code})` })),
        programme: options.programmes.map((p) => ({ value: String(p.id), label: `${p.name} (${p.code})` })),
        category: ['national', 'cemac', 'international'].map((c) => ({
            value: c,
            label: t(`scholarships.categories.${c}` as TranslationKey),
        })),
        gender: ['female', 'male'].map((g) => ({ value: g, label: t(`scholarships.genders.${g}` as TranslationKey) })),
    };
    const list = choices[rule.field];

    if (list) {
        return (
            <Select<string | null>
                aria-label={t('scholarships.value')}
                value={rule.value || null}
                placeholder={t('scholarships.choose')}
                onChange={(value) => onChange(value ?? '')}
                options={list}
            />
        );
    }

    return (
        <TextInput
            aria-label={t('scholarships.value')}
            inputMode="decimal"
            value={rule.value}
            placeholder={rule.field === 'cgpa' ? '3.60' : '300'}
            onChange={(event) => onChange(event.target.value)}
        />
    );
}
