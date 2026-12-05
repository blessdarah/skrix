import { Head, Link, useForm } from '@inertiajs/react';
import { Eye, Inbox, Lock, Paperclip, X } from 'lucide-react';
import { useRef } from 'react';

import { Avatar } from '@/components/Avatar';
import { Button } from '@/components/Button';
import { CodePill } from '@/components/Catalogue';
import { useDay } from '@/components/Fees';
import { Field, TextArea, TextInput } from '@/components/Field';
import { formatBytes } from '@/components/FileUpload';
import {
    changeOf,
    type HelpRequest,
    HelpStatusPill,
    type Message,
    Thread,
    useRequestTitle,
} from '@/components/HelpRequests';
import { PageHeader } from '@/components/PageHeader';
import { formatPhone } from '@/components/Payments';
import { SegmentedTabs } from '@/components/SegmentedTabs';
import { Select } from '@/components/Select';
import { usePlural } from '@/pages/Students/Offers';
import { StudentsLayout } from '@/layouts/StaffLayout';
import { cn } from '@/lib/cn';
import { type TranslationKey, useTranslation } from '@/lib/i18n';

interface Applicant {
    name: string;
    phone: string | null;
    number: string | null;
    application_id: number;
    status: string;
    programme?: { code: string; name: string; name_fr: string | null };
    offer?: string;
}

interface Props {
    request: HelpRequest;
    thread: Message[];
    hiddenNotes: number;
    applicant: Applicant;
    canManage: boolean;
    today: string;
}

type Next = '' | 'in_review' | 'needs_info' | 'resolved';

