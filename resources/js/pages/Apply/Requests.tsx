import { Head, Link } from '@inertiajs/react';
import { ChevronRight, LifeBuoy, MessageSquare, Plus } from 'lucide-react';

import { Card } from '@/components/ApplicationStatus';
import { Button } from '@/components/Button';
import { CodePill } from '@/components/Catalogue';
import { EmptyState } from '@/components/EmptyState';
import { useDay } from '@/components/Fees';
import {
    changeOf,
    type HelpRequest,
    HelpStatusPill,
    kindIcons,
    type Message,
    useRequestTitle,
} from '@/components/HelpRequests';
import { ApplicantLayout } from '@/layouts/ApplicantLayout';
import { useTranslation } from '@/lib/i18n';

interface Summary extends HelpRequest {
    last: Message | null;
}

interface Props {
    requests: Summary[];
    canAsk: boolean;
}

export default function Requests({ requests, canAsk }: Props) {
    const { t } = useTranslation();
    const day = useDay();
    const title = useRequestTitle();
    const open = requests.filter((r) => r.status !== 'resolved');
    const resolved = requests.filter((r) => r.status === 'resolved');

    const row = (request: Summary) => {
        const Icon = kindIcons[request.kind];
        const change = changeOf(request);

        return (
            <li key={request.id}>
                <Link
                    href={`/apply/requests/${request.id}`}
                    className="flex items-start gap-3 px-4 py-3.5 hover:bg-surface md:px-5"
                >
                    <span className="mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-md bg-cobalt-50 text-cobalt-700">
                        <Icon className="size-4" aria-hidden />
                    </span>
                    <span className="flex min-w-0 grow flex-col gap-1">
                        <span className="flex flex-wrap items-center gap-2">
                            <span className="font-semibold">{title(request)}</span>
                            {change && <span className="text-sm text-text-muted">{change}</span>}
                        </span>
                        {request.last?.from_staff && request.status !== 'resolved' && (
                            <span className="line-clamp-1 text-sm text-text-muted">
                                {request.last.author}: “{request.last.body}”
                            </span>
                        )}
                        <span className="flex flex-wrap items-center gap-2 text-xs text-text-subtle">
                            {request.number && <CodePill>{request.number}</CodePill>}
                            {request.status === 'needs_info' && request.info_due_on ? (
                                <span className="font-semibold text-amber-700">
                                    {t('help.replyBy', { date: day(request.info_due_on, false) })}
                                </span>
                            ) : (
                                <span>{day(request.resolved_at ?? request.created_at, false)}</span>
                            )}
                        </span>
                    </span>
                    <HelpStatusPill status={request.status} />
                    <ChevronRight className="mt-1 size-4 shrink-0 text-text-subtle" aria-hidden />
                </Link>
            </li>
        );
    };

    const group = (label: string, list: Summary[]) =>
        list.length > 0 && (
            <section className="flex flex-col gap-2">
                <h2 className="flex items-center gap-2 text-xs font-semibold tracking-wide text-text-subtle uppercase">
                    {label}
                    <span className="rounded-full bg-sand-100 px-1.5 text-text-muted">{list.length}</span>
                </h2>
                <ul className="divide-y divide-border overflow-hidden rounded-xl border border-border bg-bg">
                    {list.map(row)}
                </ul>
            </section>
        );

    return (
        <>
            <Head title={t('help.title')} />
            <div className="mx-auto flex max-w-page flex-col gap-6">
                <header className="flex flex-col gap-1.5">
                    <h1 className="font-display text-2xl font-semibold tracking-tight">{t('help.title')}</h1>
                    <p className="text-base text-text-muted">{t('help.lead')}</p>
                </header>
                <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_360px]">
                    <div className="flex flex-col gap-6">
                        {requests.length === 0 ? (
                            <EmptyState icon={<MessageSquare className="size-6" />} title={t('help.none')}>
                                {t('help.noneLead')}
                            </EmptyState>
                        ) : (
                            <>
                                {group(t('help.open'), open)}
                                {group(t('help.resolved'), resolved)}
                            </>
                        )}
                    </div>
                    <aside className="flex flex-col gap-4">
                        <Card>
                            <span className="flex items-center gap-3">
                                <span className="flex size-9 items-center justify-center rounded-md bg-cobalt-50 text-cobalt-700">
                                    <LifeBuoy className="size-4" aria-hidden />
                                </span>
                                <span className="text-lg font-semibold">{t('help.talk')}</span>
                            </span>
                            <p className="text-base text-text-muted">{t('help.talkLead')}</p>
                            {canAsk ? (
                                <Button variant="primary" href="/apply/requests/create">
                                    <Plus className="size-4" aria-hidden />
                                    {t('help.ask')}
                                </Button>
                            ) : (
                                <p className="rounded-md bg-surface px-3 py-2 text-sm text-text-muted">
                                    {t('help.startFirst')}
                                </p>
                            )}
                            <p className="text-sm text-text-subtle">{t('help.replyWithin')}</p>
                        </Card>
                    </aside>
                </div>
            </div>
        </>
    );
}

Requests.layout = ApplicantLayout;
