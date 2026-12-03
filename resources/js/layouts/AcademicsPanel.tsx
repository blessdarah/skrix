import { Link, usePage } from '@inertiajs/react';
import {
    BookMarked,
    CalendarDays,
    ChevronDown,
    ChevronsUpDown,
    ClipboardCheck,
    Clock,
    LayoutGrid,
    type LucideIcon,
    Network,
    Plus,
    Search,
    Settings,
    Shapes,
    Users,
} from 'lucide-react';
import { type ReactNode, useState } from 'react';

import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';
import type { AcademicsPanelProps } from '@/types/inertia';

interface Item {
    label: TranslationKey;
    icon: LucideIcon;
    href?: string;
    /** Other paths that belong to this item, such as a record under a list. */
    match?: string[];
    count?: number;
}

export function AcademicsPanel() {
    const { t } = useTranslation();
    const { url, props } = usePage();
    const path = url.split('?')[0].replace(/\/$/, '');
    const panel = props.academics as AcademicsPanelProps | undefined;
    const [query, setQuery] = useState('');

    const groups: Array<{ label: TranslationKey; items: Item[]; collapsed?: boolean; dot?: number }> = [
        {
            label: 'staff.academicsPanel.structure',
            items: [
                {
                    label: 'staff.academicsPanel.facultiesDepts',
                    icon: Network,
                    href: '/staff/academics/structure',
                    count: panel?.counts.departments,
                },
                {
                    label: 'staff.academicsPanel.programmes',
                    icon: Shapes,
                    href: '/staff/academics/programmes',
                    match: ['/staff/academics/curricula'],
                    count: panel?.counts.programmes,
                },
                {
                    label: 'staff.academicsPanel.courses',
                    icon: BookMarked,
                    href: '/staff/academics/courses',
                    match: ['/staff/academics/course-imports'],
                    count: panel?.counts.courses,
                },
            ],
        },
        {
            label: 'staff.academicsPanel.teaching',
            items: [
                { label: 'staff.academicsPanel.offerings', icon: Users },
                { label: 'staff.academicsPanel.timetable', icon: Clock },
                { label: 'staff.academicsPanel.results', icon: ClipboardCheck },
            ],
        },
        {
            label: 'staff.academicsPanel.calendarGroup',
            dot: panel?.openWindows,
            items: [
                {
                    label: 'staff.academicsPanel.calendar',
                    icon: CalendarDays,
                    href: '/staff/academics/calendar',
                    count: panel?.openWindows || undefined,
                },
            ],
        },
    ];

    const matches = (item: Item) => t(item.label).toLowerCase().includes(query.trim().toLowerCase());
    const isActive = (item: Item) =>
        item.href !== undefined &&
        [item.href, ...(item.match ?? [])].some((prefix) => path === prefix || path.startsWith(`${prefix}/`));

    return (
        <nav aria-label={t('staff.academicsPanel.title')} className="flex min-h-full flex-col px-3 pt-[18px] pb-3.5">
            <div className="mb-3 flex items-center justify-between px-1">
                <h2 className="text-xl font-semibold tracking-tight">{t('staff.academicsPanel.title')}</h2>
                <Link
                    href="/staff/academics/courses?new=1"
                    aria-label={t('academics.addCourse')}
                    className="flex size-8 items-center justify-center rounded-md text-text-muted hover:bg-white hover:text-text"
                >
                    <Plus className="size-4" />
                </Link>
            </div>

            <div className="mb-2 flex h-[34px] items-center gap-2 rounded-md border border-border bg-bg px-2.5 text-sm">
                <span className="size-2 shrink-0 rounded-[2px] bg-cat-blue-text" aria-hidden />
                <span className="text-text-subtle">{t('staff.academicsPanel.scope')}</span>
                <span className="min-w-0 grow truncate font-semibold">
                    {panel?.scope ?? t('staff.academicsPanel.wholeUniversity')}
                </span>
                <ChevronsUpDown className="size-3.5 shrink-0 text-text-subtle" aria-hidden />
            </div>

            <label className="mb-3 flex h-[34px] items-center gap-2 rounded-md bg-sand-100 px-2.5 text-sm shadow-well">
                <Search className="size-3.5 shrink-0 text-text-subtle" aria-hidden />
                <input
                    type="search"
                    value={query}
                    onChange={(e) => setQuery(e.target.value)}
                    placeholder={t('staff.academicsPanel.find')}
                    className="min-w-0 grow bg-transparent outline-none placeholder:text-text-subtle"
                />
            </label>

            {!query && <PanelItem item={{ label: 'staff.academicsPanel.overview', icon: LayoutGrid }} active={false} />}

            {groups.map((group) => {
                const items = group.items.filter(matches);
                return items.length > 0 ? (
                    <PanelGroup key={group.label} label={group.label} dot={group.dot}>
                        {items.map((item) => (
                            <PanelItem key={item.label} item={item} active={isActive(item)} />
                        ))}
                    </PanelGroup>
                ) : null;
            })}

            <div className="grow" />

            {panel?.semester && (
                <div className="mt-4 rounded-md border border-sun-300 bg-sun-50 px-3 py-2.5">
                    <div className="flex items-baseline justify-between text-sm">
                        <span className="font-semibold">
                            {t('staff.academicsPanel.semesterWeek', {
                                name: panel.semester.name,
                                week: panel.semester.week,
                            })}
                        </span>
                        <span className="text-xs text-text-muted">
                            {t('staff.academicsPanel.ofWeeks', { weeks: panel.semester.weeks })}
                        </span>
                    </div>
                    <div className="mt-2 h-1.5 overflow-hidden rounded-full bg-[#8A5A061F]">
                        <div
                            className="h-full rounded-full bg-sun-400"
                            style={{
                                width: `${Math.min(100, (panel.semester.week / panel.semester.weeks) * 100)}%`,
                            }}
                        />
                    </div>
                </div>
            )}

            <div className="mt-2">
                <PanelItem
                    item={{ label: 'staff.academicsPanel.settings', icon: Settings, href: '/staff/academics/rules' }}
                    active={path.startsWith('/staff/academics/rules')}
                />
            </div>
        </nav>
    );
}

