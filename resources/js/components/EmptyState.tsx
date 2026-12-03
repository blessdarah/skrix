import type { ReactNode } from 'react';

import { cn } from '@/lib/cn';

interface Props {
    icon?: ReactNode;
    title: string;
    children?: ReactNode;
    action?: ReactNode;
    className?: string;
}

export function EmptyState({ icon, title, children, action, className }: Props) {
    return (
        <div className={cn('flex flex-col items-center gap-2 px-6 py-12 text-center', className)}>
            {icon && (
                <div className="mb-2 flex size-14 items-center justify-center rounded-[16px] bg-sand-100 text-sand-600">
                    {icon}
                </div>
            )}
            <p className="text-md font-semibold text-text">{title}</p>
            {children && <p className="max-w-[340px] text-sm leading-[19px] text-text-muted">{children}</p>}
            {action && <div className="mt-3">{action}</div>}
        </div>
    );
}
