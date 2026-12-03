import { Head, usePage } from '@inertiajs/react';
import { CircleCheck, Inbox, Settings } from 'lucide-react';

import { Button } from '@/components/Button';
import { EmptyState } from '@/components/EmptyState';
import { PageHeader } from '@/components/PageHeader';
import { Panel } from '@/components/RecordPage';
import { StaffLayout } from '@/layouts/StaffLayout';
import { useTranslation } from '@/lib/i18n';

export default function Home() {
    const { t } = useTranslation();
    const { props, flash } = usePage();
    const { institution } = props;

    return (
        <>
            <Head title={t('staff.nav.home')} />
            <div className="mx-auto flex max-w-page flex-col gap-6">
                <PageHeader title={t('staff.home.title')} lead={t('staff.home.lead')} />

                {flash.status === 'setupComplete' && (
                    <p
                        role="status"
                        className="flex items-center gap-2 rounded-md bg-leaf-50 px-4 py-3 text-base text-leaf-700"
                    >
                        <CircleCheck className="size-4" aria-hidden />
                        {t('staff.home.setupDone')}
                    </p>
                )}

                {!institution.setupComplete && institution.canSetUp && (
                    <section className="flex flex-wrap items-center gap-4 rounded-lg border border-cobalt-200 bg-cobalt-50 p-5">
                        <span className="flex size-10 items-center justify-center rounded-md bg-primary text-white">
                            <Settings className="size-5" aria-hidden />
                        </span>
                        <div className="flex min-w-0 grow flex-col">
                            <h2 className="text-md font-semibold text-text">
                                {t('staff.home.setupTitle', { name: institution.name || institution.shortName })}
                            </h2>
                            <p className="text-base text-text-muted">{t('staff.home.setupLead')}</p>
                        </div>
                        <Button variant="primary" href="/staff/setup">
                            {t('staff.home.setupAction')}
                        </Button>
                    </section>
                )}

                <Panel title={t('staff.home.waiting')}>
                    <EmptyState icon={<Inbox className="size-6" />} title={t('staff.home.nothingWaiting')}>
                        {t('staff.home.nothingWaitingHint')}
                    </EmptyState>
                </Panel>
            </div>
        </>
    );
}

Home.layout = StaffLayout;
