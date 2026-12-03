import { Link, usePage } from '@inertiajs/react';
import {
    Bell,
    BookOpen,
    ClipboardList,
    GraduationCap,
    House,
    type LucideIcon,
    UserRound,
    Wallet,
    Award,
} from 'lucide-react';
import type { ReactNode } from 'react';

import { LanguageToggle } from '@/components/LanguageToggle';
import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

const tabs: Array<{ label: TranslationKey; icon: LucideIcon; href?: string }> = [
    { label: 'student.nav.home', icon: House, href: '/student' },
    { label: 'student.nav.courses', icon: BookOpen },
    { label: 'student.nav.fees', icon: Wallet },
    { label: 'student.nav.results', icon: Award },
    { label: 'student.nav.requests', icon: ClipboardList },
];

/** A top bar on wider screens; on phones the same tabs move to the bottom within thumb reach. */
export function StudentLayout({ children }: { children: ReactNode }) {
    const { t } = useTranslation();
    const { url } = usePage();
    const path = url.split('?')[0].replace(/\/$/, '');

    return (
        <div className="min-h-dvh bg-surface pb-20 md:pb-0">
            <header className="sticky top-0 z-10 border-b border-border bg-bg/90 backdrop-blur">
                <div className="mx-auto flex h-16 max-w-page items-center gap-6 px-4 md:px-6">
                    <Link href="/student" className="flex items-center gap-2.5">
                        <span className="flex size-8 items-center justify-center rounded-md bg-primary text-white">
                            <GraduationCap className="size-4" />
                        </span>
                        <span className="flex flex-col leading-tight">
                            <span className="text-base font-semibold text-text">{t('student.portal')}</span>
                            <span className="text-xs text-text-subtle">2026/27</span>
                        </span>
                    </Link>
                    <nav className="hidden gap-1 md:flex">
                        {tabs.map((tab) => (
                            <TabLink key={tab.label} tab={tab} active={tab.href === path} variant="top" />
                        ))}
                    </nav>
                    <div className="ml-auto flex items-center gap-2">
                        <LanguageToggle />
                        <button
                            type="button"
                            aria-label={t('common.notifications')}
                            className="flex size-9 items-center justify-center rounded-md text-sand-700 hover:bg-sand-100"
                        >
                            <Bell className="size-[18px]" />
                        </button>
                        <span className="flex size-9 items-center justify-center rounded-full bg-sand-100 text-sand-600">
                            <UserRound className="size-4" aria-hidden />
                        </span>
                    </div>
                </div>
            </header>
            <main className="mx-auto max-w-page px-4 py-6 md:px-6 md:py-8">{children}</main>
            <nav className="fixed inset-x-0 bottom-0 z-10 flex border-t border-border bg-bg/95 pb-[env(safe-area-inset-bottom)] backdrop-blur md:hidden">
                {tabs.map((tab) => (
                    <TabLink key={tab.label} tab={tab} active={tab.href === path} variant="bottom" />
                ))}
            </nav>
        </div>
    );
}

function TabLink({ tab, active, variant }: { tab: (typeof tabs)[number]; active: boolean; variant: 'top' | 'bottom' }) {
    const { t } = useTranslation();
    const label = t(tab.label);
    const classes =
        variant === 'top'
            ? cn(
                  'flex h-9 items-center rounded-md px-3 text-base',
                  active ? 'bg-primary-tint font-semibold text-primary' : 'text-text-muted hover:text-text',
              )
            : cn(
                  'flex h-16 flex-1 flex-col items-center justify-center gap-1 text-[11px] font-medium',
                  active ? 'text-primary' : 'text-text-muted',
              );
    const content = (
        <>
            {variant === 'bottom' && <tab.icon className="size-5" aria-hidden />}
            {label}
        </>
    );

    if (!tab.href) {
        return (
            <span aria-disabled title={t('common.comingSoon')} className={cn(classes, 'cursor-not-allowed opacity-40')}>
                {content}
            </span>
        );
    }

    return (
        <Link href={tab.href} aria-current={active ? 'page' : undefined} className={classes}>
            {content}
        </Link>
    );
}