export default function Request({ request, thread, hiddenNotes, applicant, canManage, today }: Props) {
    const { t, locale } = useTranslation();
    const day = useDay();
    const title = useRequestTitle();
    const plural = usePlural();
    const picker = useRef<HTMLInputElement>(null);
    const form = useForm<{ body: string; internal: boolean; status: Next; info_due_on: string; file: File | null }>({
        body: '',
        internal: false,
        status: '',
        info_due_on: '',
        file: null,
    });
    const change = changeOf(request);
    const resolved = request.status === 'resolved';
    const statuses: Next[] = form.data.internal ? ['', 'in_review'] : ['', 'in_review', 'needs_info', 'resolved'];
    const send = () =>
        form.post(`/staff/students/requests/${request.id}/answers`, {
            forceFormData: true,
            preserveScroll: true,
            onSuccess: () => form.reset(),
        });
    const programme = applicant.programme
        ? locale === 'fr' && applicant.programme.name_fr
            ? applicant.programme.name_fr
            : applicant.programme.name
        : null;
    const facts: [string, React.ReactNode][] = [
        [t('requests.facts.phone'), applicant.phone ? formatPhone(applicant.phone) : '—'],
        [t('requests.facts.application'), t(`apply.status.states.${applicant.status}` as TranslationKey)],
        ...(programme ? [[t('requests.facts.admittedTo'), programme] as [string, React.ReactNode]] : []),
        ...(applicant.offer
            ? [
                  [t('requests.facts.offer'), t(`requests.offer.${applicant.offer}` as TranslationKey)] as [
                      string,
                      React.ReactNode,
                  ],
              ]
            : []),
    ];

    return (
        <>
            <Head title={title(request)} />
            <div className="mx-auto flex w-full max-w-page flex-col gap-5">
                <PageHeader
                    crumbs={[
                        { label: t('staff.studentsPanel.title') },
                        { label: t('requests.title'), href: '/staff/students/requests' },
                        { label: request.number ?? '' },
                    ]}
                    moduleIcon={<Inbox className="size-3.5" />}
                    title={title(request)}
                    meta={
                        <span className="order-last flex flex-wrap items-center gap-3 text-sm text-text-muted">
                            {request.number && <CodePill>{request.number}</CodePill>}
                            <HelpStatusPill status={request.status} staff />
                            {request.status === 'needs_info' && request.info_due_on ? (
                                <span>{t('requests.applicantBy', { date: day(request.info_due_on, false) })}</span>
                            ) : (
                                !resolved && (
                                    <span className={cn(request.reply_by < today && 'font-semibold text-red-700')}>
                                        {t('requests.replyBy', { date: day(request.reply_by, false) })}
                                    </span>
                                )
                            )}
                        </span>
                    }
                />

                {!canManage && (
                    <p
                        role="status"
                        className="flex items-center gap-2 rounded-md bg-amber-50 px-4 py-3 text-base text-amber-700"
                    >
                        <Eye className="size-4 shrink-0" aria-hidden />
                        {t('requests.readOnly')}
                    </p>
                )}

                <div className="grid gap-5 lg:grid-cols-[minmax(0,1fr)_340px]">
                    <section className="flex flex-col self-start rounded-xl border border-border bg-bg">
                        <header className="flex flex-wrap items-center justify-between gap-2 border-b border-border px-5 py-3.5">
                            <h2 className="text-base font-semibold">{t('requests.conversation')}</h2>
                            <span className="flex items-center gap-3 text-xs text-text-subtle">
                                <span className="flex items-center gap-1.5">
                                    <span className="size-2.5 rounded-sm border border-border bg-surface" aria-hidden />
                                    {t('requests.applicantSees')}
                                </span>
                                {canManage && (
                                    <span className="flex items-center gap-1.5">
                                        <span
                                            className="size-2.5 rounded-sm border border-dashed border-amber-500 bg-amber-50"
                                            aria-hidden
                                        />
                                        {t('requests.staffOnly')}
                                    </span>
                                )}
                            </span>
                        </header>
                        <div className="px-5 py-5">
                            <Thread
                                messages={thread}
                                mine="staff"
                                notes={
                                    hiddenNotes > 0 && (
                                        <li className="flex items-center gap-2 rounded-md border border-border bg-surface px-3 py-2 text-sm text-text-muted">
                                            <Lock className="size-4" aria-hidden />
                                            {plural('requests.hiddenNotes', hiddenNotes)}
                                        </li>
                                    )
                                }
                            />
                        </div>
                        {canManage && !resolved && (
                            <form
                                className="flex flex-col gap-3 border-t border-border px-5 py-4"
                                onSubmit={(event) => {
                                    event.preventDefault();
                                    send();
                                }}
                            >
                                <div className="flex flex-wrap items-center justify-between gap-2">
                                    <SegmentedTabs
                                        size="sm"
                                        label={t('requests.conversation')}
                                        active={form.data.internal ? 'note' : 'reply'}
                                        onChange={(key) =>
                                            form.setData((data) => ({
                                                ...data,
                                                internal: key === 'note',
                                                status:
                                                    key === 'note' && data.status !== 'in_review' ? '' : data.status,
                                            }))
                                        }
                                        segments={[
                                            { key: 'reply', label: t('requests.reply') },
                                            { key: 'note', label: t('requests.note') },
                                        ]}
                                    />
                                    <span className="text-xs text-text-subtle">
                                        {form.data.internal ? t('requests.noteHint') : t('requests.replyHint')}
                                    </span>
                                </div>
                                <TextArea
                                    aria-label={form.data.internal ? t('requests.note') : t('requests.reply')}
                                    invalid={Boolean(form.errors.body)}
                                    maxLength={2000}
                                    placeholder={
                                        form.data.internal
                                            ? t('requests.notePlaceholder')
                                            : t('requests.replyPlaceholder', { name: applicant.name })
                                    }
                                    className={cn(form.data.internal && 'border-dashed bg-amber-50/40')}
                                    value={form.data.body}
                                    onChange={(event) => form.setData('body', event.target.value)}
                                />
                                {form.errors.body && <p className="text-xs text-danger">{form.errors.body}</p>}
                                <div className="grid gap-3 sm:grid-cols-2">
                                    <Field label={t('requests.setStatus')} error={form.errors.status}>
                                        {() => (
                                            <Select
                                                value={form.data.status}
                                                onChange={(status) => form.setData('status', status)}
                                                options={statuses.map((status) => ({
                                                    value: status,
                                                    label: status
                                                        ? t(`help.status.${status}` as TranslationKey)
                                                        : t('requests.keepStatus'),
                                                }))}
                                            />
                                        )}
                                    </Field>
                                    {form.data.status === 'needs_info' && (
                                        <Field
                                            label={t('requests.repliesBy')}
                                            hint={t('requests.clockStops')}
                                            error={form.errors.info_due_on}
                                        >
                                            {(field) => (
                                                <TextInput
                                                    id={field.id}
                                                    type="date"
                                                    min={today}
                                                    invalid={field.invalid}
                                                    value={form.data.info_due_on}
                                                    onChange={(event) =>
                                                        form.setData('info_due_on', event.target.value)
                                                    }
                                                />
                                            )}
                                        </Field>
                                    )}
                                </div>
                                {form.data.file && (
                                    <span className="flex w-fit items-center gap-2 rounded-md border border-border px-3 py-2 text-sm">
                                        <Paperclip className="size-4 text-text-subtle" aria-hidden />
                                        {form.data.file.name}
                                        <span className="text-xs text-text-subtle">
                                            {formatBytes(form.data.file.size)}
                                        </span>
                                        <button
                                            type="button"
                                            aria-label={t('help.removeFile')}
                                            onClick={() => form.setData('file', null)}
                                            className="text-text-subtle hover:text-text"
                                        >
                                            <X className="size-4" />
                                        </button>
                                    </span>
                                )}
                                {form.errors.file && <p className="text-xs text-danger">{form.errors.file}</p>}
                                <div className="flex flex-wrap items-center gap-3">
                                    <input
                                        ref={picker}
                                        type="file"
                                        accept="image/*,application/pdf"
                                        className="hidden"
                                        onChange={(event) => form.setData('file', event.target.files?.[0] ?? null)}
                                    />
                                    <Button type="button" size="sm" onClick={() => picker.current?.click()}>
                                        <Paperclip className="size-4" aria-hidden />
                                        {t('help.attach')}
                                    </Button>
                                    <Button
                                        type="submit"
                                        variant="primary"
                                        className="ml-auto"
                                        loading={form.processing}
                                    >
                                        {form.data.internal
                                            ? t('requests.saveNote')
                                            : form.data.status === 'needs_info'
                                              ? t('requests.sendAndAsk')
                                              : form.data.status === 'resolved'
                                                ? t('requests.sendAndResolve')
                                                : t('requests.sendReply')}
                                    </Button>
                                </div>
                            </form>
                        )}
                        {!canManage && (
                            <p className="flex items-center gap-2 border-t border-border px-5 py-4 text-sm text-text-muted">
                                <Lock className="size-4" aria-hidden />
                                {t('requests.cantReply')}
                            </p>
                        )}
                    </section>
                    <aside className="flex flex-col gap-4">
                        <section className="flex flex-col gap-4 rounded-xl border border-border bg-bg p-5">
                            <span className="flex items-center gap-3">
                                <Avatar name={applicant.name} size={40} />
                                <span className="flex flex-col">
                                    <span className="text-base font-semibold">{applicant.name}</span>
                                    <Link
                                        href={`/staff/students/applications/${applicant.application_id}`}
                                        className="font-mono text-xs text-primary hover:underline"
                                    >
                                        {applicant.number}
                                    </Link>
                                </span>
                            </span>
                            <dl className="flex flex-col divide-y divide-border text-sm">
                                {facts.map(([label, value]) => (
                                    <div key={label} className="flex items-center justify-between gap-3 py-2">
                                        <dt className="text-text-muted">{label}</dt>
                                        <dd className="text-right font-medium">{value}</dd>
                                    </div>
                                ))}
                            </dl>
                        </section>
                        {change && (
                            <section className="flex flex-col gap-3 rounded-xl border border-border bg-bg p-5">
                                <h2 className="text-base font-semibold">{t('requests.change')}</h2>
                                <dl className="flex flex-col gap-2.5 text-sm">
                                    <div className="flex flex-col">
                                        <dt className="text-text-muted">{t('requests.onRecord')}</dt>
                                        <dd className="font-semibold">{request.current_value || '—'}</dd>
                                    </div>
                                    <div className="flex flex-col">
                                        <dt className="text-text-muted">{t('requests.asked')}</dt>
                                        <dd className="font-semibold">{request.requested_value}</dd>
                                    </div>
                                </dl>
                                <p className="text-xs text-text-subtle">{t('requests.changeNote')}</p>
                            </section>
                        )}
                    </aside>
                </div>
            </div>
        </>
    );
}

Request.layout = StudentsLayout;
