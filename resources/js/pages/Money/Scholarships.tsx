import { Head, Link, router, usePage } from '@inertiajs/react';
import { Award, CircleCheck, Lock, Plus, Upload } from 'lucide-react';
import { useState } from 'react';

import { Button } from '@/components/Button';
import { CodePill } from '@/components/Catalogue';
import { Presence } from '@/components/Drawer';
import { type AcademicYear, useAmount } from '@/components/Fees';
import { PageHeader } from '@/components/PageHeader';
import { RecordsTable } from '@/components/RecordsTable';
import {
    KindBadge,
    type Scheme,
    type SchemeDraft,
    SchemeDrawer,
    type SchemeOptions,
    SchemeStatusBadge,
    schemesPath,
    useRuleText,
    useSchemeValue,
} from '@/components/Scholarships';
import { type TranslationKey, useTranslation } from '@/lib/i18n';
import { MoneyLayout } from '@/layouts/StaffLayout';

type Props =
    | { locked: true }
    | ({
          locked?: false;
          years: AcademicYear[];
          year: AcademicYear | null;
          counts: Record<number, number>;
          schemes: Scheme[];
          canEdit: boolean;
      } & SchemeOptions);

export default function Scholarships(props: Props) {
    const { t } = useTranslation();

    return (
        <>
            <Head title={t('scholarships.title')} />
            <div className="mx-auto flex max-w-page flex-col gap-5">
                {props.locked ? <Locked /> : <List {...props} />}
            </div>
        </>
    );
}

function List({ years, year, counts, schemes, canEdit, ...options }: Exclude<Props, { locked: true }>) {
    const { t } = useTranslation();
    const amount = useAmount();
    const value = useSchemeValue();
    const ruleText = useRuleText(options);
    const flash = usePage().flash;
    const [search, setSearch] = useState('');
    const [drawer, setDrawer] = useState<{ preset?: Partial<SchemeDraft> } | null>(null);

    const needle = search.trim().toLowerCase();
    const shown = schemes.filter(
        (s) => !needle || s.name.toLowerCase().includes(needle) || s.code.toLowerCase().includes(needle),
    );
    const budget = schemes.reduce((sum, s) => sum + s.budget_cap, 0);
    const pending = schemes.filter((s) => s.status === 'submitted').length;
    const describe = (scheme: Scheme) =>
        [
            scheme.covers.concat(scheme.covers_penalties ? [t('scholarships.latePenalty')] : []).join(', '),
            ...scheme.rules.slice(0, 2).map(ruleText),
        ].join(' · ');

    return (
        <>
            <PageHeader
                crumbs={[
                    { label: t('staff.moneyPanel.title'), href: '/staff/money/fee-structures' },
                    { label: t('scholarships.crumb') },
                ]}
                moduleIcon={<Award className="size-3.5" />}
                title={t('scholarships.title')}
                actions={
                    canEdit &&
                    year && (
                        <>
                            {schemes.length > 0 && (
                                <Button size="lg" disabled title={t('common.comingSoon')}>
                                    {t('scholarships.awardStudents')}
                                </Button>
                            )}
                            <Button
                                size="lg"
                                variant="primary"
                                icon={<Plus className="size-4" />}
                                onClick={() => setDrawer({})}
                            >
                                {t('scholarships.newScheme')}
                            </Button>
                        </>
                    )
                }
            />

            {flash.status === 'schemeDiscarded' && (
                <p
                    role="status"
                    className="flex items-center gap-2 rounded-md bg-leaf-50 px-4 py-3 text-base text-leaf-700"
                >
                    <CircleCheck className="size-4" aria-hidden />
                    {t('scholarships.discarded')}
                </p>
            )}

            {!year ? (
                <section className="rounded-xl border border-dashed border-sand-300 px-6 py-16 text-center">
                    <p className="text-md font-semibold">{t('money.noYear')}</p>
                    <p className="mt-1 text-base text-text-muted">{t('money.noYearLead')}</p>
                </section>
            ) : schemes.length === 0 && (counts[year.id] ?? 0) === 0 ? (
                <FirstScheme canEdit={canEdit} onCreate={(preset) => setDrawer({ preset })} />
            ) : (
                <RecordsTable
                    rows={shown}
                    rowKey={(row) => row.id}
                    tabs={{
                        active: String(year.id),
                        onChange: (key) => router.get(schemesPath, { year: key }, { preserveScroll: true }),
                        segments: years.slice(0, 3).map((y, index) => ({
                            key: String(y.id),
                            label: y.name,
                            count: counts[y.id] ?? 0,
                            tone: index === 0 ? 'primary' : 'neutral',
                        })),
                    }}
                    search={{ value: search, onChange: setSearch, placeholder: t('scholarships.search') }}
                    onClearFilters={() => setSearch('')}
                    summary={t('scholarships.summary', { count: shown.length, amount: amount(budget) })}
                    footerNote={pending > 0 ? t('scholarships.pendingCount', { count: pending }) : undefined}
                    onRowClick={(row) => router.visit(`${schemesPath}/${row.id}`)}
                    columns={[
                        {
                            key: 'scheme',
                            header: t('scholarships.scheme'),
                            cell: (row) => (
                                <span className="flex min-w-0 flex-col">
                                    <Link
                                        href={`${schemesPath}/${row.id}`}
                                        onClick={(event) => event.stopPropagation()}
                                        className="truncate font-semibold hover:text-primary"
                                    >
                                        {row.name}
                                    </Link>
                                    <span className="flex min-w-0 items-center gap-2 text-sm text-text-muted">
                                        <CodePill className="h-5">{row.code}</CodePill>
                                        <span className="truncate">{describe(row)}</span>
                                    </span>
                                </span>
                            ),
                        },
                        {
                            key: 'type',
                            header: t('scholarships.type'),
                            width: '130px',
                            cell: (row) => <KindBadge kind={row.kind} />,
                        },
                        {
                            key: 'value',
                            header: t('scholarships.value'),
                            width: '120px',
                            align: 'end',
                            cell: (row) => <span className="whitespace-nowrap tabular-nums">{value(row)}</span>,
                        },
                        {
                            key: 'budget',
                            header: t('scholarships.budgetCap'),
                            width: '150px',
                            align: 'end',
                            cell: (row) => <span className="tabular-nums">{amount(row.budget_cap)}</span>,
                        },
                        {
                            key: 'funded',
                            header: t('scholarships.fundedBy'),
                            width: '170px',
                            cell: (row) =>
                                row.sponsor ? (
                                    <span className="flex flex-col">
                                        <span className="truncate">{row.sponsor}</span>
                                        <span className="text-sm text-text-muted">{t('scholarships.sponsorPays')}</span>
                                    </span>
                                ) : (
                                    t('scholarships.university')
                                ),
                        },
                        {
                            key: 'status',
                            header: t('money.status'),
                            width: '120px',
                            cell: (row) => <SchemeStatusBadge status={row.status} />,
                        },
                    ]}
                />
            )}

            <Presence when={drawer && year && { ...drawer, year }}>
                {({ year: y, preset }) => (
                    <SchemeDrawer year={y} preset={preset} options={options} onClose={() => setDrawer(null)} />
                )}
            </Presence>
        </>
    );
}

