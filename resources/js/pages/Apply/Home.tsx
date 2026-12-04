import { Head } from '@inertiajs/react';
import { Check } from 'lucide-react';

import { Button } from '@/components/Button';
import { Panel } from '@/components/RecordPage';
import { ApplicantLayout } from '@/layouts/ApplicantLayout';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

const needs: TranslationKey[] = [
    'apply.home.needSlips',
    'apply.home.needBirth',
    'apply.home.needId',
    'apply.home.needPhoto',
    'apply.home.needFee',
];

export default function Home() {
    const { t } = useTranslation();

    return (
        <>
            <Head title={t('apply.home.title')} />
            <div className="grid items-start gap-8 lg:grid-cols-[minmax(0,1fr)_380px]">
                <div className="flex flex-col gap-5 pt-6">
                    <h1 className="font-display text-2xl font-semibold tracking-tight text-text">
                        {t('apply.home.title')}
                    </h1>
                    <p className="max-w-[560px] text-md text-text-muted">{t('apply.home.lead')}</p>
                    <div>
                        <Button variant="primary" size="lg" href="/apply/applications">
                            {t('apply.home.start')}
                        </Button>
                    </div>
                </div>
                <Panel title={t('apply.home.needTitle')}>
                    <ul className="flex flex-col gap-3">
                        {needs.map((key) => (
                            <li key={key} className="flex gap-2.5 text-base text-text">
                                <Check className="mt-0.5 size-4 shrink-0 text-success" aria-hidden />
                                {t(key)}
                            </li>
                        ))}
                    </ul>
                    <p className="mt-4 text-sm text-text-subtle">{t('apply.home.needFiles')}</p>
                </Panel>
            </div>
        </>
    );
}

Home.layout = ApplicantLayout;
