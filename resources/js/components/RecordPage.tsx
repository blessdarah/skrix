import type { ReactNode } from 'react';

import { type Crumb, PageHeader } from '@/components/PageHeader';

interface Props {
    title: string;
    crumbs?: Crumb[];
    moduleIcon?: ReactNode;
    meta?: ReactNode;
    actions?: ReactNode;
    tabs?: ReactNode;
    aside?: ReactNode;
    children: ReactNode;
}

/** A single record: header with status and actions, optional tabs, main column and a side column for timeline and facts. */
export function RecordPage({ title, crumbs, moduleIcon, meta, actions, tabs, aside, children }: Props) {
    return (
        <div className="mx-auto flex w-full max-w-page flex-col gap-6">
            <PageHeader title={title} crumbs={crumbs} moduleIcon={moduleIcon} meta={meta} actions={actions} />
            {tabs}
            <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_320px]">
                <div className="flex min-w-0 flex-col gap-6">{children}</div>
                {aside && <aside className="flex flex-col gap-6">{aside}</aside>}
            </div>
        </div>
    );
}

export function Panel({ title, actions, children }: { title?: string; actions?: ReactNode; children: ReactNode }) {
    return (
        <section className="rounded-lg border border-border bg-bg p-5 shadow-raised">
            {(title || actions) && (
                <div className="mb-4 flex items-center justify-between">
                    {title && <h2 className="text-md font-semibold text-text">{title}</h2>}
                    {actions}
                </div>
            )}
            {children}
        </section>
    );
}

export function Facts({ items }: { items: Array<{ label: string; value: ReactNode }> }) {
    return (
        <dl className="grid grid-cols-[auto_1fr] gap-x-6 gap-y-3 text-base">
            {items.map((item) => (
                <div key={item.label} className="contents">
                    <dt className="text-text-muted">{item.label}</dt>
                    <dd className="text-text">{item.value}</dd>
                </div>
            ))}
        </dl>
    );
}
