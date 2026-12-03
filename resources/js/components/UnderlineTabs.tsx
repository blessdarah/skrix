import { cn } from '@/lib/cn';

export interface UnderlineTab {
    key: string;
    label: string;
    count?: number;
}

/** Record-page tabs: an underline marks the active one, counts sit in pills. */
export function UnderlineTabs({
    tabs,
    active,
    onChange,
}: {
    tabs: UnderlineTab[];
    active: string;
    onChange: (key: string) => void;
}) {
    return (
        <div role="tablist" className="flex gap-6 overflow-x-auto border-b border-border">
            {tabs.map((tab) => (
                <button
                    key={tab.key}
                    type="button"
                    role="tab"
                    aria-selected={tab.key === active}
                    onClick={() => onChange(tab.key)}
                    className={cn(
                        '-mb-px flex shrink-0 items-center gap-2 border-b-2 pb-2.5 text-md whitespace-nowrap',
                        tab.key === active
                            ? 'border-cobalt-600 font-semibold text-text'
                            : 'border-transparent text-text-muted hover:text-text',
                    )}
                >
                    {tab.label}
                    {tab.count !== undefined && (
                        <span className="flex h-5 min-w-5 items-center justify-center rounded-full bg-sand-100 px-1.5 text-xs font-semibold text-text-muted">
                            {tab.count}
                        </span>
                    )}
                </button>
            ))}
        </div>
    );
}
