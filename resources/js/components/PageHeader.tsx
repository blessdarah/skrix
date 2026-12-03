import { Link } from '@inertiajs/react';
import { ChevronRight, Ellipsis } from 'lucide-react';
import type { ReactNode } from 'react';

export interface Crumb {
    label: string;
    href?: string;
}

interface Props {
    title: string;
    lead?: ReactNode;
    crumbs?: Crumb[];
    moduleIcon?: ReactNode;
    meta?: ReactNode;
    actions?: ReactNode;
}

export function PageHeader({ title, lead, crumbs = [], moduleIcon, meta, actions }: Props) {
    return (
        <header className="flex flex-wrap items-end justify-between gap-4">
            <div className="flex min-w-0 flex-col gap-1">
                {crumbs.length > 0 && <Breadcrumb crumbs={crumbs} icon={moduleIcon} />}
                {meta}
                <h1 className="font-display text-xl font-semibold tracking-tight text-text">{title}</h1>
                {lead && <p className="text-base text-text-muted">{lead}</p>}
            </div>
            {actions && <div className="flex items-center gap-2">{actions}</div>}
        </header>
    );
}

/** Past four levels the middle crumbs fold into an ellipsis, as the design system specifies. */
export function Breadcrumb({ crumbs, icon }: { crumbs: Crumb[]; icon?: ReactNode }) {
    const visible: Array<Crumb | 'fold'> = crumbs.length > 4 ? [crumbs[0], 'fold', ...crumbs.slice(-2)] : crumbs;

    return (
        <nav aria-label="Breadcrumb">
            <ol className="flex items-center gap-1.5 text-sm">
                {icon && (
                    <li className="flex size-[22px] items-center justify-center rounded-sm bg-sand-100 text-sand-700">
                        {icon}
                    </li>
                )}
                {visible.map((crumb, index) => {
                    const isLast = index === visible.length - 1;

                    return (
                        <li key={index} className="flex items-center gap-1.5">
                            {crumb === 'fold' ? (
                                <Ellipsis className="size-3.5 text-text-subtle" aria-label="…" />
                            ) : isLast || !crumb.href ? (
                                <span
                                    aria-current={isLast ? 'page' : undefined}
                                    className={isLast ? 'font-semibold text-text' : 'text-text-muted'}
                                >
                                    {crumb.label}
                                </span>
                            ) : (
                                <Link href={crumb.href} className="text-text-muted hover:text-text">
                                    {crumb.label}
                                </Link>
                            )}
                            {!isLast && <ChevronRight aria-hidden className="size-3.5 text-sand-400" />}
                        </li>
                    );
                })}
            </ol>
        </nav>
    );
}
