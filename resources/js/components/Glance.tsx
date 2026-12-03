import { BarChart3, ChevronDown } from 'lucide-react';
import { useState } from 'react';

import { cn } from '@/lib/cn';
import { useTranslation } from '@/lib/i18n';

/** The collapsed "at a glance" strip at the top of a list, opening to a few figures. */
export function Glance({
    title,
    lead,
    stats,
}: {
    title: string;
    lead: string;
    stats: Array<{ label: string; value: string | number }>;
}) {
    const { t } = useTranslation();
    const [open, setOpen] = useState(false);

    return (
        <section className="rounded-lg border border-border bg-bg">
            <button
                type="button"
                onClick={() => setOpen(!open)}
                aria-expanded={open}
                className="flex h-14 w-full items-center gap-3 px-4 text-left"
            >
                <span className="flex size-8 items-center justify-center rounded-md bg-cobalt-50 text-cobalt-600">
                    <BarChart3 className="size-4" aria-hidden />
                </span>
                <span className="text-base font-semibold">{title}</span>
                <span className="hidden truncate text-sm text-text-muted sm:inline">{lead}</span>
                <span className="ml-auto flex items-center gap-1 text-sm font-semibold text-cobalt-700">
                    {open ? t('common.hide') : t('common.show')}
                    <ChevronDown className={cn('size-4 transition', open && 'rotate-180')} aria-hidden />
                </span>
            </button>
            {open && (
                <dl className="grid grid-cols-2 gap-px border-t border-border bg-border sm:grid-cols-4">
                    {stats.map((stat) => (
                        <div key={stat.label} className="bg-bg px-4 py-3">
                            <dt className="text-sm text-text-muted">{stat.label}</dt>
                            <dd className="mt-1 text-xl font-semibold tabular-nums">{stat.value}</dd>
                        </div>
                    ))}
                </dl>
            )}
        </section>
    );
}
