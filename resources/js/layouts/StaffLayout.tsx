import { Link, usePage } from '@inertiajs/react';
import {
    BarChart3,
    Bell,
    BookOpen,
    Building2,
    CircleHelp,
    GraduationCap,
    House,
    Inbox,
    type LucideIcon,
    Settings,
    Users,
    Wallet,
} from 'lucide-react';
import type { ReactNode } from 'react';

import { LanguageToggle } from '@/components/LanguageToggle';
import { ProfileMenu } from '@/components/ProfileMenu';
import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

interface RailItem {
    label: TranslationKey;
    icon: LucideIcon;
    href?: string;
    /** Prefix of the paths that belong to this item, when it isn't href. */
    section?: string;
    module?: string;
}

const zones: Array<{ label: TranslationKey; items: RailItem[] }> = [
    {
        label: 'staff.zones.myWork',
        items: [
            { label: 'staff.nav.home', icon: House, href: '/staff' },
            { label: 'staff.nav.inbox', icon: Inbox, href: '/staff/inbox' },
        ],
    },
    {
        label: 'staff.zones.modules',
        items: [
            {
                label: 'staff.nav.academics',
                icon: BookOpen,
                href: '/staff/academics/structure',
                section: '/staff/academics',
                module: 'academics',
            },
            { label: 'staff.nav.students', icon: GraduationCap, module: 'students' },
            { label: 'staff.nav.money', icon: Wallet, module: 'money' },
            { label: 'staff.nav.campus', icon: Building2, module: 'campus' },
            { label: 'staff.nav.staff', icon: Users, module: 'staff' },
            { label: 'staff.nav.reports', icon: BarChart3, module: 'reports' },
        ],
    },
    { label: 'staff.zones.admin', items: [{ label: 'staff.nav.setup', icon: Settings, href: '/staff/setup' }] },
];

/** The context panel only appears on module pages; Home keeps the full width. */
export function StaffLayout({ children, panel }: { children: ReactNode; panel?: ReactNode }) {
    return (
        <div className="flex min-h-dvh bg-surface">
            <Rail />
            {panel && (
                <aside className="sticky top-0 hidden h-dvh w-64 shrink-0 overflow-y-auto border-r border-border bg-bg md:block">
                    {panel}
                </aside>
            )}
            <main className="min-w-0 grow px-6 py-8 lg:px-10">
                <div className="mb-6 flex justify-end">
                    <LanguageToggle />
                </div>
                {children}
            </main>
        </div>
    );
}

function Rail() {
    const { t } = useTranslation();
    const { url, props } = usePage();
    const path = url.split('?')[0].replace(/\/$/, '');
    const { modules, canSetUp } = props.institution;
    const visible = (item: RailItem) =>
        (!item.module || modules.includes(item.module)) && (item.href !== '/staff/setup' || canSetUp);

    return (
        <nav
            aria-label={t('staff.zones.modules')}
            className="sticky top-0 z-40 flex h-dvh w-[84px] shrink-0 flex-col items-center gap-1 overflow-y-auto bg-sand-950 py-4 text-sand-300"
        >
            <Link
                href="/staff"
                className="mb-3 flex size-10 items-center justify-center rounded-md bg-primary text-white"
                aria-label="Home"
            >
                <GraduationCap className="size-5" />
            </Link>
            {zones
                .map((zone) => ({ ...zone, items: zone.items.filter(visible) }))
                .filter((zone) => zone.items.length > 0)
                .map((zone, index) => (
                    <div
                        key={zone.label}
                        className={cn(
                            'flex w-full flex-col items-center gap-1',
                            index > 0 && 'mt-3 border-t border-white/10 pt-3',
                        )}
                    >
                        <span className="mb-1 text-[10px] font-semibold tracking-caps text-sand-500 uppercase">
                            {t(zone.label)}
                        </span>
                        {zone.items.map((item) => (
                            <RailLink
                                key={item.label}
                                item={item}
                                active={
                                    item.href === path || (item.section !== undefined && path.startsWith(item.section))
                                }
                            />
                        ))}
                    </div>
                ))}
            <div className="mt-auto flex flex-col items-center gap-2 pt-4">
                <RailButton label={t('common.help')} icon={CircleHelp} />
                <RailButton label={t('common.notifications')} icon={Bell} />
                <ProfileMenu placement="right-end" dark />
            </div>
        </nav>
    );
}

function RailLink({ item, active }: { item: RailItem; active: boolean }) {
    const { t } = useTranslation();
    const label = t(item.label);
    const content = (
        <>
            <item.icon className="size-5" aria-hidden />
            <span className="text-[11px] leading-none font-medium">{label}</span>
        </>
    );
    const classes = 'flex w-[68px] flex-col items-center gap-1.5 rounded-md py-2 transition';

    if (!item.href) {
        return (
            <span
                aria-disabled
                title={`${label} · ${t('common.comingSoon')}`}
                className={cn(classes, 'cursor-not-allowed opacity-40')}
            >
                {content}
            </span>
        );
    }

    return (
        <Link
            href={item.href}
            aria-current={active ? 'page' : undefined}
            className={cn(
                classes,
                active ? 'bg-white/10 text-white shadow-nav-active' : 'hover:bg-white/5 hover:text-white',
            )}
        >
            {content}
        </Link>
    );
}

function RailButton({ label, icon: Icon }: { label: string; icon: LucideIcon }) {
    return (
        <button
            type="button"
            aria-label={label}
            title={label}
            className="flex size-9 items-center justify-center rounded-md hover:bg-white/5 hover:text-white"
        >
            <Icon className="size-[18px]" />
        </button>
    );
}

const academicsLinks: Array<{ label: TranslationKey; href: string }> = [
    { label: 'staff.academicsPanel.structure', href: '/staff/academics/structure' },
    { label: 'staff.academicsPanel.calendar', href: '/staff/academics/calendar' },
    { label: 'staff.academicsPanel.courses', href: '/staff/academics/courses' },
    { label: 'staff.academicsPanel.programmes', href: '/staff/academics/programmes' },
    { label: 'staff.academicsPanel.rules', href: '/staff/academics/rules' },
];

export function AcademicsLayout({ children }: { children: ReactNode }) {
    return <StaffLayout panel={<AcademicsPanel />}>{children}</StaffLayout>;
}

function AcademicsPanel() {
    const { t } = useTranslation();
    const path = usePage().url.split('?')[0];

    return (
        <nav aria-label={t('staff.academicsPanel.title')} className="flex flex-col gap-1 p-4">
            <span className="mb-2 px-3 text-xs font-semibold tracking-caps text-text-muted uppercase">
                {t('staff.academicsPanel.title')}
            </span>
            {academicsLinks.map((link) => (
                <Link
                    key={link.href}
                    href={link.href}
                    aria-current={path === link.href ? 'page' : undefined}
                    className={cn(
                        'rounded-md px-3 py-2 text-base',
                        path === link.href
                            ? 'bg-primary-tint font-semibold text-primary'
                            : 'text-text hover:bg-sand-50',
                    )}
                >
                    {t(link.label)}
                </Link>
            ))}
        </nav>
    );
}
