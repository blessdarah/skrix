import { Head, router } from '@inertiajs/react';
import { useState } from 'react';
import { CalendarClock, FileSearch } from 'lucide-react';

import { Button } from '@/components/Button';
import { useAmount, useDay } from '@/components/Fees';
import { type Intake, intakeTitle } from '@/components/Intakes';
import { ApplicantLayout } from '@/layouts/ApplicantLayout';
import { useTranslation } from '@/lib/i18n';

export default function Start({ intakes }: { intakes: Intake[] }) {
    const { t, locale } = useTranslation();
    const day = useDay();
    const amount = useAmount();
    const [starting, setStarting] = useState<number | null>(null);

    return (
        <>
            <Head title={t('apply.start.title')} />
            <div className="mx-auto flex max-w-form flex-col gap-6">
                <div className="flex flex-col gap-2">
                    <h1 className="font-display text-2xl font-semibold tracking-tight">{t('apply.start.title')}</h1>
                    <p className="text-md text-text-muted">{t('apply.start.lead')}</p>
                </div>

                {intakes.length === 0 ? (
                    <section className="flex flex-col items-center gap-3 rounded-xl border border-border bg-bg px-6 py-14 text-center">
                        <span className="flex size-12 items-center justify-center rounded-[14px] bg-cobalt-50 text-cobalt-700">
                            <FileSearch className="size-5" aria-hidden />
                        </span>
                        <h2 className="text-lg font-semibold">{t('apply.start.noneTitle')}</h2>
                        <p className="max-w-sm text-base text-text-muted">{t('apply.start.noneLead')}</p>
                    </section>
                ) : (
                    <ul className="flex flex-col gap-3">
                        {intakes.map((intake) => {
                            const count = intake.programmes?.length ?? 0;

                            return (
                                <li
                                    key={intake.id}
                                    className="flex flex-wrap items-center gap-4 rounded-xl border border-border bg-bg p-5"
                                >
                                    <div className="flex min-w-0 grow flex-col gap-1">
                                        <span className="text-md font-semibold">{intakeTitle(intake, locale)}</span>
                                        <span className="text-sm text-text-muted">
                                            {count === 1
                                                ? t('apply.start.oneProgramme')
                                                : t('apply.start.programmes', { count })}{' '}
                                            ·{' '}
                                            {intake.form_fee > 0
                                                ? t('apply.start.fee', { amount: amount(intake.form_fee) })
                                                : t('apply.start.noFee')}
                                        </span>
                                        {intake.closes_on && (
                                            <span className="flex items-center gap-1.5 text-sm font-semibold text-amber-700">
                                                <CalendarClock className="size-3.5" aria-hidden />
                                                {t('apply.start.closes', { date: day(intake.closes_on) })}
                                            </span>
                                        )}
                                    </div>
                                    <Button
                                        variant="primary"
                                        loading={starting === intake.id}
                                        onClick={() =>
                                            router.post(
                                                '/apply/applications',
                                                { admission_intake_id: intake.id },
                                                {
                                                    onStart: () => setStarting(intake.id),
                                                    onFinish: () => setStarting(null),
                                                },
                                            )
                                        }
                                    >
                                        {t('apply.start.action')}
                                    </Button>
                                </li>
                            );
                        })}
                    </ul>
                )}
            </div>
        </>
    );
}

Start.layout = ApplicantLayout;
