import { Link } from '@inertiajs/react';
import { GraduationCap } from 'lucide-react';
import type { ReactNode } from 'react';

import { Button } from '@/components/Button';
import { LanguageToggle } from '@/components/LanguageToggle';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

const nav: TranslationKey[] = [
    'apply.nav.programmes',
    'apply.nav.howToApply',
    'apply.nav.fees',
    'apply.nav.keyDates',
    'apply.nav.help',
];

export function ApplicantLayout({ children }: { children: ReactNode }) {
    const { t } = useTranslation();

    return (
        <div className="min-h-dvh bg-surface">
            <header className="border-b border-border bg-bg">
                <div className="mx-auto flex h-16 max-w-page items-center gap-8 px-4 md:px-6">
                    <Link href="/apply" className="flex items-center gap-2.5">
                        <span className="flex size-8 items-center justify-center rounded-md bg-primary text-white">
                            <GraduationCap className="size-4" />
                        </span>
                        <span className="flex flex-col leading-tight">
                            <span className="text-base font-semibold text-text">{t('apply.portal')}</span>
                            <span className="text-xs text-text-subtle">2026/27</span>
                        </span>
                    </Link>
                    <nav className="hidden gap-5 lg:flex">
                        {nav.map((key) => (
                            <span
                                key={key}
                                aria-disabled
                                title={t('common.comingSoon')}
                                className="text-base text-text-muted"
                            >
                                {t(key)}
                            </span>
                        ))}
                    </nav>
                    <div className="ml-auto flex items-center gap-3">
                        <LanguageToggle long />
                        <Button size="sm" variant="ghost" disabled>
                            {t('common.signIn')}
                        </Button>
                    </div>
                </div>
            </header>
            <main className="mx-auto max-w-page px-4 py-10 md:px-6">{children}</main>
        </div>
    );
}
