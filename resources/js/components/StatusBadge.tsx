import type { ReactNode } from 'react';

import { cn } from '@/lib/cn';
import { useTranslation } from '@/lib/i18n';

export type Status = 'draft' | 'submitted' | 'returned' | 'approved' | 'published' | 'blocked';

const statusStyles: Record<Status, { pill: string; dot: string }> = {
    draft: {
        pill: 'border border-dashed border-sand-400 bg-bg text-status-draft',
        dot: 'rounded-full border-[1.5px] border-status-draft',
    },
    submitted: { pill: 'bg-cobalt-50 text-status-submitted', dot: 'rounded-full bg-status-submitted' },
    returned: { pill: 'bg-amber-50 text-status-returned', dot: 'rounded-[2px] bg-amber-500' },
    approved: { pill: 'bg-leaf-50 text-status-approved', dot: 'rounded-full bg-leaf-700' },
    published: { pill: 'bg-status-published text-white', dot: 'rounded-full bg-white' },
    blocked: { pill: 'bg-red-50 text-status-blocked', dot: 'rotate-45 bg-red-600' },
};

/** A workflow state, always shown as a word plus a shaped dot, never colour alone. */
export function StatusBadge({ status, label }: { status: Status; label?: string }) {
    const { t } = useTranslation();
    const style = statusStyles[status];

    return (
        <span
            className={cn(
                'inline-flex items-center gap-1.5 rounded-full px-[11px] py-1 text-xs font-semibold whitespace-nowrap',
                style.pill,
            )}
        >
            <span aria-hidden className={cn('size-[7px] shrink-0', style.dot)} />
            {label ?? t(`status.${status}`)}
        </span>
    );
}

export type Tone = 'success' | 'warning' | 'danger' | 'info' | 'neutral';

const toneStyles: Record<Tone, { pill: string; dot: string }> = {
    success: { pill: 'bg-leaf-50 text-leaf-700', dot: 'rounded-full bg-leaf-500' },
    warning: { pill: 'bg-amber-50 text-amber-700', dot: 'rounded-[1px] bg-amber-500' },
    danger: { pill: 'bg-red-50 text-red-700', dot: 'rotate-45 bg-red-600' },
    info: { pill: 'bg-cobalt-50 text-cobalt-700', dot: 'rounded-full bg-cobalt-600' },
    neutral: { pill: 'bg-sand-100 text-text-muted', dot: 'rounded-full border-[1.5px] border-sand-600' },
};

/** A descriptive state such as "Good standing" or "On hold · fees". */
export function ToneBadge({ tone, children }: { tone: Tone; children: ReactNode }) {
    const style = toneStyles[tone];

    return (
        <span
            className={cn(
                'inline-flex items-center gap-1.5 rounded-full px-2.5 py-[3px] text-xs font-semibold whitespace-nowrap',
                style.pill,
            )}
        >
            <span aria-hidden className={cn('size-1.5 shrink-0', style.dot)} />
            {children}
        </span>
    );
}
