import { Head } from '@inertiajs/react';
import { Inbox } from 'lucide-react';

import { EmptyState } from '@/components/EmptyState';
import { PageHeader } from '@/components/PageHeader';
import { Panel } from '@/components/RecordPage';
import { StaffLayout } from '@/layouts/StaffLayout';
import { useTranslation } from '@/lib/i18n';

export default function Home() {
    const { t } = useTranslation();

    return (
        <>
            <Head title={t('staff.nav.home')} />
            <div className="mx-auto flex max-w-page flex-col gap-6">
                <PageHeader title={t('staff.home.title')} lead={t('staff.home.lead')} />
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
