import { Link, router, usePage } from '@inertiajs/react';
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
    const auth = usePage().props.auth;
    const signedIn = auth.user !== null;
    const applicant = auth.roles.some((role) => role.key === 'applicant');

    return (
        <div className="min-h-dvh bg-surface">
            <header className="border-b border-border bg-bg print:hidden">
                <div className="mx-auto flex h-16 max-w-page items-center gap-4 px-4 md:gap-8 md:px-6">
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
                        {nav.map((key) =>
                            key === 'apply.nav.help' && applicant ? (
                                <Link
                                    key={key}
                                    href="/apply/requests"
                                    className="text-base text-text-muted hover:text-text"
                                >
                                    {t(key)}
                                </Link>
                            ) : (
                                <span
                                    key={key}
                                    aria-disabled
                                    title={t('common.comingSoon')}
                                    className="text-base text-text-muted"
                                >
                                    {t(key)}
                                </span>
                            ),
                        )}
                    </nav>
                    <div className="ml-auto flex items-center gap-2 sm:gap-3">
                        <span className="max-sm:hidden">
                            <LanguageToggle long />
                        </span>
                        <span className="sm:hidden">
                            <LanguageToggle />
                        </span>
                        {signedIn ? (
                            <>
                                <Button size="sm" variant="ghost" onClick={() => router.post('/logout')}>
                                    {t('apply.signOut')}
                                </Button>
                                <Button
                                    size="sm"
                                    variant="primary"
                                    href="/apply/applications"
                                    className="max-sm:hidden"
                                >
                                    {t('apply.myApplication')}
                                </Button>
                            </>
                        ) : (
                            <Button size="sm" variant="ghost" href="/login">
                                {t('common.signIn')}
                            </Button>
                        )}
                    </div>
                </div>
            </header>
            <main className="mx-auto max-w-page px-4 py-6 md:px-6 md:py-10">{children}</main>
        </div>
    );
}
