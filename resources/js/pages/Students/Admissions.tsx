import { Head, router, useForm } from '@inertiajs/react';
import { FilePlus2, FileUser } from 'lucide-react';
import { useState } from 'react';

import { Button } from '@/components/Button';
import { CodePill } from '@/components/Catalogue';
import { Modal } from '@/components/Drawer';
import { useAmount, useDay } from '@/components/Fees';
import { Field, TextInput } from '@/components/Field';
import { type Intake, IntakeStatusBadge, intakeTitle } from '@/components/Intakes';
import { PageHeader } from '@/components/PageHeader';
import { RecordsTable } from '@/components/RecordsTable';
import { Select } from '@/components/Select';
import { StudentsLayout } from '@/layouts/StaffLayout';
import { useTranslation } from '@/lib/i18n';

interface Row extends Intake {
    programme_count: number;
    places: number;
}

interface Year {
    id: number;
    name: string;
}

interface Props {
    intakes: Row[];
    years: Year[];
    current: Year | null;
    today: string;
    canManage: boolean;
}

export default function Admissions({ intakes, years, current, today, canManage }: Props) {
    const { t, locale } = useTranslation();
    const amount = useAmount();
    const day = useDay();
    const [creating, setCreating] = useState(() => canManage && new URLSearchParams(window.location.search).has('new'));
    const crumbs = [{ label: t('staff.studentsPanel.title') }, { label: t('intakes.crumb') }];

    return (
        <>
            <Head title={t('intakes.title')} />
            <div className="mx-auto flex w-full max-w-page flex-col gap-5">
                <PageHeader
                    crumbs={crumbs}
                    moduleIcon={<FileUser className="size-3.5" />}
                    title={t('intakes.title')}
                    lead={t('intakes.lead')}
                    actions={
                        canManage && intakes.length > 0 ? (
                            <Button variant="primary" onClick={() => setCreating(true)}>
                                {t('intakes.open')}
                            </Button>
                        ) : undefined
                    }
                />

                {intakes.length === 0 ? (
                    <section className="flex flex-col items-center gap-5 rounded-xl border border-border bg-bg px-6 py-16 text-center">
                        <span className="flex size-14 items-center justify-center rounded-[16px] bg-cobalt-50 text-cobalt-700">
                            <FilePlus2 className="size-6" aria-hidden />
                        </span>
                        <div className="flex max-w-[460px] flex-col gap-2">
                            <h2 className="text-lg font-semibold">
                                {current ? t('intakes.noIntake', { year: current.name }) : t('intakes.noIntakeAny')}
                            </h2>
                            <p className="text-base text-text-muted">{t('intakes.noIntakeLead')}</p>
                        </div>
                        {canManage && (
                            <Button variant="primary" disabled={years.length === 0} onClick={() => setCreating(true)}>
                                {t('intakes.open')}
                            </Button>
                        )}
                    </section>
                ) : (
                    <RecordsTable
                        rows={intakes}
                        rowKey={(row) => row.id}
                        onRowClick={(row) => router.visit(`/staff/students/intakes/${row.id}`)}
                        summary={
                            intakes.length === 1
                                ? t('intakes.oneIntake')
                                : t('intakes.summary', { count: intakes.length })
                        }
                        columns={[
                            {
                                key: 'intake',
                                header: t('intakes.intake'),
                                cell: (row) => (
                                    <span className="flex flex-col gap-1">
                                        <span className="font-semibold">{intakeTitle(row, locale)}</span>
                                        <CodePill className="self-start">{row.code}</CodePill>
                                    </span>
                                ),
                            },
                            {
                                key: 'programmes',
                                header: t('intakes.programmes'),
                                align: 'end',
                                width: '120px',
                                cell: (row) => <span className="tabular-nums">{row.programme_count}</span>,
                            },
                            {
                                key: 'places',
                                header: t('intakes.places'),
                                align: 'end',
                                width: '110px',
                                cell: (row) => <span className="tabular-nums">{amount(row.places)}</span>,
                            },
                            {
                                key: 'dates',
                                header: t('intakes.dates'),
                                width: '220px',
                                cell: (row) => (
                                    <span className="whitespace-nowrap text-text-muted">
                                        {row.opens_on && row.closes_on
                                            ? `${day(row.opens_on, false)} – ${day(row.closes_on)}`
                                            : '—'}
                                    </span>
                                ),
                            },
                            {
                                key: 'status',
                                header: t('intakes.status'),
                                width: '230px',
                                cell: (row) => <IntakeStatusBadge intake={row} today={today} />,
                            },
                        ]}
                    />
                )}
            </div>
            {creating && <NewIntake years={years} current={current} onClose={() => setCreating(false)} />}
        </>
    );
}

function NewIntake({ years, current, onClose }: { years: Year[]; current: Year | null; onClose: () => void }) {
    const { t } = useTranslation();
    const form = useForm({ academic_year_id: current?.id ?? years[0]?.id ?? null, name: t('intakes.defaultName') });

    return (
        <Modal
            open
            width={480}
            onClose={onClose}
            title={t('intakes.newTitle')}
            subtitle={t('intakes.newLead')}
            actions={
                <>
                    <Button onClick={onClose}>{t('common.cancel')}</Button>
                    <Button
                        variant="primary"
                        loading={form.processing}
                        disabled={!form.data.academic_year_id || !form.data.name.trim()}
                        onClick={() => form.post('/staff/students/intakes')}
                    >
                        {t('intakes.start')}
                    </Button>
                </>
            }
        >
            <div className="flex flex-col gap-4">
                <Field label={t('intakes.year')} error={form.errors.academic_year_id}>
                    {(field) => (
                        <Select
                            id={field.id}
                            value={form.data.academic_year_id}
                            onChange={(id) => form.setData('academic_year_id', id)}
                            options={years.map((year) => ({ value: year.id, label: year.name }))}
                        />
                    )}
                </Field>
                <Field label={t('intakes.name')} hint={t('intakes.nameHint')} error={form.errors.name}>
                    {(field) => (
                        <TextInput
                            id={field.id}
                            aria-describedby={field.describedBy}
                            invalid={field.invalid}
                            maxLength={80}
                            value={form.data.name}
                            onChange={(event) => form.setData('name', event.target.value)}
                        />
                    )}
                </Field>
            </div>
        </Modal>
    );
}

Admissions.layout = StudentsLayout;