const templates: Array<{ key: string; tone: string; preset: Partial<SchemeDraft> }> = [
    {
        key: 'merit',
        tone: 'bg-cobalt-50 text-cobalt-700',
        preset: {
            kind: 'full',
            value: 100,
            covers: ['Tuition'],
            rules: [{ field: 'cgpa', op: 'gte', value: '3.6' }],
            renewal: 'while_eligible',
        },
    },
    {
        key: 'staffChild',
        tone: 'bg-cat-lilac-bg text-cat-lilac-text',
        preset: { kind: 'percentage', value: 50, covers: ['Tuition'], renewal: 'yearly' },
    },
    {
        key: 'sponsor',
        tone: 'bg-cat-teal-bg text-cat-teal-text',
        preset: { kind: 'fixed', value: 50000, covers: ['Tuition'], renewal: 'none' },
    },
];

function FirstScheme({ canEdit, onCreate }: { canEdit: boolean; onCreate: (preset?: Partial<SchemeDraft>) => void }) {
    const { t } = useTranslation();

    return (
        <section className="flex flex-col items-center gap-6 rounded-xl border border-dashed border-sand-300 px-6 py-16 text-center">
            <div className="flex items-end gap-3" aria-hidden>
                <span className="flex h-16 w-14 items-center justify-center rounded-md border-[1.5px] border-dashed border-sand-400">
                    <span className="h-0.5 w-6 rounded-full bg-sand-300" />
                </span>
                <span className="flex h-[86px] w-[72px] flex-col items-center justify-center gap-1 rounded-md border-[1.5px] border-dashed border-cobalt-400 bg-cobalt-50 text-cobalt-600">
                    <Award className="size-5" />
                    <span className="text-[9px] font-semibold">−100%</span>
                </span>
                <span className="flex h-16 w-14 items-center justify-center rounded-md border-[1.5px] border-dashed border-sand-400">
                    <span className="h-0.5 w-6 rounded-full bg-sand-300" />
                </span>
            </div>
            <div className="flex max-w-[560px] flex-col gap-2">
                <h2 className="text-xl font-semibold tracking-tight">{t('scholarships.noSchemes')}</h2>
                <p className="text-md text-text-muted">{t('scholarships.noSchemesLead')}</p>
            </div>
            {canEdit && (
                <>
                    <div className="flex flex-wrap justify-center gap-3">
                        <Button
                            size="lg"
                            variant="primary"
                            icon={<Plus className="size-4" />}
                            onClick={() => onCreate()}
                        >
                            {t('scholarships.createFirst')}
                        </Button>
                        <Button size="lg" icon={<Upload className="size-4" />} disabled title={t('common.comingSoon')}>
                            {t('scholarships.importAwards')}
                        </Button>
                    </div>
                    <p className="text-xs font-semibold tracking-caps text-text-muted uppercase">
                        {t('scholarships.orStartFrom')}
                    </p>
                    <div className="grid w-full max-w-[700px] gap-3 text-left md:grid-cols-3">
                        {templates.map((template) => (
                            <button
                                key={template.key}
                                type="button"
                                onClick={() =>
                                    onCreate({
                                        ...template.preset,
                                        name: t(`scholarships.templates.${template.key}.name` as TranslationKey),
                                    })
                                }
                                className="flex flex-col gap-2 rounded-lg border border-border bg-bg p-4 transition hover:border-cobalt-400"
                            >
                                <span className="flex items-center justify-between">
                                    <span className={`rounded-md px-2 py-0.5 text-xs font-semibold ${template.tone}`}>
                                        {t(`scholarships.templates.${template.key}.badge` as TranslationKey)}
                                    </span>
                                    <span className="text-sm font-semibold text-cobalt-700">
                                        {t('scholarships.use')}
                                    </span>
                                </span>
                                <span className="text-md font-semibold">
                                    {t(`scholarships.templates.${template.key}.name` as TranslationKey)}
                                </span>
                                <span className="text-sm text-text-muted">
                                    {t(`scholarships.templates.${template.key}.lead` as TranslationKey)}
                                </span>
                            </button>
                        ))}
                    </div>
                </>
            )}
        </section>
    );
}

