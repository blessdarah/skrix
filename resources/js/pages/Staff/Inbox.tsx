import { Head, useForm, usePage } from '@inertiajs/react';
import { CircleCheck, ExternalLink, Inbox as InboxIcon } from 'lucide-react';
import { useState } from 'react';

import { Button } from '@/components/Button';
import { Drawer, Presence } from '@/components/Drawer';
import { EmptyState } from '@/components/EmptyState';
import { Field, TextArea } from '@/components/Field';
import { PageHeader } from '@/components/PageHeader';
import { Facts } from '@/components/RecordPage';
import { RecordsTable } from '@/components/RecordsTable';
import { StatusBadge } from '@/components/StatusBadge';
import { StaffLayout } from '@/layouts/StaffLayout';
import { useTranslation } from '@/lib/i18n';

interface Item {
    id: number;
    title: string;
    link: string | null;
    subject_type: string;
    submitted_by: string;
    submitted_at: string;
    step: string;
    step_number: number;
    steps: number;
}

export default function Inbox({ items }: { items: Item[] }) {
    const { t, locale } = useTranslation();
    const status = usePage().flash.status;
    const [open, setOpen] = useState<Item | null>(null);
    const received = (at: string) => new Date(at).toLocaleDateString(locale, { day: 'numeric', month: 'short' });

    return (
        <>
            <Head title={t('inbox.title')} />
            <div className="mx-auto flex max-w-page flex-col gap-6">
                <PageHeader title={t('inbox.title')} lead={t('inbox.lead')} />

                {(status === 'approved' || status === 'returned') && (
                    <p
                        role="status"
                        className="flex items-center gap-2 rounded-md bg-leaf-50 px-4 py-3 text-base text-leaf-700"
                    >
                        <CircleCheck className="size-4" aria-hidden />
                        {t(status === 'approved' ? 'inbox.approved' : 'inbox.returned')}
                    </p>
                )}

                <RecordsTable
                    rows={items}
                    rowKey={(item) => item.id}
                    onRowClick={setOpen}
                    empty={
                        <EmptyState icon={<InboxIcon className="size-6" />} title={t('inbox.empty')}>
                            {t('inbox.emptyHint')}
                        </EmptyState>
                    }
                    columns={[
                        {
                            key: 'title',
                            header: t('inbox.item'),
                            cell: (item) => <span className="font-semibold">{item.title}</span>,
                        },
                        { key: 'from', header: t('inbox.from'), cell: (item) => item.submitted_by },
                        {
                            key: 'step',
                            header: t('inbox.step'),
                            cell: (item) => (
                                <StatusBadge
                                    status="submitted"
                                    label={t('inbox.stepOf', {
                                        step: item.step,
                                        current: item.step_number,
                                        total: item.steps,
                                    })}
                                />
                            ),
                        },
                        {
                            key: 'received',
                            header: t('inbox.received'),
                            align: 'end',
                            cell: (item) => received(item.submitted_at),
                        },
                    ]}
                />
            </div>

            <Presence when={open}>
                {(item) => <Decision item={item} onClose={() => setOpen(null)} received={received} />}
            </Presence>
        </>
    );
}

function Decision({
    item,
    onClose,
    received,
}: {
    item: Item | null;
    onClose: () => void;
    received: (at: string) => string;
}) {
    const { t } = useTranslation();
    const form = useForm({ comment: '' });

    const close = () => {
        form.resetAndClearErrors();
        onClose();
    };
    const decide = (action: 'approval' | 'return') =>
        item && form.post(`/staff/inbox/${item.id}/${action}`, { onSuccess: close });

    return (
        <Drawer
            open={item !== null}
            onClose={close}
            title={item?.title ?? t('inbox.review')}
            width={480}
            footer={
                <>
                    <Button variant="danger" loading={form.processing} onClick={() => decide('return')}>
                        {t('inbox.return')}
                    </Button>
                    <Button variant="primary" loading={form.processing} onClick={() => decide('approval')}>
                        {t('inbox.approve')}
                    </Button>
                </>
            }
        >
            {item && (
                <>
                    <Facts
                        items={[
                            { label: t('inbox.from'), value: item.submitted_by },
                            { label: t('inbox.received'), value: received(item.submitted_at) },
                            {
                                label: t('inbox.step'),
                                value: t('inbox.stepOf', {
                                    step: item.step,
                                    current: item.step_number,
                                    total: item.steps,
                                }),
                            },
                        ]}
                    />
                    {item.link && (
                        <Button href={item.link} size="sm" icon={<ExternalLink className="size-3.5" />}>
                            {t('inbox.open')}
                        </Button>
                    )}
                    <Field label={t('inbox.comment')} hint={t('inbox.commentOptional')} error={form.errors.comment}>
                        {(field) => (
                            <TextArea
                                id={field.id}
                                aria-describedby={field.describedBy}
                                invalid={field.invalid}
                                value={form.data.comment}
                                onChange={(event) => form.setData('comment', event.target.value)}
                                placeholder={t('inbox.returnReason')}
                            />
                        )}
                    </Field>
                </>
            )}
        </Drawer>
    );
}

Inbox.layout = StaffLayout;