function PanelGroup({ label, dot, children }: { label: TranslationKey; dot?: number; children: ReactNode }) {
    const { t } = useTranslation();
    const [open, setOpen] = useState(true);

    return (
        <div className="mt-3">
            <button
                type="button"
                onClick={() => setOpen(!open)}
                aria-expanded={open}
                className="flex h-7 w-full items-center gap-1.5 px-2.5 text-[11px] font-semibold tracking-caps text-text-subtle uppercase hover:text-text"
            >
                <ChevronDown className={cn('size-3 transition', !open && '-rotate-90')} aria-hidden />
                <span className="grow text-left">{t(label)}</span>
                {!open && dot ? <span className="size-1.5 rounded-full bg-sun-500" aria-hidden /> : null}
            </button>
            {open && <div className="flex flex-col gap-0.5">{children}</div>}
        </div>
    );
}

function PanelItem({ item, active }: { item: Item; active: boolean }) {
    const { t } = useTranslation();
    const label = t(item.label);
    const content = (
        <>
            <item.icon className={cn('size-4 shrink-0', active ? 'text-cobalt-600' : 'text-text-muted')} aria-hidden />
            <span className={cn('grow truncate', active && 'font-semibold')}>{label}</span>
            {item.count !== undefined && <span className="text-xs text-text-subtle">{item.count}</span>}
        </>
    );
    const classes = 'flex h-[38px] items-center gap-2.5 rounded-md px-2.5 text-base';

    if (!item.href) {
        return (
            <span
                aria-disabled
                title={`${label} · ${t('common.comingSoon')}`}
                className={cn(classes, 'cursor-not-allowed text-text-subtle')}
            >
                {content}
            </span>
        );
    }

    return (
        <Link
            href={item.href}
            aria-current={active ? 'page' : undefined}
            className={cn(classes, active ? 'bg-white shadow-nav-active' : 'text-text hover:bg-white/70')}
        >
            {content}
        </Link>
    );
}
