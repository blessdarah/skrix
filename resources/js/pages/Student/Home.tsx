import { Head } from '@inertiajs/react';
import { CalendarCheck } from 'lucide-react';

import { EmptyState } from '@/components/EmptyState';
import { PageHeader } from '@/components/PageHeader';
import { Panel } from '@/components/RecordPage';
import { StudentLayout } from '@/layouts/StudentLayout';
import { useTranslation } from '@/lib/i18n';

export default function Home() {
    const { t } = useTranslation();

    return (
        <>
            <Head title={t('student.home.title')} />
            <div className="flex flex-col gap-6">
                <PageHeader title={t('student.home.title')} lead={t('student.home.lead')} />
                <Panel>
                    <EmptyState icon={<CalendarCheck className="size-6" />} title={t('student.home.empty')}>
                        {t('student.home.emptyHint')}
                    </EmptyState>
                </Panel>
            </div>
        </>
    );
}

Home.layout = StudentLayout;
