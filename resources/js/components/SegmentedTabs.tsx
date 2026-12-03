import { Link } from '@inertiajs/react';

import { cn } from '@/lib/cn';

export interface Segment {
    key: string;
    label: string;
    count?: number;
    tone?: 'primary' | 'danger' | 'neutral';
    href?: string;
}

interface Props {
    segments: Segment[];
    active: string;
    onChange?: (key: string) => void;
    size?: 'sm' | 'md';
    label?: string;
}

const countTones = {
    primary: 'bg-cobalt-50 text-cobalt-700 shadow-[inset_0_0_0_1px_#3451D124]',
    danger: 'bg-red-50 text-red-700 shadow-[inset_0_0_0_1px_#D63A332E]',
    neutral: 'bg-sand-100 text-text-muted shadow-[inset_0_0_0_1px_#18181B0A]',
};

export function SegmentedTabs({ segments, active, onChange, size = 'md', label }: Props) {
    return (
        <div
            role="tablist"
            aria-label={label}
            className="flex w-fit gap-0.5 rounded-[12px] bg-sand-100 p-[3px] shadow-track"
        >
            {segments.map((segment) => {
                const isActive = segment.key === active;
                const classes = cn(
                    'flex items-center gap-2 rounded-[9px] text-sm transition',
                    size === 'md' ? 'h-[34px] px-3' : 'h-[30px] px-3.5',
                    isActive ? 'bg-bg font-semibold text-text shadow-thumb' : 'text-text-muted hover:text-text',
                );
                const content = (
                    <>
                        {segment.label}
                        {segment.count !== undefined && (
                            <span
                                className={cn(
                                    'flex h-5 min-w-5 items-center justify-center rounded-full px-[7px] text-xs font-semibold',
                                    countTones[segment.tone ?? (isActive ? 'primary' : 'neutral')],
                                )}
                            >
                                {segment.count.toLocaleString()}
                            </span>
                        )}
                    </>
                );

                if (segment.href) {
                    return (
                        <Link
                            key={segment.key}
                            href={segment.href}
                            role="tab"
                            aria-selected={isActive}
                            className={classes}
                        >
                            {content}
                        </Link>
                    );
                }

                return (
                    <button
                        key={segment.key}
                        type="button"
                        role="tab"
                        aria-selected={isActive}
                        className={classes}
                        onClick={() => onChange?.(segment.key)}
                    >
                        {content}
                    </button>
                );
            })}
        </div>
    );
}
