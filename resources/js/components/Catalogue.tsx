import type { ReactNode } from 'react';

import { cn } from '@/lib/cn';
import { useTranslation } from '@/lib/i18n';

const tones = ['blue', 'sage', 'lilac', 'peach', 'teal', 'rose', 'sun', 'stone'] as const;

const toneClasses: Record<(typeof tones)[number], string> = {
    blue: 'bg-cat-blue-bg text-cat-blue-text',
    sage: 'bg-cat-sage-bg text-cat-sage-text',
    lilac: 'bg-cat-lilac-bg text-cat-lilac-text',
    peach: 'bg-cat-peach-bg text-cat-peach-text',
    teal: 'bg-cat-teal-bg text-cat-teal-text',
    rose: 'bg-cat-rose-bg text-cat-rose-text',
    sun: 'bg-cat-sun-bg text-cat-sun-text',
    stone: 'bg-cat-stone-bg text-cat-stone-text',
};

/** Each department keeps one category colour wherever it appears. */
export function departmentTone(id: number) {
    return toneClasses[tones[id % tones.length]];
}

/** The department's colour as a solid swatch, for dropdown options. */
export function departmentSwatch(id: number) {
    return `var(--color-cat-${tones[id % tones.length]}-text)`;
}

export function DepartmentBadge({ department }: { department: { id: number; name: string } }) {
    return (
        <span
            className={cn(
                'inline-flex h-6 max-w-full items-center truncate rounded-md px-2 text-sm font-medium',
                departmentTone(department.id),
            )}
        >
            {department.name}
        </span>
    );
}

export function CodePill({ children, className }: { children: ReactNode; className?: string }) {
    return (
        <span
            className={cn(
                'inline-flex h-6 items-center rounded-md bg-sand-100 px-2 font-mono text-xs whitespace-nowrap text-text',
                className,
            )}
        >
            {children}
        </span>
    );
}

/** A pill with a leading dot, for states such as Published or With Dean. */
export function DotPill({
    tone,
    children,
}: {
    tone: 'leaf' | 'cobalt' | 'amber' | 'red' | 'sand';
    children: ReactNode;
}) {
    const classes = {
        leaf: 'bg-leaf-50 text-leaf-700 [--dot:var(--color-leaf-500)]',
        cobalt: 'bg-cobalt-50 text-cobalt-700 [--dot:var(--color-cobalt-600)]',
        amber: 'bg-amber-50 text-amber-700 [--dot:var(--color-amber-500)]',
        red: 'bg-red-50 text-red-700 [--dot:var(--color-red-500)]',
        sand: 'bg-sand-100 text-text-muted [--dot:var(--color-sand-500)]',
    }[tone];

    return (
        <span
            className={cn(
                'inline-flex h-6 items-center gap-1.5 rounded-full px-2.5 text-sm font-medium whitespace-nowrap',
                classes,
            )}
        >
            <span className="size-1.5 rounded-full bg-[var(--dot)]" aria-hidden />
            {children}
        </span>
    );
}

export function CurriculumStatus({ status }: { status: string }) {
    const { t } = useTranslation();
    const tone = ({ published: 'cobalt', approved: 'leaf', submitted: 'amber', returned: 'red' } as const)[
        status as 'published'
    ];

    return (
        <DotPill tone={tone ?? 'sand'}>
            {t(`academics.curriculumStatuses.${status}` as 'academics.curriculumStatuses.draft')}
        </DotPill>
    );
}
