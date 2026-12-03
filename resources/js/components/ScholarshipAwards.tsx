import { type ReactNode } from 'react';

import { Avatar } from '@/components/Avatar';
import { useAmount } from '@/components/Fees';
import { cn } from '@/lib/cn';
import { useTranslation } from '@/lib/i18n';

export type Category = 'national' | 'cemac' | 'international';
export type AwardStatus = 'nominated' | 'approved' | 'returned' | 'revoked';

export interface Budget {
    cap: number;
    used: number;
    left: number;
}

export interface Candidate {
    user_id: number;
    name: string;
    invoice_id: number;
    invoice: string;
    programme: string | null;
    level: number | null;
    category: Category;
    amount: number;
    partial: boolean;
    award: AwardStatus | null;
    other_awards: string[];
    unchecked: string[];
}

export interface AwardRow {
    id: number;
    user_id: number;
    name: string;
    nomination_id: number | null;
    invoice: string;
    programme: string | null;
    level: number | null;
    category: Category;
    amount: number;
    status: AwardStatus;
    approved_at: string | null;
    revoked_at: string | null;
    revoke_reason: string | null;
}

/** What the scheme has left to award this year, with how much is spent. */
export function BudgetCard({ budget, spending = 0 }: { budget: Budget; spending?: number }) {
    const { t } = useTranslation();
    const amount = useAmount();
    if (budget.cap === 0) return null;
    const used = Math.min(100, (budget.used / budget.cap) * 100);
    const asked = Math.min(100 - used, (spending / budget.cap) * 100);
    const over = spending > budget.left;

    return (
        <div className="flex min-w-[270px] items-center gap-5 rounded-xl border border-border bg-bg px-4 py-3 shadow-raised">
            <span className="flex flex-col">
                <span className="text-sm text-text-muted">{t('awards.budgetLeft')}</span>
                <span className="text-md font-semibold whitespace-nowrap tabular-nums">{amount(budget.left)} XAF</span>
            </span>
            <span className="flex h-1.5 w-28 overflow-hidden rounded-full bg-sand-100" aria-hidden>
                <span className="bg-cobalt-600" style={{ width: `${used}%` }} />
                <span className={over ? 'bg-red-600' : 'bg-cobalt-300'} style={{ width: `${asked}%` }} />
            </span>
        </div>
    );
}

export function StudentCell({
    name,
    programme,
    category,
}: {
    name: string;
    programme: string | null;
    category: Category;
}) {
    const { t } = useTranslation();

    return (
        <span className="flex items-center gap-3">
            <Avatar name={name} size={30} />
            <span className="flex min-w-0 flex-col">
                <span className="font-semibold">{name}</span>
                <span className="truncate text-sm text-text-muted">
                    {[programme, t(`scholarships.categories.${category}`)].filter(Boolean).join(' · ')}
                </span>
            </span>
        </span>
    );
}

const tones: Record<AwardStatus, string> = {
    nominated: 'bg-amber-50 text-amber-700',
    approved: 'bg-leaf-50 text-leaf-700',
    returned: 'bg-sand-100 text-text-muted',
    revoked: 'bg-red-50 text-red-700',
};

export function AwardStatusBadge({ status }: { status: AwardStatus }) {
    const { t } = useTranslation();

    return (
        <span
            className={cn(
                'inline-flex items-center gap-1.5 rounded-md px-2 py-0.5 text-sm font-medium whitespace-nowrap',
                tones[status],
            )}
        >
            <span aria-hidden className="size-1.5 rounded-full bg-current" />
            {t(`awards.status.${status}`)}
        </span>
    );
}

export function Callout({
    tone = 'info',
    title,
    children,
    action,
}: {
    tone?: 'info' | 'warning';
    title: string;
    children?: ReactNode;
    action?: ReactNode;
}) {
    return (
        <section
            role="status"
            className={cn(
                'flex items-start gap-3 rounded-xl border px-4 py-3.5',
                tone === 'info' ? 'border-cobalt-600/20 bg-cobalt-50' : 'border-amber-500/30 bg-amber-50',
            )}
        >
            <span
                aria-hidden
                className={cn(
                    'flex size-8 shrink-0 items-center justify-center rounded-full font-semibold text-white',
                    tone === 'info' ? 'bg-cobalt-600' : 'bg-amber-500',
                )}
            >
                {tone === 'info' ? 'i' : '!'}
            </span>
            <div className="flex flex-1 flex-col gap-0.5 text-base">
                <p className={cn('text-md font-semibold', tone === 'info' ? 'text-cobalt-700' : 'text-amber-700')}>
                    {title}
                </p>
                {children && <p>{children}</p>}
            </div>
            {action}
        </section>
    );
}