const matrix: Array<{ action: TranslationKey; cells: Array<[TranslationKey, 'yes' | 'some' | 'no']> }> = [
    {
        action: 'scholarships.matrix.create',
        cells: [
            ['scholarships.matrix.draftsIt', 'yes'],
            ['scholarships.matrix.viewOnly', 'no'],
            ['scholarships.matrix.approves', 'yes'],
            ['scholarships.matrix.no', 'no'],
        ],
    },
    {
        action: 'scholarships.matrix.nominate',
        cells: [
            ['scholarships.matrix.yes', 'yes'],
            ['scholarships.matrix.ownFaculty', 'yes'],
            ['scholarships.matrix.no', 'no'],
            ['scholarships.matrix.no', 'no'],
        ],
    },
    {
        action: 'scholarships.matrix.approveAwards',
        cells: [
            ['scholarships.matrix.yes', 'yes'],
            ['scholarships.matrix.no', 'no'],
            ['scholarships.matrix.no', 'no'],
            ['scholarships.matrix.no', 'no'],
        ],
    },
    {
        action: 'scholarships.matrix.revoke',
        cells: [
            ['scholarships.matrix.approves', 'yes'],
            ['scholarships.matrix.requests', 'some'],
            ['scholarships.matrix.no', 'no'],
            ['scholarships.matrix.no', 'no'],
        ],
    },
    {
        action: 'scholarships.matrix.see',
        cells: [
            ['scholarships.matrix.all', 'yes'],
            ['scholarships.matrix.ownFaculty', 'yes'],
            ['scholarships.matrix.all', 'yes'],
            ['scholarships.matrix.no', 'no'],
        ],
    },
];

const cellTones = { yes: 'text-leaf-700', some: 'text-amber-700', no: 'text-text-muted' };

function Locked() {
    const { t } = useTranslation();

    return (
        <>
            <PageHeader
                crumbs={[{ label: t('staff.moneyPanel.title') }, { label: t('scholarships.crumb') }]}
                moduleIcon={<Award className="size-3.5" />}
                title={t('scholarships.title')}
            />
            <section className="flex flex-col items-center gap-6 rounded-xl border border-border bg-bg px-6 py-16 text-center">
                <span className="flex size-14 items-center justify-center rounded-[16px] bg-sand-100 text-sand-700">
                    <Lock className="size-5" aria-hidden />
                </span>
                <div className="flex max-w-[560px] flex-col gap-2">
                    <h2 className="text-xl font-semibold tracking-tight">{t('scholarships.noAccess')}</h2>
                    <p className="text-md text-text-muted">{t('scholarships.noAccessLead')}</p>
                </div>
                <Button href="/staff">{t('scholarships.backHome')}</Button>
                <div className="w-full max-w-[720px] overflow-x-auto rounded-xl border border-border text-left">
                    <table className="w-full text-base">
                        <thead>
                            <tr className="border-b border-border text-xs font-semibold tracking-caps text-text-muted uppercase">
                                <th className="px-4 py-3 font-semibold">{t('scholarships.matrix.whoCan')}</th>
                                {(['bursar', 'dean', 'vc', 'lecturer'] as const).map((role) => (
                                    <th key={role} className="px-4 py-3 font-semibold">
                                        {t(`scholarships.matrix.roles.${role}`)}
                                    </th>
                                ))}
                            </tr>
                        </thead>
                        <tbody>
                            {matrix.map((row) => (
                                <tr key={row.action} className="border-b border-sand-100 last:border-b-0">
                                    <td className="px-4 py-3">{t(row.action)}</td>
                                    {row.cells.map(([label, tone], index) => (
                                        <td key={index} className={`px-4 py-3 ${cellTones[tone]}`}>
                                            {t(label)}
                                        </td>
                                    ))}
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            </section>
        </>
    );
}

Scholarships.layout = MoneyLayout;
